package legacy

import "testing"

func TestRuleListFileTitles4CED40KeepsMapExclusions(t *testing.T) {
	for _, row := range []struct{ file, want string }{
		{"Arena.RUL", ""},
		{"User.rul", ""},
		{".rul", ""},
		{"tour.map", ""},
		{"tour.RuL", "tour"},
		{"cafe\xe9.rul", "cafe\xe9"},
	} {
		if got := listedRuleName("arena", row.file); got != row.want {
			t.Errorf("listed rule %q as %q, want %q", row.file, got, row.want)
		}
	}
	var entry WIN32_FIND_DATAA
	copy(entry.cFileName[:], "Long tour name.rul")
	copy(entry.cAlternateFileName[:], "LONGTO~1.RUL")
	if got := ruleListEntryName(&entry); got != "LONGTO~1.RUL" {
		t.Fatalf("Windows rule-list entry = %q", got)
	}
	clear(entry.cAlternateFileName[:])
	if got := ruleListEntryName(&entry); got != "Long tour name.rul" {
		t.Fatalf("rule-list entry without a short alias = %q", got)
	}
}
