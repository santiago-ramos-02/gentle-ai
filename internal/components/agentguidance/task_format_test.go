package agentguidance_test

import (
	"os"
	"strings"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/internal/components/agentguidance"
	"github.com/gentleman-programming/gentle-ai/v5/internal/components/reviewassets"
	"github.com/gentleman-programming/gentle-ai/v5/internal/model"
)

// upstreamGuidance undoes this fork's edits to default guidance, so upstream's byte
// baselines keep checking everything else without a fork copy that would conflict on
// every sync: the task line format, and Claude Code's named ODD agents (claude_odd.go)
// where upstream passes model and effort per Agent call.
func upstreamGuidance(agent model.AgentID, content string) string {
	if agent != model.AgentClaudeCode {
		return strings.Replace(content, agentguidance.TaskLineFormat, "", 1)
	}
	return strings.NewReplacer(
		agentguidance.TaskLineFormat, "\n\n### Claude ODD worker assignments\n\nUse the selected role’s values as native Agent `model` and `effort` for ODD, not RDD. Omit `effort` for `default` or when Agent lacks it (requires Claude Code 2.1.292+). General delegation fills only unassigned roles.\n\n"+
			model.RenderClaudeODDAssignments(nil, nil),
		"`odd-explorer`, `odd-worker`, and `odd-verify` run as installed named agents: delegate each class to its agent as the Agent tool's `subagent_type`, and the agent carries the model and effort chosen for it. Follow the installed routing table for which classes have an agent; any other delegation uses the general-purpose agent.",
		"`odd-explorer`, `odd-worker`, and `odd-verify` are worker classes, not installed named agents. Follow the Claude ODD worker assignments table for Agent tool `model` and `effort`, including when to omit `effort`.",
	).Replace(content)
}

// Every agent that receives the ODD rules also receives the one shape its task
// lines must have, exactly once, however many times it is installed.
func TestInstalledRoutingShowsTheTaskLineFormatOnce(t *testing.T) {
	for _, agent := range []model.AgentID{model.AgentClaudeCode, model.AgentCodex, model.AgentOpenCode} {
		t.Run(string(agent), func(t *testing.T) {
			dir := t.TempDir()
			options := agentguidance.RoutingOptions{ReviewContract: reviewassets.ReviewExecutionContractFor}
			var files []string
			for range 2 {
				result, err := agentguidance.InjectRoutingWithOptions(dir, agent, options)
				if err != nil {
					t.Fatal(err)
				}
				if len(result.Files) > 0 {
					files = result.Files
				}
			}
			var installed strings.Builder
			for _, path := range files {
				content, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				installed.Write(content)
			}
			for _, line := range []string{
				"- [ ] T1 (S1, S3) inline · Import keeps the layer order",
				"- [x] T2 (S2) delegated · Attribute table sorts by any column · 95ee74d0",
			} {
				if got := strings.Count(installed.String(), line); got != 1 {
					t.Errorf("%q appears %d times, want 1", line, got)
				}
			}
		})
	}
}
