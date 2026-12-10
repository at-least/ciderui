package pages

import "github.com/at-least/ciderui/internal/signedinspec"

var media = func() signedinspec.Spec {
	thumb := []string{"border-top-left-radius", "border-top-width", "border-top-style", "background-color", "object-fit", "cursor", "box-shadow"}
	return signedinspec.Spec{
		Path:  "/apps/<app>/distribution/ios/version/inflight",
		Width: 1920,
		Probes: []signedinspec.Probe{
			{Name: "thumb.img", Select: `img[class*="Img-sc"]`, Props: thumb, Box: true},
			{Name: "thumb.frame", Select: `img[class*="Img-sc"]`, Up: 1, Props: thumb, Box: true},
			{Name: "thumb.item", Select: `img[class*="Img-sc"]`, Up: 3, Props: []string{"margin-left", "margin-right", "cursor"}, Box: true},
			{Name: "thumb.row", Select: `img[class*="Img-sc"]`, Up: 5, Props: []string{"display", "margin-top", "gap"}},
		},
	}
}()
