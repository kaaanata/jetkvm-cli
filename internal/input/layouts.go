package input

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

// DefaultLayout is the layout used when neither the caller nor the environment
// names one.
const DefaultLayout = "us"

// LayoutEnvironment names the variable that sets the default layout. Only the
// executable reads it.
const LayoutEnvironment = "JETKVM_KEYBOARD_LAYOUT"

const (
	modShift = 0x02
	modAltGr = 0x40 // right Alt; macOS treats it as Option
	isoExtra = 0x64 // 102nd key between left Shift and Z on ISO keyboards
)

// layouts maps a canonical layout name to its rune -> keystroke table. A
// layout never contains a rune that it only produces through a dead key.
var layouts = map[string]map[rune]Keystroke{
	"us":     buildUSLayout(),
	"it":     buildLayout(itSpec, nil),
	"it-mac": buildLayout(itMacSpec, itMacDead),
}

// LayoutNames lists the canonical layout names in sorted order.
func LayoutNames() []string {
	names := make([]string, 0, len(layouts))
	for name := range layouts {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// NormalizeLayout returns the canonical layout name. An empty name means "us".
func NormalizeLayout(name string) (string, error) {
	canonical := strings.ToLower(strings.TrimSpace(name))
	if canonical == "" {
		return DefaultLayout, nil
	}
	if _, ok := layouts[canonical]; !ok {
		return "", fmt.Errorf("%w: %q (supported: %s)", ErrUnknownLayout, name, strings.Join(LayoutNames(), ", "))
	}
	return canonical, nil
}

// EffectiveLayout resolves the layout of a type action: the caller's choice,
// else fallback, else "us". An invalid value is an error, never a silent
// fallback. The result is the value to store in Action.Layout: "us" is the
// empty string, so the digest of a US action stays unchanged. Use DisplayLayout
// to show it.
func EffectiveLayout(requested, fallback string) (string, error) {
	if strings.TrimSpace(requested) == "" {
		requested = fallback
	}
	name, err := NormalizeLayout(requested)
	if name == DefaultLayout {
		return "", err
	}
	return name, err
}

// DisplayLayout names the layout of an Action.Layout value for humans.
func DisplayLayout(stored string) string {
	if stored == "" {
		return DefaultLayout
	}
	return stored
}

func buildUSLayout() map[rune]Keystroke {
	table := make(map[rune]Keystroke, 95)
	for value := rune(0x20); value <= 0x7e; value++ {
		if stroke, ok := usRune(value); ok {
			table[value] = stroke
		}
	}
	return table
}

// keyLevels holds the runes of one physical key at the levels none, Shift,
// AltGr and Shift+AltGr. A zero rune means that the level produces nothing
// typeable.
type keyLevels [4]rune

var levelModifiers = [4]byte{0, modShift, modAltGr, modShift | modAltGr}

// physicalUsages names each physical key by the character a US layout puts on
// it. "iso" is the 102nd key.
var physicalUsages = buildPhysicalUsages()

func buildPhysicalUsages() map[string]byte {
	usages := map[string]byte{
		"1": 0x1e, "2": 0x1f, "3": 0x20, "4": 0x21, "5": 0x22, "6": 0x23, "7": 0x24, "8": 0x25, "9": 0x26, "0": 0x27,
		"-": 0x2d, "=": 0x2e, "[": 0x2f, "]": 0x30, "\\": 0x31, ";": 0x33, "'": 0x34, "`": 0x35,
		",": 0x36, ".": 0x37, "/": 0x38, "iso": isoExtra,
	}
	for index := range 26 {
		usages[string(rune('a'+index))] = byte(0x04 + index)
	}
	return usages
}

// buildLayout compiles a physical-key spec. Letters absent from the spec take
// their US lower and upper case. Levels are walked cheapest first across every
// key, so a rune on several keys uses the fewest modifiers. Runes in dead are
// skipped: the layout reaches them only through a dead key.
func buildLayout(spec map[string]keyLevels, dead []rune) map[rune]Keystroke {
	type position struct {
		usage byte
		name  string
	}
	positions := make([]position, 0, len(physicalUsages))
	for name, usage := range physicalUsages {
		positions = append(positions, position{usage, name})
	}
	slices.SortFunc(positions, func(a, b position) int { return int(a.usage) - int(b.usage) })
	table := make(map[rune]Keystroke)
	for level, modifier := range levelModifiers {
		for _, key := range positions {
			levels, ok := spec[key.name]
			if !ok && len(key.name) == 1 && key.name[0] >= 'a' && key.name[0] <= 'z' {
				levels = keyLevels{rune(key.name[0]), unicode.ToUpper(rune(key.name[0]))}
			}
			value := levels[level]
			if value == 0 {
				continue
			}
			if _, exists := table[value]; !exists && !slices.Contains(dead, value) {
				table[value] = Keystroke{Modifier: modifier, Key: key.usage}
			}
		}
	}
	table[' '] = Keystroke{Key: 0x2c}
	return table
}

// itSpec is the Italian layout of the JetKVM firmware, ui/src/keyboardLayouts/it_IT.ts
// at jetkvm/kvm release/0.5.11 (Windows and Linux, ISO keyboard). The firmware
// table has no dead-key compositions; it defines no ` or ~.
var itSpec = map[string]keyLevels{
	"`":   {'\\', '|'},
	"1":   {'1', '!'},
	"2":   {'2', '"'},
	"3":   {'3', '£'},
	"4":   {'4', '$'},
	"5":   {'5', '%'},
	"6":   {'6', '&'},
	"7":   {'7', '/'},
	"8":   {'8', '('},
	"9":   {'9', ')'},
	"0":   {'0', '='},
	"-":   {'\'', '?'},
	"=":   {'ì', '^'},
	"e":   {'e', 'E', '€'},
	"[":   {'è', 'é', '[', '{'},
	"]":   {'+', '*', ']', '}'},
	"\\":  {'ù', '§'},
	";":   {'ò', 'ç', '@'},
	"'":   {'à', '°', '#'},
	"iso": {'<', '>'},
	",":   {',', ';'},
	".":   {'.', ':'},
	"/":   {'-', '_'},
}

// itMacDead lists the characters that the macOS "Italiano" input source makes
// only through a dead key (Option+8, Option+U, Option+N).
var itMacDead = []rune{'´', '¨', '˜'}

// itMacSpec was measured on macOS 26 with the "Italiano" input source through
// a JetKVM: every key at every level was typed into Terminal and read back
// (jetkvm-mcp keymap.py). Option+ì, Option+8, Option+9, Option+U and Option+N
// are dead keys.
var itMacSpec = map[string]keyLevels{
	"`":   {'\\', '|', '`', 'ı'},
	"1":   {'1', '!', '«', '»'},
	"2":   {'2', '"', '“', '”'},
	"3":   {'3', '£', '‘', '’'},
	"4":   {'4', '$', 0, '¢'},
	"5":   {'5', '%', '~', '‰'},
	"6":   {'6', '&', '‹', '›'},
	"7":   {'7', '/', '÷', '⁄'},
	"8":   {'8', '(', '´', 0},
	"9":   {'9', ')', 0, 0},
	"0":   {'0', '=', '≠', '≈'},
	"-":   {'\'', '?', '¡', '¿'},
	"=":   {'ì', '^', 0, '±'},
	"q":   {'q', 'Q', '„', '‚'},
	"w":   {'w', 'W', 'Ω', 'À'},
	"e":   {'e', 'E', '€', 'È'},
	"r":   {'r', 'R', '®', 'Ì'},
	"t":   {'t', 'T', '™', 'Ò'},
	"y":   {'y', 'Y', 'æ', 'Æ'},
	"u":   {'u', 'U', '¨', 'Ù'},
	"i":   {'i', 'I', 'œ', 'Œ'},
	"o":   {'o', 'O', 'ø', 'Ø'},
	"p":   {'p', 'P', 'π', '∏'},
	"[":   {'è', 'é', '[', '{'},
	"]":   {'+', '*', ']', '}'},
	"\\":  {'ù', '§', '¶', '◊'},
	"a":   {'a', 'A', 'å', 'Å'},
	"s":   {'s', 'S', 'ß'},
	"d":   {'d', 'D', '∂'},
	"f":   {'f', 'F', 'ƒ'},
	"g":   {'g', 'G', '∞'},
	"h":   {'h', 'H', '∆'},
	"j":   {'j', 'J', 'ª'},
	"k":   {'k', 'K', 'º'},
	"l":   {'l', 'L', '¬'},
	";":   {'ò', 'ç', '@', 'Ç'},
	"'":   {'à', '°', '#'},
	"iso": {'<', '>', '≤', '≥'},
	"z":   {'z', 'Z', '∑'},
	"x":   {'x', 'X', '†', '‡'},
	"c":   {'c', 'C', '©', 'Á'},
	"v":   {'v', 'V', '√', 'É'},
	"b":   {'b', 'B', '∫', 'Í'},
	"n":   {'n', 'N', '˜', 'Ó'},
	"m":   {'m', 'M', 'µ', 'Ú'},
	",":   {',', ';', '…'},
	".":   {'.', ':', '•', '·'},
	"/":   {'-', '_', '–', '—'},
}
