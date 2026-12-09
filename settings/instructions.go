package settings

// The instructions are the text every turn gets as an instruction of its
// agent's own: Claude Code's --append-system-prompt and codex's
// developer_instructions, never inside the prompt. The file store keeps them
// in instructions.md. {session} in them becomes the turn's session id,
// {folder} where its edits land (FolderText, by the turn's mode), and
// {tools} how the turn calls AgentBus: ToolsText when it has the agentbus
// MCP tools, else NoToolsText (package run), each saying whether the turn may
// apply as [agent_api] apply does. Keep the text the same across a
// session's turns: own replay and the vendor's prompt cache rely on it. A
// session never changes mode, so a mode's text is the same across its turns.

import (
	"errors"
	"strings"
	"unicode/utf8"
)

// MaxInstructions bounds the text, in bytes: it goes on the agent's command
// line.
const MaxInstructions = 64 << 10

// DefaultInstructions is the text of a missing file, and what the file store
// writes when the file is missing. An empty file gives no instructions.
// {folder} is where the turn's edits land, by its mode: FolderText.
const DefaultInstructions = `You work through AgentBus, in session {session}. A turn is one message to you, your reply and your changes.
{folder}
{tools}
`

// FolderText is what {folder} becomes, by the turn's mode: where its edits
// land. A Copy or Sandbox turn works in a copy and a person applies its
// edits; a Direct turn works in the person's folder itself, so its edits
// land there at once and nothing applies them (#329): told the copy story,
// an agent believes a person reviews every change before it lands, and has
// less reason to be careful in the one mode with no wall.
func FolderText(mode string) string {
	if mode == ModeDirect {
		return "Your folder is the person's folder. Your edits land there at once."
	}
	return "Your folder is usually your session's own copy of the person's folder. Your edits stay in the copy. They reach the person's folder only when a turn is applied."
}

// ToolsText is what {tools} becomes for a turn with the agentbus MCP tools:
// the apps (ask_agent, review_turn, run_command) and call_api, the one tool
// that calls the API (0.6.12: an agent reaches AgentBus through tools only).
// apply is [agent_api] apply: whether the turn may apply turns. mode is the
// turn's mode: a Direct turn's edits are already in the person's folder, so
// it is never told a person applies them.
func ToolsText(apply bool, mode string) string {
	write := `To read turns and their diffs, search this session, or stop a turn, use the call_api tool (GET /api/v0/turns, GET /api/v0/turns/T/diff, POST /api/v0/turns/T/stop). A short guide to every route is at call_api GET /docs/llms.txt.`
	if mode != ModeDirect {
		write += `
The person applies your changes to their folder; you cannot.`
	}
	if apply {
		write = `To read turns and their diffs, search this session, stop a turn, or apply your workspace's changes to the person's folder, use the call_api tool (GET /api/v0/turns, GET /api/v0/turns/T/diff, POST /api/v0/turns/T/stop, POST /api/v0/workspaces/{workspace}/apply). A short guide to every route is at call_api GET /docs/llms.txt.`
	}
	return `Use the agentbus MCP tools to ask other saved agents (any vendor) for work (ask_agent) or to have one review a turn (review_turn). AgentBus agents are saved setups across vendors, not your harness's own agents or subagents.
To run a long command, such as a gate of several minutes, hand it to AgentBus with run_command and end your turn: its exit code and output come back as a later turn. Do not run it in the background: that keeps your turn running.
` + write + `
Work you ask for comes back to you as a later turn: do not wait for it.`
}

// NoToolsText is what {tools} becomes for a turn without them: the person's
// rules refuse the tools (tool:*), or the harness takes no tool server. Such a turn
// cannot reach AgentBus at all: an agent reaches it through tools only.
// apply is as for ToolsText; such a turn never applies. mode is as for
// ToolsText.
func NoToolsText(_ bool, mode string) string {
	if mode == ModeDirect {
		return `This turn has no AgentBus tools, so it cannot ask other agents or read the record.`
	}
	return `This turn has no AgentBus tools, so it cannot ask other agents or read the record. The person applies your changes to their folder; you cannot.`
}

// ToolServerInstructions is the tool server's own instructions (POST
// /api/v0/mcp, initialize), which a harness may show its model. apply says
// whether the caller may apply turns ([agent_api] apply). mode is the
// caller turn's mode ("" for the owner's own token, which is no turn): a
// Direct turn's folder is the person's folder, and it is told so. The tools
// are the apps (ask_agent, review_turn, run_command) and call_api, which
// reads the record, applies and stops.
func ToolServerInstructions(apply bool, mode string) string {
	write := "To read turns, search history or stop a turn, use call_api (GET /docs/llms.txt is a guide to every route). The person applies your changes to their folder."
	folder := "Your folder is your session's own copy. "
	if mode == ModeDirect {
		write = "To read turns, search history or stop a turn, use call_api (GET /docs/llms.txt is a guide to every route)."
		folder = "Your folder is the person's folder. "
	}
	if apply {
		write = "To read turns, search history, stop a turn, or apply your workspace's changes, use call_api (GET /docs/llms.txt is a guide to every route)."
	}
	return "AgentBus tools: ask other saved agents (any vendor) for work (ask_agent), have one review a turn (review_turn), or hand AgentBus a long command and end your turn (run_command). " +
		folder + write + " Work you ask for comes back to your session as a later turn."
}

// CheckInstructions refuses text a turn cannot carry.
func CheckInstructions(b []byte) error {
	switch {
	case len(b) > MaxInstructions:
		return errors.New("it is over 64 KiB")
	case !utf8.Valid(b):
		return errors.New("it is not UTF-8 text")
	case strings.ContainsRune(string(b), 0):
		return errors.New("it holds a NUL byte")
	}
	return nil
}
