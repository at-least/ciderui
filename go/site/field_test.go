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

func TestFieldKeepsThePagesOtherARIA(t *testing.T) {
	shown := field(site.FieldTypeText, thtml.Input{Name: "invoice", ARIA: thtml.ARIA{Autocomplete: thtml.AriaAutocompleteNone}}, "Invoice")
	shown.Error = "Too short."
	want := `aria-autocomplete="none" aria-describedby="invoice-error" aria-invalid="true"`
	if got := example.Render(shown); !strings.Contains(got, want) {
		t.Errorf("a field with an Error dropped the aria-autocomplete the page wrote on its input\n got: %s\nwant it holding: %s", got, want)
	}
}
