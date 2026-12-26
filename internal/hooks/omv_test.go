package hooks

import (
	"bytes"
	"encoding/json"
	"testing"
)

// omv reads a top-level deny and a hook_specific_output context, and the
// adapter never blocks: a deny is downgraded to a system_message notice.
func TestOmvSpecWritesItsOwnShape(t *testing.T) {
	r := &runner{spec: OmvSpec, eventName: "pre_tool"}

	var out bytes.Buffer
	if err := r.write(&out, result{context: "bicz context: balance 100 mc"}); err != nil {
		t.Fatalf("write context: %v", err)
	}
	var got struct {
		HookSpecific struct {
			AdditionalContext string `json:"additional_context"`
		} `json:"hook_specific_output"`
		Decision string `json:"decision"`
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("context JSON: %v (raw %q)", err, out.String())
	}
	if got.Decision != "" {
		t.Errorf("context response set decision %q", got.Decision)
	}
	if got.HookSpecific.AdditionalContext != "bicz context: balance 100 mc" {
		t.Errorf("additional_context = %q", got.HookSpecific.AdditionalContext)
	}

	out.Reset()
	if err := r.write(&out, result{deny: "insufficient_credit: cannot reserve 5000 mc"}); err != nil {
		t.Fatalf("write deny: %v", err)
	}
	raw := out.String()
	if bytes.Contains(out.Bytes(), []byte(`"decision"`)) {
		t.Errorf("omv deny was not downgraded, output: %s", raw)
	}
	var notice map[string]string
	if err := json.Unmarshal(out.Bytes(), &notice); err != nil {
		t.Fatalf("notice JSON: %v (raw %q)", err, raw)
	}
	if notice["system_message"] == "" {
		t.Errorf("downgraded deny carried no system_message: %s", raw)
	}
}

// The omv adapter must never emit a blocking decision, whatever the outcome.
func TestOmvSpecNeverBlocks(t *testing.T) {
	if !OmvSpec.NeverDeny {
		t.Fatal("OmvSpec.NeverDeny is false: credits would block an omv tool call")
	}
}
