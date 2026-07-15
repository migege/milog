package plugins

import "testing"

func TestHooksHolder(t *testing.T) {
	h := NewHooksHolder()
	if h == nil || h.hooks == nil {
		t.Fatal("NewHooksHolder returned an unusable holder")
	}
	if err := h.Callback("missing", "value"); err != nil {
		t.Fatalf("missing hook returned error: %v", err)
	}
	if err := h.AddHook("PreComment", "moderation"); err != nil {
		t.Fatalf("AddHook returned error: %v", err)
	}
	if got := h.hooks["PreComment"]; len(got) != 1 || got[0] != "moderation" {
		t.Fatalf("unexpected hooks: %#v", got)
	}
	if err := h.AddHook("PreComment", "other"); err == nil {
		t.Fatal("duplicate hook was accepted")
	}
}
