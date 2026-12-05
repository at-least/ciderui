package console_test

import (
	"bytes"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

const playerPoster = "data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHdpZHRoPSIxNjAwIiBoZWlnaHQ9IjkwMCI+PHJlY3Qgd2lkdGg9IjE2MDAiIGhlaWdodD0iOTAwIiBmaWxsPSIjNGE2YjhhIi8+PGNpcmNsZSBjeD0iMTE4MCIgY3k9IjMwMCIgcj0iMTQwIiBmaWxsPSIjZThjMjdhIi8+PHJlY3QgeT0iNjIwIiB3aWR0aD0iMTYwMCIgaGVpZ2h0PSIyODAiIGZpbGw9IiMyZjRhM2EiLz48L3N2Zz4="

const playerStill = "data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHdpZHRoPSIxNjAwIiBoZWlnaHQ9IjkwMCI+PHJlY3Qgd2lkdGg9IjE2MDAiIGhlaWdodD0iOTAwIiBmaWxsPSIjNmE0YThhIi8+PGNpcmNsZSBjeD0iNDIwIiBjeT0iMzIwIiByPSIxNjAiIGZpbGw9IiNmMGQwYTAiLz48cmVjdCB5PSI2NDAiIHdpZHRoPSIxNjAwIiBoZWlnaHQ9IjI2MCIgZmlsbD0iIzNhMmE0YSIvPjwvc3ZnPg=="

func subtitlesMenu() *console.ConsoleChoiceMenu {
	return &console.ConsoleChoiceMenu{AriaLabel: "Subtitles", Columns: []console.ConsoleChoiceColumn{
		{Column: "voices", Title: "Voices", Options: []console.ConsoleChoiceOption{
			{Label: "English", Value: "en", Lang: "en"},
			{Label: "中文", Value: "zh-Hant", Lang: "zh-Hant"},
		}},
		{Column: "subtitles", Title: "Subtitles", Options: []console.ConsoleChoiceOption{
			{Label: "Off", Value: "off", Lang: ""},
			{Label: "English", Value: "en", Lang: "en"},
			{Label: "中文", Value: "zh-Hant", Lang: "zh-Hant"},
		}},
	}, Checked: ""}
}

func pausedPlayer() console.ConsolePlayer {
	return console.ConsolePlayer{
		Video:               h.Video(h.Poster(playerPoster), h.Preload("none"), g.Attr("playsinline")),
		PlayAriaLabel:       "Play",
		VolumeAriaLabel:     "Volume",
		MuteAriaLabel:       "Mute",
		ScrubberAriaLabel:   "Playback position",
		SubtitlesMenu:       subtitlesMenu(),
		FullScreenAriaLabel: "Full Screen",
		FullScreenControls:  nil,
		Intro:               nil,
		End:                 nil,
		Popovers:            nil,
	}
}

func stills() console.ConsolePlayer {
	player := pausedPlayer()
	player.Video = h.Div(h.Class("relative"), h.Img(h.Class("absolute inset-0 size-full object-contain"), h.Src(playerStill), h.Alt("")))
	return player
}

func intro() console.ConsolePlayer {
	player := stills()
	player.Intro = &console.ConsolePlayerIntro{Title: "The Wedding", Detail: "8 min 33 s", Body: "The bride was late, and the old dog knew why.", StartLabel: "Play", RestartLabel: "Start Over"}
	return player
}

func end() console.ConsolePlayer {
	player := stills()
	player.End = &console.ConsolePlayerEnd{Title: "Finished", ReplayLabel: "Play Again"}
	return player
}

var playerExamples = map[string]console.ConsolePlayer{
	"intro":  intro(),
	"paused": pausedPlayer(),
}

type scriptSets struct{ old, new string }

const (
	playerRoot      = `<div class="cui-console-player"`
	headingAtRest   = `data-control="heading"></p>`
	headingSet      = `data-control="heading">The Wedding · Scene 2　The Vows · S02-03</p>`
	endBodyAtRest   = `<div class="cui-console-player-end-body"></div>`
	endBodySet      = `<div class="cui-console-player-end-body"><p>Once approved, the other 9 languages are recorded.</p><button class="cui-console-btn" data-variant="filled" type="button">Approve Recordings</button><a class="cui-console-player-text-btn" href="#next">Next: The Wedding Feast ›</a></div>`
	volumeAtRest    = `value="100" aria-label="Volume" style="--cui-console-player-value: 100%"`
	volumeSet       = `value="50" aria-label="Volume" style="--cui-console-player-value: 50%"`
	playAtRest      = `data-control="play" aria-label="Play"`
	playSet         = `data-control="play" aria-label="Pause"`
	cueAtRest       = `<span class="cui-console-player-cue"></span>`
	cueSet          = `<span class="cui-console-player-cue" lang="en">Everyone stood when the bride came in, and the old dog barked once.</span>`
	scrubAtRest     = `max="0" value="0" aria-label="Playback position" aria-valuetext="0:00" style="--cui-console-player-value: 0%"`
	elapsedAtRest   = `data-control="elapsed">0:00</time>`
	remainingAtRest = `data-control="remaining">-0:00</time>`
)

var playedFiveSeconds = []scriptSets{
	{headingAtRest, headingSet},
	{volumeAtRest, volumeSet},
	{playAtRest, playSet},
	{scrubAtRest, `max="62" value="5" aria-label="Playback position" aria-valuetext="0:05" style="--cui-console-player-value: 8.064516129032258%"`},
	{elapsedAtRest, `data-control="elapsed">0:05</time>`},
	{remainingAtRest, `data-control="remaining">-0:57</time>`},
}

func fullScreen() console.ConsolePlayer {
	player := stills()
	player.FullScreenControls = g.Group{
		h.Button(h.Class("cui-console-player-text-btn"), h.Type("button"), g.Text("Report a Problem")),
		h.Button(h.Class("cui-console-player-text-btn"), h.Type("button"), g.Text("Next to Watch › 3")),
	}
	return player
}

// @invariant: mutates ConsolePlayer's rest markup in place so browser tests measure realistic script states.
var playerStateExamples = map[string]struct {
	rest console.ConsolePlayer
	sets []scriptSets
}{
	"playing":     {pausedPlayer(), append([]scriptSets{{playerRoot + ">", playerRoot + ` data-state="playing">`}}, playedFiveSeconds...)},
	"hidden":      {pausedPlayer(), append([]scriptSets{{playerRoot + ">", playerRoot + ` data-state="playing" data-controls="hidden">`}}, playedFiveSeconds...)},
	"stills":      {stills(), append([]scriptSets{{playerRoot + ">", playerRoot + ` data-state="playing">`}, {cueAtRest, cueSet}}, playedFiveSeconds...)},
	"full-screen": {fullScreen(), append([]scriptSets{{playerRoot + ">", playerRoot + ` data-state="playing" data-full-screen>`}, {cueAtRest, cueSet}}, playedFiveSeconds...)},
	"end": {end(), []scriptSets{
		{playerRoot + ">", playerRoot + ` data-end>`},
		{headingAtRest, headingSet},
		{endBodyAtRest, endBodySet},
		{volumeAtRest, volumeSet},
		{scrubAtRest, `max="62" value="62" aria-label="Playback position" aria-valuetext="1:02" style="--cui-console-player-value: 100%"`},
		{elapsedAtRest, `data-control="elapsed">1:02</time>`},
	}},
}

func TestPlayerStateExamplesAreItsOutputAsTheScriptSetsIt(t *testing.T) {
	for id, state := range playerStateExamples {
		html := example.Render(state.rest)
		for _, set := range state.sets {
			if count := strings.Count(html, set.old); count != 1 {
				t.Fatalf("%s: the script's change from %q found %d times in the player at rest, want 1", id, set.old, count)
			}
			html = strings.Replace(html, set.old, set.new, 1)
		}
		example.Check(t, g.Raw(html), "console/console-player/examples/"+id+".html", "")
	}
}

func TestPlayerExamplesAreRenderedOrState(t *testing.T) {
	entries, err := os.ReadDir("../../components/console/console-player/examples")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, entry := range entries {
		got = append(got, strings.TrimSuffix(entry.Name(), ".html"))
	}
	want := slices.Collect(maps.Keys(playerExamples))
	want = slices.AppendSeq(want, maps.Keys(playerStateExamples))
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("examples %q, want the rendered and the state ones %q", got, want)
	}
}

func TestPlayerRendersTheExamples(t *testing.T) {
	update := os.Getenv("UPDATE_GOLDEN") == "1"
	for id, player := range playerExamples {
		path := "console/console-player/examples/" + id + ".html"
		if update {
			html := example.Render(player)
			for _, tag := range []string{"<video", "<div", "<input", "<button", "<p ", "<p>", "<time", "<img"} {
				html = strings.ReplaceAll(html, "><"+tag[1:], ">\n"+tag)
			}
			if err := os.WriteFile("../../components/"+path, []byte(html+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		example.Check(t, player, path, "UPDATE_GOLDEN=1 go test ./go/console writes the player's examples")
	}
}

func TestPlayerWritesNoMenuButtonWithoutItsMenu(t *testing.T) {
	player := pausedPlayer()
	player.SubtitlesMenu = nil
	got := example.Render(player)
	if strings.Contains(got, "popover") || strings.Contains(got, `data-control="subtitles"`) {
		t.Errorf("a player with no menu wrote one: %s", got)
	}
}

func TestPlayerWritesItsFullScreenControlsFirstInTheButtonsRow(t *testing.T) {
	player := pausedPlayer()
	if got := example.Render(player); strings.Contains(got, "cui-console-player-full-screen-controls") {
		t.Errorf("a player with no FullScreenControls wrote their row: %s", got)
	}
	player.FullScreenControls = h.Button(h.Class("cui-console-player-text-btn"), h.Type("button"), g.Text("Report"))
	want := `<div class="cui-console-player-buttons"><div class="cui-console-player-full-screen-controls"><button class="cui-console-player-text-btn" type="button">Report</button></div><button class="cui-console-player-btn"`
	if got := example.Render(player); !strings.Contains(got, want) {
		t.Errorf("the page's controls are not first in the buttons' row:\n got: %s\nwant: …%s…", got, want)
	}
}

func TestPlayerWritesThePagesPopoversAsItsLastChild(t *testing.T) {
	player := pausedPlayer()
	player.Popovers = h.Div(h.Class("cui-console-popover"), h.ID("report"), g.Attr("popover"))
	want := `<div class="cui-console-popover" id="report" popover></div></div>`
	if got := example.Render(player); !strings.HasSuffix(got, want) {
		t.Errorf("the page's popover is not the player's last child:\n got: %s\nwant: …%s", got, want)
	}
}

func TestPlayerMarksEachControl(t *testing.T) {
	for name, player := range map[string]console.ConsolePlayer{"paused": pausedPlayer(), "intro": intro(), "end": end()} {
		got := example.Render(player)
		controls := map[string][]string{
			"paused": {"play", "volume", "mute", "subtitles", "full-screen", "scrubber", "elapsed", "remaining", "heading", "preview"},
			"intro":  {"start", "restart"},
			"end":    {"replay"},
		}[name]
		for _, control := range controls {
			if count := strings.Count(got, `data-control="`+control+`"`); count != 1 {
				t.Errorf("%s: data-control=%q written %d times, want 1", name, control, count)
			}
		}
	}
}

func TestPlayerPanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*console.ConsolePlayer)
		want   string
	}{
		{"no Video", func(p *console.ConsolePlayer) { p.Video = nil }, "console.ConsolePlayer needs a Video"},
		{"no PlayAriaLabel", func(p *console.ConsolePlayer) { p.PlayAriaLabel = "" }, "console.ConsolePlayer needs a PlayAriaLabel"},
		{"no VolumeAriaLabel", func(p *console.ConsolePlayer) { p.VolumeAriaLabel = "" }, "console.ConsolePlayer needs a VolumeAriaLabel"},
		{"no MuteAriaLabel", func(p *console.ConsolePlayer) { p.MuteAriaLabel = "" }, "console.ConsolePlayer needs a MuteAriaLabel"},
		{"no ScrubberAriaLabel", func(p *console.ConsolePlayer) { p.ScrubberAriaLabel = "" }, "console.ConsolePlayer needs a ScrubberAriaLabel"},
		{"no FullScreenAriaLabel", func(p *console.ConsolePlayer) { p.FullScreenAriaLabel = "" }, "console.ConsolePlayer needs a FullScreenAriaLabel"},
		{"a SubtitlesMenu with no AriaLabel", func(p *console.ConsolePlayer) { p.SubtitlesMenu.AriaLabel = "" }, "console.ConsolePlayer.SubtitlesMenu needs an AriaLabel"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := pausedPlayer()
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("a Player with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}

func TestPlayerIntroPanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*console.ConsolePlayer)
		want   string
	}{
		{"no Title", func(p *console.ConsolePlayer) { p.Intro.Title = "" }, "console.ConsolePlayer.Intro needs a Title"},
		{"no StartLabel", func(p *console.ConsolePlayer) { p.Intro.StartLabel = "" }, "console.ConsolePlayer.Intro needs a StartLabel"},
		{"no RestartLabel", func(p *console.ConsolePlayer) { p.Intro.RestartLabel = "" }, "console.ConsolePlayer.Intro needs a RestartLabel"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := intro()
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("a Player whose Intro has %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}

func TestPlayerEndPanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*console.ConsolePlayer)
		want   string
	}{
		{"no Title", func(p *console.ConsolePlayer) { p.End.Title = "" }, "console.ConsolePlayer.End needs a Title"},
		{"no ReplayLabel", func(p *console.ConsolePlayer) { p.End.ReplayLabel = "" }, "console.ConsolePlayer.End needs a ReplayLabel"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := end()
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("a Player whose End has %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}

func TestPlayerIntroWritesNoDetailOrBodyItHasNone(t *testing.T) {
	player := intro()
	player.Intro.Detail, player.Intro.Body = "", ""
	want := `<p class="cui-console-player-intro-title">The Wedding</p><div class="cui-console-player-intro-actions">`
	if got := example.Render(player); !strings.Contains(got, want) {
		t.Errorf("the intro with no Detail or Body wrote a line for one, not its title then its actions: %s", got)
	}
}

func TestPlayerWritesNothingWhenSubtitlesMenuIsInvalid(t *testing.T) {
	player := pausedPlayer()
	player.SubtitlesMenu.Columns = nil
	var buf bytes.Buffer
	var recovered any
	func() {
		defer func() { recovered = recover() }()
		if err := player.Render(&buf); err != nil {
			t.Errorf("Render error = %v, want panic", err)
		}
	}()
	if got, want := recovered, "console.ConsoleChoiceMenu needs Columns"; got != want {
		t.Errorf("panic = %v, want %q", got, want)
	}
	if got := buf.String(); got != "" {
		t.Errorf("wrote %q before panicking, want empty", got)
	}
}
