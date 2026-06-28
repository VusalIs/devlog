package keywords

import "strings"

var rules = []struct {
	keywords []string
	hint     string
}{
	{[]string{"cache", "redis"}, "did this improve response time?"},
	{[]string{"fix", "resolve", "bug"}, "was this a production issue you resolved?"},
	{[]string{"perf", "latency", "optim", "speed", "slow", "fast"}, "do you have before/after numbers?"},
	{[]string{"refactor", "rewrite", "cleanup"}, "did this reduce complexity or tech debt?"},
	{[]string{"migrate", "migration"}, "what problem did the migration solve?"},
	{[]string{"implement", "integrate", "add", "feat"}, "what does this unlock for users?"},
	{[]string{"deploy", "scale", "infra"}, "what reliability or scale improvement did this bring?"},
}

func Scan(commits []string) []string {
	seen := map[string]bool{}
	var hints []string
	for _, commit := range commits {
		lower := strings.ToLower(commit)
		for _, rule := range rules {
			for _, kw := range rule.keywords {
				if strings.Contains(lower, kw) {
					if !seen[rule.hint] {
						seen[rule.hint] = true
						hints = append(hints, rule.hint)
					}
					break
				}
			}
		}
	}
	return hints
}

func IsLowSignal(commit string) bool {
	lower := strings.ToLower(strings.TrimSpace(commit))
	lowPrefixes := []string{"chore:", "wip", "typo", "fix typo", "merge"}
	for _, p := range lowPrefixes {
		if strings.HasPrefix(lower, p) {
			return true
		}
	}
	if !strings.Contains(commit, " ") {
		return true
	}
	return false
}
