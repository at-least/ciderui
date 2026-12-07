package ojson

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// every record the Node probes wrote reads back and writes byte for byte:
// the writer is JSON.stringify(v, null, 1)'s
func TestReferenceRecordsRoundTripByteForByte(t *testing.T) {
	signedIn := regexp.MustCompile(`/reference/(asc|apple-account|developer-account|feedback-assistant)/`)
	files, err := filepath.Glob("../../reference/*/results/*.json")
	if err != nil {
		t.Fatalf("glob reference records: %v", err)
	}
	if len(files) < 50 {
		t.Fatalf("found %d reference records, want at least 50", len(files))
	}
	for _, file := range files {
		// the signed-in sites' records are written in the reader's browser, not by
		// a probe here, some of their objects on one line
		if signedIn.MatchString(file) {
			continue
		}
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		val, err := Parse(raw)
		if err != nil {
			t.Fatalf("Parse(%s): %v", file, err)
		}
		got := Marshal(val)
		// some writers add a newline after the value, some do not
		written, have := string(got), string(raw)
		if written == have || written+"\n" == have {
			continue
		}
		writtenLines, haveLines := strings.Split(written, "\n"), strings.Split(have, "\n")
		differed := false
		for n := 0; n < len(writtenLines) && n < len(haveLines); n++ {
			if writtenLines[n] != haveLines[n] {
				t.Errorf("Marshal(Parse(%s)) line %d is %q, want the file's %q", file, n+1, writtenLines[n], haveLines[n])
				differed = true
				break
			}
		}
		if !differed {
			t.Errorf("Marshal(Parse(%s)) has %d lines, want the file's %d", file, len(writtenLines), len(haveLines))
		}
	}
}

func TestFloatWritesTheShortestTextJavaScriptWrites(t *testing.T) {
	tenth, fifth := 0.1, 0.2
	cases := []struct {
		name  string
		value float64
		want  Number
	}{
		{name: "zero", value: 0, want: "0"},
		{name: "negative zero", value: math.Copysign(0, -1), want: "0"},
		{name: "integer", value: 44, want: "44"},
		{name: "decimal", value: 123.5, want: "123.5"},
		{name: "shortest float representation", value: tenth + fifth, want: "0.30000000000000004"},
		{name: "exponent at 1e21 threshold", value: 1e21, want: "1e+21"},
		{name: "exponent below 1e-6 threshold", value: 1e-7, want: "1e-7"},
		{name: "fixed at -1e-6 threshold", value: -0.000001, want: "-0.000001"},
		{name: "negative with exponent below 1e-6", value: -1e-7, want: "-1e-7"},
		{name: "fixed at 1e20", value: 1e20, want: "100000000000000000000"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Float(tc.value); got != tc.want {
				t.Errorf("Float(%v) = %q, want %q", tc.value, got, tc.want)
			}
		})
	}
}

// a number JSON has no form for stops the writer, naming it
func TestFloatPanicsOnNaNAndInfinity(t *testing.T) {
	t.Parallel()
	for _, value := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		got := panicOf(func() { Float(value) })
		want := fmt.Sprintf("ojson: %v has no JSON form", value)
		if fmt.Sprint(got) != want {
			t.Errorf("Float(%v) panicked with %v, want %q", value, got, want)
		}
	}
}

// panicOf returns what fn panicked with, nil when it did not.
func panicOf(fn func()) (recovered any) {
	defer func() { recovered = recover() }()
	fn()
	return nil
}

func TestObjectGet(t *testing.T) {
	obj := Object{
		{Key: "first", Value: String("alpha")},
		{Key: "second", Value: Number("2")},
	}
	if got := obj.Get("second"); got != Number("2") {
		t.Errorf("Object.Get(%q) = %#v, want %#v", "second", got, Number("2"))
	}
}

func TestObjectGetGivesNilForAKeyItLacks(t *testing.T) {
	t.Parallel()
	if got := (Object{{Key: "first", Value: String("alpha")}}).Get("missing"); got != nil {
		t.Errorf("Object.Get(%q) = %#v, want nil", "missing", got)
	}
}

// as {...o, ...members}: a key o has keeps its place and takes the new value, a new key goes last
func TestObjectWithReplacesInPlaceAndAppendsNew(t *testing.T) {
	t.Parallel()
	orig := Object{{Key: "a", Value: Number("1")}, {Key: "b", Value: Number("2")}}
	got := string(Marshal(orig.With(Member{Key: "a", Value: Number("3")}, Member{Key: "c", Value: Number("4")})))
	want := "{\n \"a\": 3,\n \"b\": 2,\n \"c\": 4\n}"
	if got != want {
		t.Errorf("Marshal(orig.With(a: 3, c: 4)) = %q, want %q", got, want)
	}
}

func TestObjectWithLeavesTheObjectItWasGiven(t *testing.T) {
	t.Parallel()
	orig := Object{{Key: "a", Value: Number("1")}, {Key: "b", Value: Number("2")}}
	orig.With(Member{Key: "a", Value: Number("3")}, Member{Key: "c", Value: Number("4")})
	if got := orig.Get("a"); got != Number("1") {
		t.Errorf("after orig.With(a: 3, c: 4), orig.Get(%q) = %#v, want %#v", "a", got, Number("1"))
	}
}

func TestParseRejectsInvalidInput(t *testing.T) {
	cases := []struct {
		name string
		raw  string
	}{
		{name: "empty input", raw: ""},
		{name: "malformed token", raw: "tru"},
		{name: "invalid object syntax", raw: "{bad}"},
		{name: "invalid object value", raw: `{"a":tru}`},
		{name: "invalid array element", raw: `[tru]`},
		{name: "unclosed empty object", raw: "{"},
		{name: "unclosed object", raw: `{"a":1`},
		{name: "unclosed empty array", raw: "["},
		{name: "unclosed array", raw: `[1,2`},
		{name: "unexpected closing bracket", raw: "]"},
		{name: "unexpected closing brace", raw: "}"},
		{name: "trailing object", raw: "{} {}"},
		{name: "trailing number", raw: "1 2"},
		{name: "trailing comma in an array", raw: "[1,2,]"},
		{name: "trailing comma in an object", raw: `{"a":1,}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			val, err := Parse([]byte(tc.raw))
			if err == nil {
				t.Errorf("Parse(%q) = %#v, nil error; want error", tc.raw, val)
			}
		})
	}
}

// Marshal writes what JSON.stringify(v, null, 1) writes, leaving out an object's undefined member and
// writing null for an array's
func TestMarshalIndentsOneSpaceAsJSONStringifyDoes(t *testing.T) {
	cases := []struct {
		name string
		val  Value
		want string
	}{
		{
			name: "empty object",
			val:  Object{},
			want: `{}`,
		},
		{
			name: "object with only nil members",
			val: Object{
				{Key: "a", Value: nil},
				{Key: "b", Value: nil},
			},
			want: `{}`,
		},
		{
			name: "empty array",
			val:  Array{},
			want: `[]`,
		},
		{
			name: "nested object and array",
			val: Object{
				{Key: "omitted", Value: nil},
				{Key: "list", Value: Array{Number("1"), nil}},
			},
			want: "{\n \"list\": [\n  1,\n  null\n ]\n}",
		},
		{
			name: "array inside an array",
			val:  Array{Array{Number("1")}, Number("2")},
			want: "[\n [\n  1\n ],\n 2\n]",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := string(Marshal(tc.val)); got != tc.want {
				t.Errorf("Marshal(%s) = %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}

// Parse keeps each key in its place, a repeated key and a number's literal text
func TestParseKeepsKeyOrderRepeatedKeysAndNumberText(t *testing.T) {
	const text = `{"b":[1,"s",true,null,{"a":-2.5e3}],"a":"again"}`
	val, err := Parse([]byte(text))
	if err != nil {
		t.Fatalf("Parse(%s): %v", text, err)
	}
	if got := string(MarshalCompact(val)); got != text {
		t.Errorf("MarshalCompact(Parse(%s)) = %s, want the text it read", text, got)
	}
}

// MarshalCompact writes what JSON.stringify(v) writes
func TestMarshalCompactWritesAsJSONStringifyDoes(t *testing.T) {
	cases := []struct {
		name string
		val  Value
		want string
	}{
		{
			name: "empty array",
			val:  Array{},
			want: `[]`,
		},
		{
			name: "nested object and array with nil handling",
			val: Object{
				{Key: "omitted", Value: nil},
				{Key: "list", Value: Array{Number("0"), Number("-12.5e3"), nil, Null{}, Bool(true), Bool(false)}},
				{Key: "nested", Value: Object{
					{Key: "k", Value: String("v")},
					{Key: "drop", Value: nil},
				}},
			},
			want: `{"list":[0,-12.5e3,null,null,true,false],"nested":{"k":"v"}}`,
		},
		{
			name: "html chars unescaped and control chars escaped",
			val:  String("<a & b>\x00\b\f\n\r\t\x1f\"\\"),
			want: `"<a & b>\u0000\b\f\n\r\t\u001f\"\\"`,
		},
		{
			name: "top-level nil",
			val:  nil,
			want: `null`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := string(MarshalCompact(tc.val)); got != tc.want {
				t.Errorf("MarshalCompact(%s) = %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}

// a String or a key that is not UTF-8 stops the writer
func TestMarshalPanicsOnAStringOrKeyThatIsNotUTF8(t *testing.T) {
	cases := []struct {
		name string
		val  Value
	}{
		{name: "invalid string value", val: String("\xff")},
		{name: "invalid object key", val: Object{{Key: "\xff", Value: Number("1")}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Errorf("Marshal(%#v) did not panic, want panic for invalid UTF-8", tc.val)
				}
			}()
			_ = Marshal(tc.val)
		})
	}
}
