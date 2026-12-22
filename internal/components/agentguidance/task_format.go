package agentguidance

// taskLineFormat gives the ODD rules one exact task line to copy. The routing
// canon only names the fields, so agents wrote checkboxes, tables, and plain
// bullets, and odd.features (internal/api/odd.go) counts checkboxes alone.
//
// It is added at install time, not in RenderRouting: upstream pins a digest of
// that text per runtime, and every upstream wording change would conflict.
const taskLineFormat = "\n\n### Task line format (MANDATORY)\n\n" +
	"Write every line of `## Tasks` in `odd/tasks/<feature-name>.md` exactly like these:\n\n" +
	"```md\n" +
	"- [ ] T1 (S1, S3) inline · Import keeps the layer order\n" +
	"- [x] T2 (S2) delegated · Attribute table sorts by any column · 95ee74d0\n" +
	"- [ ] T3 (S4) inline · Export to PDF · blocked: waiting for the printer API key\n" +
	"- [ ] T4 (S5) inline · Reminder emails · dropped\n" +
	"```\n\n" +
	"- The order is checkbox, task ID, linked specs, route, what the task delivers, then its result. `[x]` means done, and its result is the commit, or the RED/GREEN evidence when there is no commit.\n" +
	"- Never use a table, a bullet without a checkbox, a nested list, or bold. Put longer notes and evidence in `## Log`. Use checkboxes nowhere else in the document, because tools count them to show progress.\n" +
	"- When you next update an unfinished document that uses another shape, rewrite its task lines in this one and keep their IDs and status.\n"
