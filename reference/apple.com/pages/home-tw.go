package pages

import "github.com/at-least/ciderui/internal/pagespec"

func homeTw() pagespec.Page {
	s := home()
	s.URL = "https://www.apple.com/tw/"
	return s
}
