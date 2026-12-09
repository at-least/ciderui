package site_test

import (
	"strings"
	"testing"

	"github.com/at-least/ciderui/go/internal/example"
	"github.com/at-least/ciderui/go/site"
	h "maragu.dev/gomponents/html"
)

func TestFieldRendersTheExamples(t *testing.T) {
	example.Check(t, site.Field{Type: site.FieldTypeEmail, Name: "email", Label: "Email", Autocomplete: "email", Value: "", Error: "", Invalid: false, Help: "", Prefix: "", Attrs: nil}, "../../components/site/field/examples/field.html")
	example.Check(t, site.Field{Type: site.FieldTypeText, Name: "zip", Label: "ZIP Code", Autocomplete: "postal-code", Value: "10001", Error: "", Invalid: false, Help: "", Prefix: "", Attrs: nil}, "../../components/site/field/examples/filled.html")
	example.Check(t, site.Field{Type: site.FieldTypeEmail, Name: "recipient", Label: "Recipient Email Address", Autocomplete: "email", Value: "", Error: "Please enter a valid email address.", Invalid: false, Help: "", Prefix: "", Attrs: nil}, "../../components/site/field/examples/error.html")
	example.Check(t, site.Field{Type: site.FieldTypeText, Name: "sender", Label: "Sender Name", Autocomplete: "name", Value: "", Error: "", Invalid: false, Help: "", Prefix: "", Attrs: h.Disabled()}, "../../components/site/field/examples/disabled.html")
	example.Check(t, site.Field{Type: site.FieldTypeText, Name: "amount", Label: "Other Amount", Autocomplete: "", Value: "", Error: "", Invalid: false, Help: "", Prefix: "$", Attrs: nil}, "../../components/site/field/examples/prefix.html")
	example.Check(t, site.Field{Type: site.FieldTypeEmail, Name: "account", Label: "Account Email", Autocomplete: "email", Value: "", Error: "", Invalid: false, Help: "The same one you use in the app.", Prefix: "", Attrs: nil}, "../../components/site/field/examples/help.html")
}

func TestFieldIsDescribedByItsPrefixThenItsHelpThenItsError(t *testing.T) {
	field := site.Field{Type: site.FieldTypeText, Name: "phone", Label: "Phone", Autocomplete: "", Value: "", Error: "Please enter a number.", Invalid: false, Help: "The number you signed up with.", Prefix: "+1", Attrs: nil}
	want := ` aria-describedby="phone-prefix phone-help phone-error"><label class="cui-field-label" for="phone">Phone</label><span class="cui-field-prefix" id="phone-prefix">+1</span></div><p class="cui-field-help" id="phone-help">The number you signed up with.</p><p class="cui-field-error" id="phone-error">`
	if got := example.Render(field); !strings.Contains(got, want) {
		t.Errorf("a field with a Prefix, a Help and an Error does not name the three to its input in that order, nor write them so:\n got: %s\nwant: …%s…", got, want)
	}
}

func TestFieldOfTheTelTypeWritesATelInput(t *testing.T) {
	field := site.Field{Type: site.FieldTypeTel, Name: "phone", Label: "Phone", Autocomplete: "", Value: "", Error: "", Invalid: false, Help: "", Prefix: "", Attrs: nil}
	want := `<input class="cui-field-input" id="phone" type="tel" name="phone" placeholder=" ">`
	if got := example.Render(field); !strings.Contains(got, want) {
		t.Errorf("a tel field does not bring up the phone keypad\n got: %s\nwant: …%s…", got, want)
	}
}

func TestFieldInvalidWithNoErrorMarksItsInputAlone(t *testing.T) {
	field := site.Field{Type: site.FieldTypeEmail, Name: "email", Label: "Email", Autocomplete: "", Value: "", Error: "", Invalid: true, Help: "", Prefix: "", Attrs: nil}
	want := `<div class="cui-field"><input class="cui-field-input" id="email" type="email" name="email" placeholder=" " aria-invalid="true"><label class="cui-field-label" for="email">Email</label></div>`
	if got := example.Render(field); got != want {
		t.Errorf("a field that is Invalid with no Error did not mark its input alone:\n got: %s\nwant: %s", got, want)
	}
}

func TestFieldPanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*site.Field)
		want   string
	}{
		{"no Name", func(field *site.Field) { field.Name = "" }, "site.Field needs a Name"},
		{"no Label", func(field *site.Field) { field.Label = "" }, "site.Field needs a Label"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := site.Field{Type: site.FieldTypeText, Name: "x", Label: "x", Autocomplete: "", Value: "", Error: "", Invalid: false, Help: "", Prefix: "", Attrs: nil}
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("a Field with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}
