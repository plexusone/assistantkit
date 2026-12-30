package generate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/plexusone/assistantkit/agents"
)

func TestValidateTeamsDir_StepAgentOrLoop(t *testing.T) {
	const loop = `name: fix
type: VEAL
validator: reviewer
actor: writer
max_attempts: 3
`
	tests := []struct {
		name    string
		step    string
		wantErr string
	}{
		{"agent step", `{"name": "review", "agent": "reviewer"}`, ""},
		{"loop step", `{"name": "rewrite", "loop": "fix"}`, ""},
		{"unknown agent", `{"name": "review", "agent": "nobody"}`, "references unknown agent: nobody"},
		{"unknown loop", `{"name": "rewrite", "loop": "missing"}`, "references unknown loop: missing"},
		{"both", `{"name": "rewrite", "agent": "writer", "loop": "fix"}`, "sets both agent and loop"},
		{"neither", `{"name": "rewrite"}`, "has no agent or loop"},
	}
	agentMap := map[string]*agents.Agent{"reviewer": {}, "writer": {}}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for _, sub := range []string{"teams", "loops"} {
				if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			team := `{"name": "t", "agents": ["reviewer", "writer"], "workflow": {"type": "dag", "steps": [` + tt.step + `]}}`
			if err := os.WriteFile(filepath.Join(dir, "teams", "t.json"), []byte(team), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "loops", "fix.yaml"), []byte(loop), 0o600); err != nil {
				t.Fatal(err)
			}

			result := &ValidateResult{}
			validateTeamsDir(dir, agentMap, result)

			if tt.wantErr == "" {
				if len(result.Errors) != 0 {
					t.Fatalf("want no errors, got %+v", result.Errors)
				}
				return
			}
			if len(result.Errors) != 1 || !strings.Contains(result.Errors[0].Message, tt.wantErr) {
				t.Fatalf("want one error containing %q, got %+v", tt.wantErr, result.Errors)
			}
		})
	}
}
