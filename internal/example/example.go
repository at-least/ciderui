package example

import "strings"

func Trimmed(html string) string {
	var trimmed strings.Builder
	for line := range strings.SplitSeq(html, "\n") {
		trimmed.WriteString(strings.TrimSpace(line))
	}
	return trimmed.String()
}
