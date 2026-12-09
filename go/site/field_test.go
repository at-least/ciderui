package site_test

import (
	"strings"
	"testing"

	"github.com/at-least/ciderui/go/internal/example"
	"github.com/at-least/ciderui/go/site"
	"github.com/newlix/thtml"
)

func field(kind site.FieldType, input thtml.Input, label string) site.Field {
	return site.Field{Type: kind, Input: input, Label: label, Error: "", Invalid: false, Help: "", Prefix: ""}
}

func autocomplete(token thtml.Autocomplete) []thtml.Autocomplete { return []thtml.Autocomplete{token} }

func TestFieldRendersTheExamples(t *testing.T) {
	email, text := site.FieldTypeEmail, site.FieldTypeText
	withError := field(email, thtml.Input{Name: "recipient", Autocomplete: autocomplete(thtml.AutocompleteEmail)}, "Recipient Email Address")
	withError.Error = "Please enter a valid email address."
	prefix := field(text, thtml.Input{Name: "amount"}, "Other Amount")
	prefix.Prefix = "$"
	help := field(email, thtml.Input{Name: "account", Autocomplete: autocomplete(thtml.AutocompleteEmail)}, "Account Email")
	help.Help = "The same one you use in the app."
	for _, tc := range []struct {
		path  string
		field site.Field
	}{
		{"field", field(email, thtml.Input{Name: "email", Autocomplete: autocomplete(thtml.AutocompleteEmail)}, "Email")},
		{"filled", field(text, thtml.Input{Name: "zip", Autocomplete: autocomplete(thtml.AutocompletePostalCode), Value: new("10001")}, "ZIP Code")},
		{"error", withError},
		{"disabled", field(text, thtml.Input{Name: "sender", Autocomplete: autocomplete(thtml.AutocompleteName), Disabled: true}, "Sender Name")},
		{"prefix", prefix},
		{"help", help},
	} {
		example.Check(t, tc.field, "../../components/site/field/examples/"+tc.path+".html")
	}
}

func TestFieldIsDescribedByItsPrefixThenItsHelpThenItsError(t *testing.T) {
	shown := field(site.FieldTypeText, thtml.Input{Name: "phone"}, "Phone")
	shown.Error, shown.Help, shown.Prefix = "Please enter a number.", "The number you signed up with.", "+1"
	want := ` aria-describedby="phone-prefix phone-help phone-error" aria-invalid="true"><label for="phone" class="cui-field-label">Phone</label><span class="cui-field-prefix" id="phone-prefix">+1</span></div><p class="cui-field-help" id="phone-help">The number you signed up with.</p><p class="cui-field-error" id="phone-error">`
	if got := example.Render(shown); !strings.Contains(got, want) {
		t.Errorf("a field with a Prefix, a Help and an Error does not name the three to its input in that order, nor write them so:\n got: %s\nwant: …%s…", got, want)
	}
}

func TestFieldOfTheTelTypeWritesATelInput(t *testing.T) {
	want := `type="tel"`
	if got := example.Render(field(site.FieldTypeTel, thtml.Input{Name: "phone"}, "Phone")); !strings.Contains(got, want) {
		t.Errorf("a tel field does not bring up the phone keypad\n got: %s\nwant: …%s…", got, want)
	}
}

func TestFieldKeepsWhatThePageWroteOnItsInput(t *testing.T) {
	shown := field(site.FieldTypeText, thtml.Input{Name: "code", Required: true, Pattern: "[0-9]{6}", Inputmode: thtml.InputmodeNumeric, Class: []thtml.Class{"tracking-widest"}}, "Code")
	got := example.Render(shown)
	for _, want := range []string{`required`, `pattern="[0-9]{6}"`, `inputmode="numeric"`, `class="cui-field-input tracking-widest"`} {
		if !strings.Contains(got, want) {
			t.Errorf("a field lost what the page wrote on its input\n got: %s\nwant: …%s…", got, want)
		}
	}
}

func TestFieldKeepsThePagesOtherARIA(t *testing.T) {
	shown := field(site.FieldTypeText, thtml.Input{Name: "invoice", ARIA: thtml.ARIA{Autocomplete: thtml.AriaAutocompleteNone}}, "Invoice")
	shown.Error = "Too short."
	want := `aria-autocomplete="none" aria-describedby="invoice-error" aria-invalid="true"`
	if got := example.Render(shown); !strings.Contains(got, want) {
		t.Errorf("a field whose input carries the page's aria-autocomplete wrote\n got: %s\nwant it holding: %s", got, want)
	}
}

func TestFieldInvalidWithNoErrorMarksItsInputAlone(t *testing.T) {
	shown := field(site.FieldTypeEmail, thtml.Input{Name: "email"}, "Email")
	shown.Invalid = true
	got := example.Render(shown)
	if !strings.Contains(got, `aria-invalid="true"`) || strings.Contains(got, "aria-describedby") || strings.Contains(got, "cui-field-error") {
		t.Errorf("a field that is Invalid with no Error did not mark its input alone:\n got: %s", got)
	}
}

func TestFieldPanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*site.Field)
		want   string
	}{
		{"no Name", func(f *site.Field) { f.Input.Name = "" }, "site.Field.Input needs a Name"},
		{"no Label", func(f *site.Field) { f.Label = "" }, "site.Field needs a Label"},
		{"the input's Type", func(f *site.Field) { f.Input = thtml.Input{Name: "x", Type: thtml.InputTypeEmail} }, "site.Field writes its Input's Type itself: leave Type out, and set what the part's own fields offer"},
		{"the input's ID", func(f *site.Field) { f.Input = thtml.Input{Name: "x", ID: "y"} }, "site.Field writes its Input's ID itself: leave ID out, and set what the part's own fields offer"},
		{"the input's Placeholder", func(f *site.Field) { f.Input = thtml.Input{Name: "x", Placeholder: "y"} }, "site.Field writes its Input's Placeholder itself: leave Placeholder out, and set what the part's own fields offer"},
		{"the input's aria-describedby", func(f *site.Field) {
			f.Input = builtApart(thtml.Input{Name: "x", ARIA: thtml.ARIA{Describedby: []thtml.ID{"y"}}})
		}, "site.Field writes its Input's ARIA.Describedby itself: leave ARIA.Describedby out, and set what the part's own fields offer"},
		{"the input's aria-invalid", func(f *site.Field) {
			f.Input = builtApart(thtml.Input{Name: "x", ARIA: thtml.ARIA{Invalid: thtml.True}})
		}, "site.Field writes its Input's ARIA.Invalid itself: leave ARIA.Invalid out, and set what the part's own fields offer"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := field(site.FieldTypeText, thtml.Input{Name: "x"}, "x")
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("a Field with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}
