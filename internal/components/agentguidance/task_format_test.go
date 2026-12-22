package agentguidance_test

import (
	"os"
	"strings"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/internal/components/agentguidance"
	"github.com/gentleman-programming/gentle-ai/v5/internal/components/reviewassets"
	"github.com/gentleman-programming/gentle-ai/v5/internal/model"
)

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
