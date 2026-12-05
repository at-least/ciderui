package console_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	"github.com/at-least/ciderui/go/lucide"
	g "maragu.dev/gomponents"
)

func TestEachPartWritesThePagesClass(t *testing.T) {
	const page = example.PageClass
	example.PagesClass(t, ".", []example.ClassRow{
		{Root: "cui-console-btn", Node: console.ConsoleBtn{Href: "", Label: "x", Submit: false, Variant: console.ConsoleBtnVariantGray, Size: console.ConsoleBtnSizeMedium, Destructive: false, Attrs: nil, Class: page}},
	})
}

func TestEachPartWritesThePagesWords(t *testing.T) {
	intro := intro()
	intro.Intro = &console.ConsolePlayerIntro{Title: "The Feast", Detail: "2 min", Body: "A short one.", StartLabel: "Watch", RestartLabel: "From the Top"}
	end := end()
	end.End = &console.ConsolePlayerEnd{Title: "All Done", ReplayLabel: "Watch Again"}
	tip := validStrip()
	tip.Groups[0].Items[0].Tip = "Hello there."
	player := pausedPlayer()
	player.PlayAriaLabel, player.VolumeAriaLabel, player.MuteAriaLabel, player.ScrubberAriaLabel = "Go", "Loudness", "Silence", "Position"
	player.SubtitlesMenu.AriaLabel, player.FullScreenAriaLabel = "Captions", "Fill Screen"
	sidebar := console.ConsoleSidebar{AriaLabel: "Main", Home: "/home", Wordmark: "Muse", SkipLabel: "Jump to Main", OpenAriaLabel: "Show Menu", CloseAriaLabel: "Hide", Top: nil, Footer: nil, Current: "", Sections: []console.ConsoleMenuSection{
		{Title: "Stories", Items: []console.ConsoleMenuItem{{Href: "/feast", Label: "The Feast", Icon: lucide.Icon{}, Children: nil}}},
	}}
	for _, item := range []struct {
		part  string
		node  g.Node
		words []string
	}{
		{"ConsoleArtwork", console.ConsoleArtwork{Src: "/cover.png", Label: "The cover"}, []string{`src="/cover.png" alt="The cover"`}},
		{"ConsoleArtwork", console.ConsoleArtwork{Src: "", Label: "No Picture Yet"}, []string{">No Picture Yet<"}},
		{
			"ConsoleChart",
			console.ConsoleChart{AriaLabel: "Events: 9", Scale: &console.ConsoleChartScale{Peak: "peak 9", Half: "4.5"}, Empty: "Nothing yet", Axis: console.ConsoleChartAxis{Start: "Nov 1", End: "Nov 7"}, Children: nil},
			[]string{`aria-label="Events: 9"`, ">peak 9<", ">4.5<", ">Nothing yet<", ">Nov 1<", ">Nov 7<"},
		},
		{"ConsoleField", console.ConsoleField{ID: "name", Label: "Name", Error: "Too short.", Control: input()}, []string{">Name<", ">Too short.<"}},
		{"ConsolePlayer", player, []string{
			`data-control="play" aria-label="Go"`, `data-control="volume" min="0" max="100" value="100" aria-label="Loudness"`, `data-control="mute" aria-label="Silence"`,
			`data-control="scrubber" min="0" max="0" value="0" aria-label="Position"`, `data-control="subtitles" aria-label="Captions"`, `data-control="full-screen" aria-label="Fill Screen"`,
		}},
		{"ConsolePlayButton", console.ConsolePlayButton{AriaLabel: "Listen", Words: nil}, []string{`aria-label="Listen"`}},
		{"ConsolePlayButton", console.ConsolePlayButton{AriaLabel: "", Words: &console.ConsolePlayButtonWords{Paused: "Hear It", Playing: "Halt"}}, []string{">Hear It<", ">Halt<"}},
		{
			"ConsoleContent",
			console.ConsoleContent{Sidebar: &sidebar, Back: &console.ConsoleContentBack{Href: "/up", Label: "Up"}, Title: "Takes", Detail: "Every take.", Actions: nil, Children: nil},
			[]string{`aria-label="Show Menu"`, `href="/up"`, ">Up<", ">Takes<", ">Every take.<"},
		},
		{"ConsolePlayerIntro", intro, []string{">The Feast<", ">2 min<", ">A short one.<", ">Watch<", ">From the Top<"}},
		{"ConsolePlayerEnd", end, []string{">All Done<", ">Watch Again<"}},
		{"ConsoleSidebar", sidebar, []string{`aria-label="Main"`, `href="/home"`, ">Muse<", ">Jump to Main<", `aria-label="Hide"`, ">Stories<", `href="/feast"`, ">The Feast<"}},
		{"ConsoleStatus", console.ConsoleStatus{Label: "Down", Detail: "500 · 2 s"}, []string{">Down<", ">500 · 2 s<"}},
		{"ConsoleStrip", tip, []string{">Hello there.<"}},
		{"ConsoleSegmentedControl", console.ConsoleSegmentedControl{AriaLabel: "Show", Name: "show", Segments: segmentedControl().Segments, Value: "picture"}, []string{`role="group" aria-label="Show"`, `name="show"`}},
		{"ConsoleViewer", console.ConsoleViewer{AriaLabel: "Artwork", CloseAriaLabel: "Shut", Src: "", Label: "", Children: nil}, []string{`aria-label="Artwork"`, `aria-label="Shut"`}},
	} {
		got := example.Render(item.node)
		for _, word := range item.words {
			if !strings.Contains(got, word) {
				t.Errorf("%s rendered %s, want %s", item.part, got, word)
			}
		}
	}
}

// @invariant: a page's attributes go on two parts alone, the button and the section (decision 68): a third type
// that grows an Attrs back fails here, where its own test would only miss it
func TestOnlyTheButtonAndTheSectionTakeAttrs(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var with []string
	set := token.NewFileSet()
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(set, name, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(node ast.Node) bool {
			spec, ok := node.(*ast.TypeSpec)
			if !ok {
				return true
			}
			structType, ok := spec.Type.(*ast.StructType)
			if !ok {
				return true
			}
			for _, field := range structType.Fields.List {
				if slices.ContainsFunc(field.Names, func(ident *ast.Ident) bool { return ident.Name == "Attrs" }) {
					with = append(with, spec.Name.Name)
				}
			}
			return true
		})
	}
	slices.Sort(with)
	if want := []string{"ConsoleBtn", "ConsoleSection"}; !slices.Equal(with, want) {
		t.Errorf("types with an Attrs field: %v, want %v", with, want)
	}
}

func TestEachPartWritesThePagesAttrs(t *testing.T) {
	hook := g.Attr("data-hook", "on")
	for _, item := range []struct {
		part string
		node g.Node
	}{
		{"ConsoleBtn", console.ConsoleBtn{Href: "", Label: "x", Submit: false, Variant: console.ConsoleBtnVariantGray, Size: console.ConsoleBtnSizeMedium, Destructive: false, Attrs: hook, Class: ""}},
		{"ConsoleSection", console.ConsoleSection{Title: "x", Detail: "", Attrs: hook, Children: nil}},
	} {
		got := example.Render(item.node)
		root, _, _ := strings.Cut(got, ">")
		if !strings.Contains(root, ` data-hook="on"`) {
			t.Errorf("%s rendered %s, want data-hook=\"on\" on its root", item.part, got)
		}
	}
}
