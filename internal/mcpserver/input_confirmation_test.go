package mcpserver

import (
	"slices"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/kaaanata/jetkvm-cli/internal/input"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestInputToolsUseDomainConfirmationPlan(t *testing.T) {
	for _, tc := range []struct {
		name   string
		fields map[string]any
	}{
		{toolKeyPress, map[string]any{"key": "ESC"}},
		{toolKeyCombo, map[string]any{"keys": []string{"CMD", "A"}}},
		{toolTypeText, map[string]any{"text": "test"}},
		{toolRunActions, map[string]any{"actions": []map[string]any{{"type": "keypress", "keys": []string{"CTRL", "A"}}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			issuer, err := NewConfirmationIssuer([]byte("0123456789abcdef0123456789abcdef"), time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			adapter, err := New(&fakeDeviceService{}, Options{Automation: &fakeAutomationService{}, ConfirmationIssuer: issuer, PolicyRevision: "policy-test"})
			if err != nil {
				t.Fatal(err)
			}
			session := connectInMemoryWithOptions(t, adapter.newProtocolServer(), &mcp.ClientOptions{Capabilities: &mcp.ClientCapabilities{Elicitation: &mcp.ElicitationCapabilities{}}, MultiRoundTrip: &mcp.MultiRoundTripOptions{Disabled: true}})
			args := map[string]any{"device_id": "device-1", "control_handle": "ctl-1", "expected_generation": 7, "operation_id": uuid.NewV7().String()}
			for k, v := range tc.fields {
				args[k] = v
			}
			result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: tc.name, Arguments: args})
			if err != nil {
				t.Fatal(err)
			}
			if !result.NeedsInput() || result.RequestState == "" {
				t.Fatalf("domain confirmation plan ignored: %+v", result)
			}
		})
	}
}

func TestInputBatchRejectsDurationOverflow(t *testing.T) {
	// This positive millisecond value wraps to a short valid duration without
	// checking the multiplication boundary first.
	_, err := inputBatch(runActionsInput{Actions: []actionInput{{Type: input.ActionWait, DurationMS: 18446744073710}}}, "")
	if err == nil {
		t.Fatal("overflowed duration was accepted")
	}
}

func TestOpenControlRejectsDurationOverflowBeforeConfirmation(t *testing.T) {
	for _, milliseconds := range []int64{-1, 18446744073710} {
		server := &Server{}
		if _, _, err := server.openControl(t.Context(), nil, openControlInput{IdleTimeoutMS: milliseconds}); err == nil {
			t.Fatalf("invalid idle timeout %d accepted", milliseconds)
		}
	}
}

func layoutTestSession(t *testing.T, defaultLayout string) (*observingService, *mcp.ClientSession) {
	t.Helper()
	service := &observingService{}
	adapter, err := New(&fakeDeviceService{}, Options{Automation: service, KeyboardLayout: defaultLayout})
	if err != nil {
		t.Fatal(err)
	}
	return service, connectInMemory(t, adapter.newProtocolServer())
}

func callLayoutTool(t *testing.T, session *mcp.ClientSession, name string, extra map[string]any) (string, bool) {
	t.Helper()
	args := map[string]any{"device_id": "device-1", "control_handle": "ctl_test", "expected_generation": 7, "operation_id": uuid.NewV7().String()}
	for key, value := range extra {
		args[key] = value
	}
	result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		return err.Error(), false
	}
	for _, content := range result.Content {
		if text, ok := content.(*mcp.TextContent); ok {
			return text.Text, !result.IsError
		}
	}
	return "", !result.IsError
}

func TestTypeToolSchemasCloseTheLayoutEnum(t *testing.T) {
	_, session := layoutTestSession(t, "")
	tools, err := session.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []any{"it", "it-mac", "us"}
	found := 0
	for _, tool := range tools.Tools {
		var property map[string]any
		switch tool.Name {
		case toolTypeText:
			property = schemaMap(t, tool.InputSchema)["properties"].(map[string]any)["layout"].(map[string]any)
		case toolRunActions:
			items := schemaMap(t, tool.InputSchema)["properties"].(map[string]any)["actions"].(map[string]any)["items"].(map[string]any)
			property = items["properties"].(map[string]any)["layout"].(map[string]any)
		default:
			continue
		}
		found++
		if enum, _ := property["enum"].([]any); !slices.Equal(enum, want) {
			t.Errorf("%s layout enum = %v, want %v", tool.Name, property["enum"], want)
		}
		if strings.Contains(tool.Description, "US-layout") {
			t.Errorf("%s description still says US-only: %q", tool.Name, tool.Description)
		}
	}
	if found != 2 {
		t.Fatalf("found %d type-capable tools", found)
	}
}

func TestTypeToolsBindEffectiveLayout(t *testing.T) {
	for _, tc := range []struct{ defaultLayout, layout, want string }{
		{"", "", ""},
		{"it", "", "it"},
		{"it-mac", "", "it-mac"},
		{"it", "it-mac", "it-mac"},
		{"it-mac", "us", ""},
	} {
		service, session := layoutTestSession(t, tc.defaultLayout)
		extra := map[string]any{"text": "a"}
		action := map[string]any{"type": "type", "text": "a"}
		if tc.layout != "" {
			extra["layout"], action["layout"] = tc.layout, tc.layout
		}
		if message, ok := callLayoutTool(t, session, toolTypeText, extra); !ok {
			t.Fatalf("type_text %+v: %s", tc, message)
		}
		if got := service.actions.Batch.Actions[0].Layout; got != tc.want {
			t.Errorf("type_text %+v: layout = %q, want %q", tc, got, tc.want)
		}
		if message, ok := callLayoutTool(t, session, toolRunActions, map[string]any{"actions": []map[string]any{{"type": "wait", "duration_ms": 1}, action}}); !ok {
			t.Fatalf("run_actions %+v: %s", tc, message)
		}
		if actions := service.actions.Batch.Actions; actions[0].Layout != "" || actions[1].Layout != tc.want {
			t.Errorf("run_actions %+v: layouts = %q/%q, want empty/%q", tc, actions[0].Layout, actions[1].Layout, tc.want)
		}
	}
	if _, err := New(&fakeDeviceService{}, Options{KeyboardLayout: "klingon"}); err == nil {
		t.Fatal("invalid default layout accepted")
	}
}

func TestLayoutMisuseIsInvalidArgument(t *testing.T) {
	service, session := layoutTestSession(t, "")
	for name, tc := range map[string]struct {
		tool  string
		extra map[string]any
	}{
		"layout on keypress": {toolRunActions, map[string]any{"actions": []map[string]any{{"type": "keypress", "keys": []string{"A"}, "layout": "it"}}}},
		"unknown layout":     {toolTypeText, map[string]any{"text": "a", "layout": "de"}},
		"uppercase layout":   {toolTypeText, map[string]any{"text": "a", "layout": "IT"}},
	} {
		message, ok := callLayoutTool(t, session, tc.tool, tc.extra)
		if ok || service.actions.Batch.Actions != nil {
			t.Errorf("%s: accepted (ran %v)", name, service.actions.Batch.Actions)
		}
		if name == "layout on keypress" && !strings.Contains(message, "invalid_argument") {
			t.Errorf("%s: message = %q", name, message)
		}
	}
}
