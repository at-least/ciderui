package browser

import (
	"maps"
	"testing"

	"github.com/mxschmitt/playwright-go"
)

func TestValidateViewport(t *testing.T) {
	cases := []struct {
		name    string
		width   int
		height  int
		wantErr bool
	}{
		{name: "defaults", width: DefaultWidth, height: DefaultHeight, wantErr: false},
		{name: "minimal positive", width: 1, height: 1, wantErr: false},
		{name: "zero width", width: 0, height: DefaultHeight, wantErr: true},
		{name: "zero height", width: DefaultWidth, height: 0, wantErr: true},
		{name: "negative width", width: -10, height: DefaultHeight, wantErr: true},
		{name: "negative height", width: DefaultWidth, height: -10, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateViewport(tc.width, tc.height)
			if gotErr := err != nil; gotErr != tc.wantErr {
				t.Errorf("validateViewport(%d, %d) err=%v, wantErr=%v", tc.width, tc.height, err, tc.wantErr)
			}
		})
	}
}

func TestBuildContextOptions(t *testing.T) {
	t.Run("rejects zero viewport", func(t *testing.T) {
		if _, err := buildContextOptions(Options{Width: 390, Height: 0}); err == nil {
			t.Errorf("buildContextOptions(Height=0) err=nil, want error")
		}
	})

	t.Run("defaults leave media overrides nil", func(t *testing.T) {
		got, err := buildContextOptions(Options{Width: DefaultWidth, Height: DefaultHeight})
		if err != nil {
			t.Fatalf("buildContextOptions() unexpected err: %v", err)
		}
		if got.Viewport == nil || got.Viewport.Width != DefaultWidth || got.Viewport.Height != DefaultHeight {
			t.Errorf("Viewport = %+v, want %dx%d", got.Viewport, DefaultWidth, DefaultHeight)
		}
		if got.ReducedMotion != nil {
			t.Errorf("ReducedMotion = %v, want nil", got.ReducedMotion)
		}
		if got.ForcedColors != nil {
			t.Errorf("ForcedColors = %v, want nil", got.ForcedColors)
		}
		if got.ColorScheme != nil {
			t.Errorf("ColorScheme = %v, want nil", got.ColorScheme)
		}
	})

	t.Run("maps all media flags", func(t *testing.T) {
		got, err := buildContextOptions(Options{
			Width:         390,
			Height:        844,
			ReducedMotion: true,
			ForcedColors:  true,
			Dark:          true,
		})
		if err != nil {
			t.Fatalf("buildContextOptions() unexpected err: %v", err)
		}
		if got.ReducedMotion != playwright.ReducedMotionReduce {
			t.Errorf("ReducedMotion = %v, want %v", got.ReducedMotion, playwright.ReducedMotionReduce)
		}
		if got.ForcedColors != playwright.ForcedColorsActive {
			t.Errorf("ForcedColors = %v, want %v", got.ForcedColors, playwright.ForcedColorsActive)
		}
		if got.ColorScheme != playwright.ColorSchemeDark {
			t.Errorf("ColorScheme = %v, want %v", got.ColorScheme, playwright.ColorSchemeDark)
		}
	})
}

func TestRewriteFontURLs(t *testing.T) {
	cases := []struct {
		name    string
		css     string
		want    string
		wantErr bool
	}{
		{
			name: "rewrites unquoted fonts path",
			css:  `@font-face{src:url(fonts/inter.woff2) format("woff2"),url(fonts/mono.woff2)}`,
			want: `@font-face{src:url(` + fontsOrigin + `inter.woff2) format("woff2"),url(` + fontsOrigin + `mono.woff2)}`,
		},
		{
			name: "leaves css without fonts unchanged",
			css:  `body{color:#000}`,
			want: `body{color:#000}`,
		},
		{
			name:    "rejects double-quoted fonts path",
			css:     `@font-face{src:url("fonts/inter.woff2")}`,
			wantErr: true,
		},
		{
			name:    "rejects single-quoted fonts path",
			css:     `@font-face{src:url('fonts/inter.woff2')}`,
			wantErr: true,
		},
		{
			name:    "rejects parent-relative fonts path",
			css:     `@font-face{src:url(../fonts/inter.woff2)}`,
			wantErr: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := rewriteFontURLs(tc.css)
			if gotErr := err != nil; gotErr != tc.wantErr {
				t.Fatalf("rewriteFontURLs(%q) err=%v, wantErr=%v", tc.css, err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("rewriteFontURLs(%q) = %q, want %q", tc.css, got, tc.want)
			}
		})
	}
}

func TestSiteRouteTarget(t *testing.T) {
	const origin = "https://check.test/"
	cases := []struct {
		name     string
		rawURL   string
		wantPath string
		wantType string
		wantErr  bool
	}{
		{name: "root", rawURL: origin, wantPath: "index.html", wantType: "text/html"},
		{name: "directory", rawURL: origin + "docs/", wantPath: "docs/index.html", wantType: "text/html"},
		{name: "stylesheet with query", rawURL: origin + "site.css?v=2", wantPath: "site.css", wantType: "text/css"},
		{name: "woff2 font", rawURL: origin + "fonts/inter.woff2", wantPath: "fonts/inter.woff2", wantType: "font/woff2"},
		{name: "png image", rawURL: origin + "img/a.png", wantPath: "img/a.png", wantType: "image/png"},
		{name: "svg image", rawURL: origin + "img/a.svg", wantPath: "img/a.svg", wantType: "image/svg+xml"},
		{name: "outside origin", rawURL: "https://other.test/index.html", wantErr: true},
		{name: "unsupported extension", rawURL: origin + "app.js", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotPath, gotType, err := siteRouteTarget(origin, tc.rawURL)
			if gotErr := err != nil; gotErr != tc.wantErr {
				t.Fatalf("siteRouteTarget(%q, %q) err=%v, wantErr=%v", origin, tc.rawURL, err, tc.wantErr)
			}
			if gotPath != tc.wantPath || gotType != tc.wantType {
				t.Errorf("siteRouteTarget(%q, %q) = (%q, %q), want (%q, %q)", origin, tc.rawURL, gotPath, gotType, tc.wantPath, tc.wantType)
			}
		})
	}
}

func TestDecodeReadValues(t *testing.T) {
	t.Run("valid string map", func(t *testing.T) {
		raw := map[string]any{"color": "rgb(0, 0, 0)", "font-size": "17px"}
		got, err := DecodeReadValues("#hero", raw)
		if err != nil {
			t.Fatalf("DecodeReadValues() unexpected err: %v", err)
		}
		want := map[string]string{"color": "rgb(0, 0, 0)", "font-size": "17px"}
		if !maps.Equal(got, want) {
			t.Errorf("DecodeReadValues() = %v, want %v", got, want)
		}
	})

	t.Run("non-map payload", func(t *testing.T) {
		if _, err := DecodeReadValues("#hero", "not-a-map"); err == nil {
			t.Errorf("DecodeReadValues(string) err=nil, want error")
		}
	})

	t.Run("non-string property value", func(t *testing.T) {
		if _, err := DecodeReadValues("#hero", map[string]any{"width": 42}); err == nil {
			t.Errorf("DecodeReadValues(int value) err=nil, want error")
		}
	})
}

func TestDecode(t *testing.T) {
	type sample struct {
		Sheets int `json:"sheets"`
		Scroll int `json:"scroll"`
	}
	t.Run("decodes map into struct", func(t *testing.T) {
		var got sample
		if err := Decode(map[string]any{"sheets": 2, "scroll": 390}, &got); err != nil {
			t.Fatalf("Decode() unexpected err: %v", err)
		}
		want := sample{Sheets: 2, Scroll: 390}
		if got != want {
			t.Errorf("Decode() = %+v, want %+v", got, want)
		}
	})

	t.Run("rejects unmarshalable value", func(t *testing.T) {
		var got sample
		if err := Decode(func() {}, &got); err == nil {
			t.Errorf("Decode(func) err=nil, want error")
		}
	})

	t.Run("rejects type mismatch", func(t *testing.T) {
		var got sample
		if err := Decode(map[string]any{"sheets": "two"}, &got); err == nil {
			t.Errorf("Decode(string for int) err=nil, want error")
		}
	})
}
