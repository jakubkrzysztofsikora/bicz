package hooks

// OmvSpec is the oh-my-vibe (omv) command-hook adapter.
//
// omv runs a hook command per event and writes the event JSON on stdin:
// session_id, transcript_path, cwd, hook_event_name, tool_name, tool_input,
// tool_call_id, and for a tool result tool_status ("success" or "failure"),
// tool_output, tool_output_text, tool_error and duration_ms.
//
// It reads a response JSON from stdout, and its shape is its own:
//
//   - a deny is top-level: {"decision": "deny", "reason": "..."};
//   - injected context is {"hook_specific_output": {"additional_context": "..."}};
//   - a plain notice is {"system_message": "..."}.
//
// omv reads additional_context on session_start, post_tool and pre_agent, but
// not on pre_tool, where only a deny, a tool_input rewrite or a system_message
// has an effect. The cue therefore reaches the model at session_start and on
// the tool result, never as a pre_tool rewrite.
//
// A failed tool call is folded into post_tool by the tool_status field rather
// than a separate event, so Fields.ToolStatus carries the classification.
var OmvSpec = &Spec{
	ID:               "omv",
	Wire:             "omv",
	ConfigKind:       "bicz.omv-config",
	TopLevelDecision: true,
	// Credits never block an omv tool call: a deny is reported to the operator
	// as a notice and the call proceeds (docs/PRESSURE_MECHANICS.md: the ledger
	// shapes incentives; it is not a sandbox).
	NeverDeny: true,
	Fields: Fields{
		SessionID:    "session_id",
		EventName:    "hook_event_name",
		ToolName:     "tool_name",
		ToolInput:    "tool_input",
		ToolUseID:    "tool_call_id",
		ToolResponse: "tool_output_text",
		ToolStatus:   "tool_status",

		OutHookSpecific:       "hook_specific_output",
		OutPermissionDecision: "decision",
		OutPermissionReason:   "reason",
		OutAdditionalContext:  "additional_context",
		OutSystemMessage:      "system_message",
		DenyValue:             "deny",
	},
	Events: []EventSpec{
		{Name: "session_start", Kind: KindSessionStart},
		{Name: "pre_tool", Kind: KindPreToolUse, Matcher: "*"},
		{Name: "post_tool", Kind: KindPostToolUse, Matcher: "*"},
		// omv runs pre_agent before each user message and reads additional
		// context there, so it is the per-turn projection refresh.
		{Name: "pre_agent", Kind: KindPreCompact},
	},
}
