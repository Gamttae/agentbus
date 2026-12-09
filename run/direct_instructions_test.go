package run

import (
	"strings"
	"testing"

	"github.com/staysup/agentbus/settings"
)

// Seen live on 2026-12-05 (agentbus at 852dc63, Claude Code 2.1.261): a turn
// of a Direct workspace ("mode":"direct") was started with
//
//	--append-system-prompt ... Your edits stay in the copy. They reach the
//	person's folder only when a turn is applied. ... The person applies your
//	changes to their folder; you cannot.
//
// and the agentbus tool server told it "Your folder is your session's own
// copy." Its Write landed in the person's folder at once. A Direct turn has no
// copy and nothing to apply (POST .../apply answers "nothing to apply"), so
// what the agent is told about where its edits go is false exactly in the mode
// with no wall.
//
// The text is built by mode now (settings.FolderText, and the mode argument
// of ToolsText, NoToolsText and ToolServerInstructions); this test builds the
// text a Direct turn gets from the same calls run.go makes for it.
func TestDirectTurnIsNotToldItWorksInACopy(t *testing.T) {
	text, err := (&Engine{}).instructions("s1", settings.ModeDirect)
	if err != nil {
		t.Fatal(err)
	}
	// A direct session is its own workspace (run.go, "a migrated or direct
	// session is its own workspace"); tools on, apply off: the defaults.
	direct := withTools(text, "s1", "s1", true, false, settings.ModeDirect) + "\n" + settings.ToolServerInstructions(false, settings.ModeDirect)
	for _, claim := range []string{
		"Your edits stay in the copy",
		"only when a turn is applied",
		"Your folder is your session's own copy",
		"The person applies your changes to their folder",
	} {
		if strings.Contains(direct, claim) {
			t.Errorf("a Direct turn is told %q, but its edits land in the person's folder at once", claim)
		}
	}
	for _, truth := range []string{
		"Your folder is the person's folder",
		"Your edits land there at once",
	} {
		if !strings.Contains(direct, truth) {
			t.Errorf("a Direct turn is not told %q:\n%s", truth, direct)
		}
	}
}

// Copy and Sandbox keep the text they had: their edits do stay in a copy
// until an apply, and the text says so.
func TestWalledTurnsKeepTheCopyText(t *testing.T) {
	for _, mode := range []string{settings.ModeCopy, settings.ModeSandbox, ""} {
		text, err := (&Engine{}).instructions("s1", mode)
		if err != nil {
			t.Fatal(err)
		}
		got := withTools(text, "s1", "s1", true, false, mode) + "\n" + settings.ToolServerInstructions(false, mode)
		for _, claim := range []string{
			"Your edits stay in the copy",
			"Your folder is your session's own copy",
			"The person applies your changes to their folder",
		} {
			if !strings.Contains(got, claim) {
				t.Errorf("mode %q lost %q:\n%s", mode, claim, got)
			}
		}
	}
}

// A Direct turn with the Agents-may-apply switch on is still told its edits
// land at once; the apply route it is offered applies workspaces its session
// made, not its own folder.
func TestDirectTurnWithApplyKeepsTheFolderTruth(t *testing.T) {
	text, err := (&Engine{}).instructions("s1", settings.ModeDirect)
	if err != nil {
		t.Fatal(err)
	}
	got := withTools(text, "s1", "s1", true, true, settings.ModeDirect)
	if strings.Contains(got, "stay in the copy") || !strings.Contains(got, "Your edits land there at once") {
		t.Errorf("direct with apply:\n%s", got)
	}
	if no := withTools(text, "s1", "s1", false, false, settings.ModeDirect); strings.Contains(no, "copy") || strings.Contains(no, "applies your changes") {
		t.Errorf("direct without tools is told of a copy or an apply:\n%s", no)
	}
}
