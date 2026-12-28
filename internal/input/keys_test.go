package input

import (
	"errors"
	"strings"
	"testing"
)

func TestCompileTextUSLayout(t *testing.T) {
	t.Parallel()
	printable := ""
	for value := rune(0x20); value <= 0x7e; value++ {
		printable += string(value)
	}
	strokes, err := CompileText(printable, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(strokes) != 95 {
		t.Fatalf("stroke count = %d", len(strokes))
	}
	if strokes[0] != (Keystroke{Key: 0x2c}) {
		t.Fatalf("space stroke = %+v", strokes[0])
	}
	capital, err := CompileText("A!", "us")
	if err != nil {
		t.Fatal(err)
	}
	if capital[0] != (Keystroke{Modifier: 2, Key: 4}) || capital[1] != (Keystroke{Modifier: 2, Key: 0x1e}) {
		t.Fatalf("capital strokes = %+v", capital)
	}
}

func TestCompileTextRejectsWholeInput(t *testing.T) {
	t.Parallel()
	for _, layout := range []string{"us", "it", "it-mac"} {
		for _, input := range []string{"", "ok\n", "ok\t", "ok你", string([]byte{0xff})} {
			strokes, err := CompileText(input, layout)
			if !errors.Is(err, ErrUnsupportedText) || strokes != nil {
				t.Fatalf("CompileText(%q, %q) = %v, %v", input, layout, strokes, err)
			}
		}
	}
	strokes, err := CompileText("café", "")
	if !errors.Is(err, ErrUnsupportedText) || strokes != nil {
		t.Fatalf("US layout accepted an accented letter: %v, %v", strokes, err)
	}
	strokes, err = CompileText(strings.Repeat("a", MaxTextRunes+1), "")
	if !errors.Is(err, ErrUnsupportedText) || strokes != nil {
		t.Fatalf("oversized CompileText = %v, %v", strokes, err)
	}
}

func TestCompileKeyCombo(t *testing.T) {
	t.Parallel()
	modifier, keys, err := CompileKeyCombo([]string{"ctrl", "alt-left", "Delete"})
	if err != nil {
		t.Fatal(err)
	}
	if modifier != 0x05 || len(keys) != 1 || keys[0] != 0x4c {
		t.Fatalf("combo = modifier %x keys %x", modifier, keys)
	}
	modifier, keys, err = CompileKeyCombo([]string{"ShiftRight"})
	if err != nil || modifier != 0x20 || len(keys) != 0 {
		t.Fatalf("modifier-only combo = %x %x %v", modifier, keys, err)
	}
	for _, names := range [][]string{nil, {"unknown"}, {"A", "A"}, {"ctrl", "control"}} {
		if _, _, err := CompileKeyCombo(names); !errors.Is(err, ErrUnknownKey) {
			t.Fatalf("CompileKeyCombo(%v) error = %v", names, err)
		}
	}
}

func FuzzCompileText(f *testing.F) {
	f.Add("Hello, world!")
	f.Add("bad\n")
	f.Add("你好")
	f.Add("è€@#")
	f.Fuzz(func(t *testing.T, value string) {
		for _, layout := range LayoutNames() {
			strokes, err := CompileText(value, layout)
			if err == nil && len(strokes) != len([]rune(value)) {
				t.Fatalf("%s: stroke count %d does not match rune count", layout, len(strokes))
			}
			if err != nil && strokes != nil {
				t.Fatalf("%s: failed compilation returned a partial program", layout)
			}
		}
	})
}

func TestCommandAbbreviation(t *testing.T) {
	modifier, keys, err := CompileKeyCombo([]string{"CMD", "A"})
	if err != nil || modifier != 0x08 || len(keys) != 1 || keys[0] != 0x04 {
		t.Fatalf("CMD+A: %x %x %v", modifier, keys, err)
	}
}

func TestCompileTextLayoutTables(t *testing.T) {
	t.Parallel()
	const (
		shift     = 0x02
		altGr     = 0x40
		shiftAlt  = 0x42
		isoKey    = 0x64
		backquote = 0x35
	)
	tests := map[string][]struct {
		text string
		want Keystroke
	}{
		"it": {
			{"@", Keystroke{altGr, 0x33}}, {"#", Keystroke{altGr, 0x34}},
			{"[", Keystroke{altGr, 0x2f}}, {"]", Keystroke{altGr, 0x30}},
			{"{", Keystroke{shiftAlt, 0x2f}}, {"}", Keystroke{shiftAlt, 0x30}},
			{"è", Keystroke{0, 0x2f}}, {"é", Keystroke{shift, 0x2f}},
			{"ò", Keystroke{0, 0x33}}, {"à", Keystroke{0, 0x34}},
			{"ù", Keystroke{0, 0x31}}, {"ì", Keystroke{0, 0x2e}},
			{"€", Keystroke{altGr, 0x08}},
			{"<", Keystroke{0, isoKey}}, {">", Keystroke{shift, isoKey}},
			{"\\", Keystroke{0, backquote}}, {"|", Keystroke{shift, backquote}},
			{"'", Keystroke{0, 0x2d}}, {"^", Keystroke{shift, 0x2e}},
			{"A", Keystroke{shift, 0x04}}, {"z", Keystroke{0, 0x1d}}, {" ", Keystroke{0, 0x2c}},
		},
		"it-mac": {
			{"\\", Keystroke{0, backquote}}, {"|", Keystroke{shift, backquote}},
			{"<", Keystroke{0, isoKey}}, {">", Keystroke{shift, isoKey}},
			{"'", Keystroke{0, 0x2d}}, {"ì", Keystroke{0, 0x2e}}, {"^", Keystroke{shift, 0x2e}},
			{"@", Keystroke{altGr, 0x33}}, {"#", Keystroke{altGr, 0x34}},
			{"[", Keystroke{altGr, 0x2f}}, {"]", Keystroke{altGr, 0x30}},
			{"{", Keystroke{shiftAlt, 0x2f}}, {"}", Keystroke{shiftAlt, 0x30}},
			{"è", Keystroke{0, 0x2f}}, {"é", Keystroke{shift, 0x2f}},
			{"ò", Keystroke{0, 0x33}}, {"à", Keystroke{0, 0x34}}, {"ù", Keystroke{0, 0x31}},
			{"€", Keystroke{altGr, 0x08}}, {"È", Keystroke{shiftAlt, 0x08}},
			{"`", Keystroke{altGr, backquote}}, {"~", Keystroke{altGr, 0x22}},
			{"É", Keystroke{shiftAlt, 0x19}},
		},
	}
	for layout, cases := range tests {
		for _, tc := range cases {
			strokes, err := CompileText(tc.text, layout)
			if err != nil || len(strokes) != 1 || strokes[0] != tc.want {
				t.Errorf("CompileText(%q, %q) = %+v, %v; want %+v", tc.text, layout, strokes, err, tc.want)
			}
		}
	}
}

func TestCompileTextRejectsDeadKeysAndMissingRunes(t *testing.T) {
	t.Parallel()
	for layout, runes := range map[string]string{
		"it":     "`~È你",
		"it-mac": "´¨˜你",
		"us":     "èà€",
	} {
		for _, value := range runes {
			strokes, err := CompileText("ok"+string(value), layout)
			if !errors.Is(err, ErrUnsupportedText) || strokes != nil {
				t.Errorf("CompileText(%q, %q) = %v, %v", string(value), layout, strokes, err)
			}
		}
	}
	_, err := CompileText("a你", "it")
	if err == nil || !strings.Contains(err.Error(), `"it"`) || !strings.Contains(err.Error(), "U+4F60") {
		t.Fatalf("error does not name the layout and rune: %v", err)
	}
	if strings.Contains(ErrUnsupportedText.Error(), "US") {
		t.Fatalf("ErrUnsupportedText still names US: %v", ErrUnsupportedText)
	}
}

func TestLayoutNamesAreNormalized(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]string{"": "us", "US": "us", "It": "it", " IT-MAC ": "it-mac"} {
		got, err := NormalizeLayout(name)
		if err != nil || got != want {
			t.Errorf("NormalizeLayout(%q) = %q, %v; want %q", name, got, err, want)
		}
	}
	for _, name := range []string{"de", "it_mac", "itmac"} {
		if _, err := NormalizeLayout(name); !errors.Is(err, ErrUnknownLayout) {
			t.Errorf("NormalizeLayout(%q) error = %v", name, err)
		}
		if _, err := CompileText("a", name); !errors.Is(err, ErrUnknownLayout) {
			t.Errorf("CompileText layout %q error = %v", name, err)
		}
	}
	strokes, err := CompileText("a", "IT-Mac")
	if err != nil || len(strokes) != 1 {
		t.Fatalf("case-insensitive layout = %v, %v", strokes, err)
	}
}

func TestEffectiveLayout(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ requested, fallback, want string }{
		{"", "", ""},
		{"", "it-mac", "it-mac"},
		{"it", "it-mac", "it"},
		{"us", "it-mac", ""},
		{"IT", "", "it"},
		{"", "US", ""},
	} {
		got, err := EffectiveLayout(tc.requested, tc.fallback)
		if err != nil || got != tc.want {
			t.Errorf("EffectiveLayout(%q, %q) = %q, %v; want %q", tc.requested, tc.fallback, got, err, tc.want)
		}
	}
	if _, err := EffectiveLayout("", "klingon"); !errors.Is(err, ErrUnknownLayout) {
		t.Fatalf("invalid fallback accepted: %v", err)
	}
	if _, err := EffectiveLayout("klingon", "it"); !errors.Is(err, ErrUnknownLayout) {
		t.Fatalf("invalid request accepted: %v", err)
	}
	for layout, want := range map[string]string{"": "us", "it": "it"} {
		if got := DisplayLayout(layout); got != want {
			t.Errorf("DisplayLayout(%q) = %q, want %q", layout, got, want)
		}
	}
}
