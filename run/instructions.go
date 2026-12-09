package run

// The instructions every turn gets come from the settings store
// (settings.Store), read at the start of every turn. {session} in them
// becomes the turn's session id, and {tools} how the turn calls AgentBus.

import (
	"strings"

	"github.com/staysup/agentbus/settings"
)

// instructions is the text for a turn of session in mode: the store's, or
// the default when there is no store, with {session} and {folder} filled in
// and trailing space cut. {tools} is left for withTools. "" when the text
// holds nothing else.
func (e *Engine) instructions(session, mode string) (string, error) {
	text := settings.DefaultInstructions
	if e.cfg.Settings != nil {
		var err error
		if text, _, err = e.cfg.Settings.Instructions(); err != nil {
			return "", err
		}
	}
	return e.fillInstructions(text, session, mode), nil
}

// fillInstructions is text, the store's instructions, for a turn of
// session in mode: {session} and {folder} filled in and trailing space cut.
func (e *Engine) fillInstructions(text, session, mode string) string {
	text = strings.ReplaceAll(text, "{folder}", settings.FolderText(mode))
	return strings.TrimRight(strings.ReplaceAll(text, "{session}", session), " \t\r\n")
}

// agentText is what a turn is told of its saved agent: its name, and its
// description when it has one. The same words for every harness. "" for a
// turn with no saved agent.
func agentText(name, description string) string {
	if name == "" {
		return ""
	}
	text := `You are the AgentBus agent "` + name + `".`
	if d := strings.TrimSpace(description); d != "" {
		text += "\nWhat you are for: " + d
	}
	return text
}

// withTools fills {tools} in text, a turn's instructions of session: how
// the turn calls AgentBus, by the agentbus MCP tools when tools, else that
// it cannot (an agent reaches AgentBus through tools only), with the session
// named in it. apply is [agent_api] apply: the text offers applying only
// when the turn may, naming workspace as the workspace to apply. mode is the
// turn's mode: a Direct turn's edits land in the person's folder at once,
// and the text says so rather than speaking of a copy.
func withTools(text, session, workspace string, tools, apply bool, mode string) string {
	how := settings.NoToolsText(apply, mode)
	if tools {
		how = settings.ToolsText(apply, mode)
	}
	how = strings.ReplaceAll(how, "{session}", session)
	how = strings.ReplaceAll(how, "{workspace}", workspace)
	return strings.ReplaceAll(text, "{tools}", how)
}
