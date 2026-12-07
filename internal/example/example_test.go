package example

import "testing"

func TestTrimmedTrimsEachLinesSidesAndJoinsThem(t *testing.T) {
	t.Parallel()

	for _, row := range []struct{ name, html, want string }{
		{"each line's sides, and the lines joined", "\n  <p>\n\t<b>a</b> \n</p>\n", "<p><b>a</b></p>"},
		{"a line's spaces inside, kept", `  <p class="a b">x y</p>  `, `<p class="a b">x y</p>`},
		{"a tab inside a line, kept", "<p>a\tb</p>", "<p>a\tb</p>"},
		{"a line of spaces alone, gone", "<p>\n   \n</p>", "<p></p>"},
		{"a line ending in a carriage return", "<p>\r\n</p>", "<p></p>"},
		{"one line with nothing to trim", "<p>x</p>", "<p>x</p>"},
		{"no markup", "", ""},
	} {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()
			if got := Trimmed(row.html); got != row.want {
				t.Errorf("Trimmed(%q) = %q, want %q", row.html, got, row.want)
			}
		})
	}
}
