package tools

import (
	"os"
	"regexp"
	"testing"
)

// TestSkillTools: every tool the three skills name is in the table, and no
// retired name or mention of the other product is left in them.
func TestSkillTools(t *testing.T) {
	known := map[string]bool{}
	for _, r := range Table("help@example.test").MountedRows() {
		known[r.Name] = true
	}
	retired := regexp.MustCompile(`hack_(submit|unsubmit|get_checklist|get_my_|join_event|apply_to_event|select_team)\w*|(?i)simple host|simple-host`)
	named := regexp.MustCompile("`(hack_\\w+|find_tools|run_tool|list_rows|read_value|save_file|publish_site|get_site|rollback_site|get_recipe|run_sql|set_notifications|create_upload_link)`")
	for _, s := range []string{"run", "join", "judge"} {
		b, err := os.ReadFile("../web/static/skills/" + s + "-hackathon/SKILL.md")
		if err != nil {
			t.Fatal(err)
		}
		if m := retired.Find(b); m != nil {
			t.Errorf("%s skill holds retired %q", s, m)
		}
		for _, m := range named.FindAllStringSubmatch(string(b), -1) {
			if !known[m[1]] {
				t.Errorf("%s skill names %q, which is not in the tool table", s, m[1])
			}
		}
	}
}
