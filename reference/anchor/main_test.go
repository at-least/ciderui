package main

import (
	"slices"
	"testing"

	"github.com/at-least/ciderui/internal/ojson"
)

func TestLandingVerdictPlacesTheNoteAgainstTheNavsFoot(t *testing.T) {
	cases := []struct {
		name      string
		noteTop   float64
		navBottom float64
		atPageEnd bool
		want      string
	}{
		{
			name:      "exact nav foot",
			noteTop:   52,
			navBottom: 52,
			atPageEnd: false,
			want:      "at the nav's foot",
		},
		{
			name:      "within +1px tolerance",
			noteTop:   53,
			navBottom: 52,
			atPageEnd: false,
			want:      "at the nav's foot",
		},
		{
			name:      "within -1px tolerance",
			noteTop:   51,
			navBottom: 52,
			atPageEnd: false,
			want:      "at the nav's foot",
		},
		{
			name:      "within tolerance takes precedence over page end",
			noteTop:   52.5,
			navBottom: 52,
			atPageEnd: true,
			want:      "at the nav's foot",
		},
		{
			name:      "just under nav beyond -1px tolerance",
			noteTop:   50.99,
			navBottom: 52,
			atPageEnd: false,
			want:      "under the nav",
		},
		{
			name:      "under nav takes precedence over page end",
			noteTop:   10,
			navBottom: 52,
			atPageEnd: true,
			want:      "under the nav",
		},
		{
			name:      "below nav at page end",
			noteTop:   53.01,
			navBottom: 52,
			atPageEnd: true,
			want:      "below the nav, the page at its end",
		},
		{
			name:      "below nav mid page",
			noteTop:   53.01,
			navBottom: 52,
			atPageEnd: false,
			want:      "below the nav",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := landingVerdict(tc.noteTop, tc.navBottom, tc.atPageEnd)
			if got != tc.want {
				t.Errorf("landingVerdict(%v, %v, %v) = %q, want %q", tc.noteTop, tc.navBottom, tc.atPageEnd, got, tc.want)
			}
		})
	}
}

func TestFormatSummaryWritesAPagesLandingInOneLine(t *testing.T) {
	withRules := ojson.Object{
		{Key: "nav", Value: ojson.Object{
			{Key: "id", Value: ojson.String("localnav")},
			{Key: "position", Value: ojson.String("sticky")},
			{Key: "height", Value: ojson.Number("72")},
			{Key: "bottom", Value: ojson.Number("72.00")},
		}},
		{Key: "lands", Value: ojson.String("at the nav's foot")},
		{Key: "note", Value: ojson.Number("72")},
		{Key: "noteScrollMarginTopBefore", Value: ojson.String("0px")},
		{Key: "noteScrollMarginTop", Value: ojson.String("72px")},
		{Key: "noteInlineScrollMarginTop", Value: ojson.String("72px")},
		{Key: "rules", Value: ojson.Object{
			{Key: "found", Value: ojson.Array{
				ojson.Object{
					{Key: "selector", Value: ojson.String(".footnote")},
					{Key: "value", Value: ojson.String("72px")},
				},
				ojson.Object{
					{Key: "selector", Value: ojson.String("#footnote-1")},
					{Key: "value", Value: ojson.String("80px")},
				},
			}},
			{Key: "unreadable", Value: ojson.Number("2")},
		}},
		{Key: "rootScrollPaddingTop", Value: ojson.String("auto")},
	}
	gotWithRules := formatSummary("iphone-18-pro at 1440", withRules)
	wantWithRules := "iphone-18-pro at 1440px (localnav, sticky, 72px): the note at the nav's foot, its top 72px, the nav's foot 72px; scroll-margin-top 0px before the click, 72px after (inline: 72px; set by .footnote { 72px }, #footnote-1 { 80px }; 2 sheets unreadable); the root's scroll-padding-top auto"
	if gotWithRules != wantWithRules {
		t.Errorf("formatSummary(withRules) =\n%q\nwant:\n%q", gotWithRules, wantWithRules)
	}

	withoutRules := ojson.Object{
		{Key: "nav", Value: ojson.Object{
			{Key: "id", Value: ojson.String("ac-localnav")},
			{Key: "position", Value: ojson.String("fixed")},
			{Key: "height", Value: ojson.Number("52")},
			{Key: "bottom", Value: ojson.Number("96")},
		}},
		{Key: "lands", Value: ojson.String("under the nav")},
		{Key: "note", Value: ojson.Number("0")},
		{Key: "noteScrollMarginTopBefore", Value: ojson.String("0px")},
		{Key: "noteScrollMarginTop", Value: ojson.String("0px")},
		{Key: "noteInlineScrollMarginTop", Value: ojson.String("")},
		{Key: "rules", Value: ojson.Object{
			{Key: "found", Value: ojson.Array{}},
			{Key: "unreadable", Value: ojson.Number("0")},
		}},
		{Key: "rootScrollPaddingTop", Value: ojson.String("0px")},
	}
	gotWithoutRules := formatSummary("macbook-air at 390", withoutRules)
	wantWithoutRules := "macbook-air at 390px (ac-localnav, fixed, 52px): the note under the nav, its top 0px, the nav's foot 96px; scroll-margin-top 0px before the click, 0px after (inline: none; set by no readable rule; 0 sheets unreadable); the root's scroll-padding-top 0px"
	if gotWithoutRules != wantWithoutRules {
		t.Errorf("formatSummary(withoutRules) =\n%q\nwant:\n%q", gotWithoutRules, wantWithoutRules)
	}
}

func TestTextWritesAValueAsThePageWouldPrintIt(t *testing.T) {
	cases := []struct {
		value ojson.Value
		want  string
	}{
		{value: ojson.String("sticky"), want: "sticky"},
		{value: ojson.Number("72.00"), want: "72"},
		{value: ojson.Number("bad"), want: "bad"},
		{value: ojson.Bool(true), want: "true"},
		{value: nil, want: "undefined"},
		{value: ojson.Null{}, want: "null"},
		{value: ojson.Object{{Key: "k", Value: ojson.Number("1")}}, want: "{\n \"k\": 1\n}"},
	}
	for _, tc := range cases {
		if got := text(tc.value); got != tc.want {
			t.Errorf("text(%#v) = %q, want %q", tc.value, got, tc.want)
		}
	}
}

func TestQuoteWritesTextAsAJavaScriptStringLiteral(t *testing.T) {
	cases := []struct {
		raw  string
		want string
	}{
		{raw: "footnote-1", want: `"footnote-1"`},
		{raw: `a"b\c`, want: `"a\"b\\c"`},
	}
	for _, tc := range cases {
		if got := quote(tc.raw); got != tc.want {
			t.Errorf("quote(%q) = %s, want %s", tc.raw, got, tc.want)
		}
	}
}

func TestHeldOnlyWhereEveryPageHadAMarkANoteAndANavToRead(t *testing.T) {
	label := ojson.Member{Key: "browser", Value: ojson.String("Chromium 140")}
	landed := ojson.Member{Key: "macbook-air at 390", Value: ojson.Object{{Key: "lands", Value: ojson.String("under the nav")}}}
	noMark := ojson.Member{Key: "airpods-pro at 1440", Value: ojson.Object{{Key: "mark", Value: ojson.Null{}}}}
	noNav := ojson.Member{Key: "airpods-pro at 390", Value: ojson.Object{{Key: "note", Value: ojson.Bool(true)}, {Key: "nav", Value: ojson.Bool(false)}}}
	for _, tc := range []struct {
		name string
		got  ojson.Object
		want bool
	}{
		{name: "every landing read", got: ojson.Object{label, landed}, want: true},
		{name: "a page with no mark", got: ojson.Object{label, landed, noMark}, want: false},
		{name: "a page with no nav", got: ojson.Object{label, noNav, landed}, want: false},
	} {
		if got := held(tc.got); got != tc.want {
			t.Errorf("held(%s) = %t, want %t", tc.name, got, tc.want)
		}
	}
}

func TestSummariesWriteALineForEachLandingReadInTheOrderRead(t *testing.T) {
	entry := func(lands string) ojson.Object {
		return ojson.Object{{Key: "nav", Value: ojson.Object{}}, {Key: "lands", Value: ojson.String(lands)}, {Key: "rules", Value: ojson.Object{}}}
	}
	got := ojson.Object{
		{Key: "browser", Value: ojson.String("Chromium 140")},
		{Key: "macbook-air at 390", Value: entry("under the nav")},
		{Key: "airpods-pro at 1440", Value: ojson.Object{{Key: "mark", Value: ojson.Null{}}}},
		{Key: "iphone-18-pro at 1440", Value: entry("below the nav")},
	}
	lines := summaries(got)
	want := []string{formatSummary("macbook-air at 390", entry("under the nav")), formatSummary("iphone-18-pro at 1440", entry("below the nav"))}
	if !slices.Equal(lines, want) {
		t.Errorf("summaries =\n%q\nwant\n%q", lines, want)
	}
}
