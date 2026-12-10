package reference

import (
	"strconv"
)

// not apple.com's fourth, 1600: no part's rule starts above 1200, so only what the window sizes, up to its
// max-width, reads otherwise there, in the look tables' cases that name it
var Widths = []int{1200, 900, 390}

func px(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) + "px" }
