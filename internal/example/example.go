// Package example normalizes a component's example markup
// (components/<set>/<name>/examples/<id>.html) the way its checks compare it.
package example

import "strings"

func Trimmed(html string) string {
	var want strings.Builder
	for line := range strings.SplitSeq(html, "\n") {
		want.WriteString(strings.TrimSpace(line))
	}
	return want.String()
}
