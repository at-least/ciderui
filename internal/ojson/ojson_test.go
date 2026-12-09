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

func TestAtFollowsKeysAndIndicesAndIsNilWhereAStepFindsNothing(t *testing.T) {
	value := Object{{Key: "rows", Value: Array{Object{{Key: "id", Value: String("a")}}, Null{}}}}
	cases := []struct {
		name string
		path []any
		want Value
	}{
		{name: "a key then an index then a key", path: []any{"rows", 0, "id"}, want: String("a")},
		{name: "a null kept", path: []any{"rows", 1}, want: Null{}},
		{name: "no path", path: nil, want: value},
		{name: "a key the object lacks", path: []any{"cols"}, want: nil},
		{name: "an index past the end", path: []any{"rows", 2}, want: nil},
		{name: "a negative index", path: []any{"rows", -1}, want: nil},
		{name: "a key of an array", path: []any{"rows", "id"}, want: nil},
		{name: "an index of an object", path: []any{0}, want: nil},
		{name: "a key of a null", path: []any{"rows", 1, "id"}, want: nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := At(value, tc.path...)
			if string(MarshalCompact(got)) != string(MarshalCompact(tc.want)) || (got == nil) != (tc.want == nil) {
				t.Errorf("At(value, %v) = %#v, want %#v", tc.path, got, tc.want)
			}
		})
	}
}

func TestAtPanicsOnAStepThatIsNeitherKeyNorIndex(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Errorf("At(value, 1.5) did not panic")
		}
	}()
	At(Array{String("a")}, 1.5)
}

func TestNumIsANumbersValueAndNaNForAnythingElse(t *testing.T) {
	if got := Num(Number("-2.5e1")); got != -25 {
		t.Errorf("Num(-2.5e1) = %v, want -25", got)
	}
	for _, value := range []Value{nil, Null{}, String("123"), Bool(true), Number("bad"), Array{Number("1")}} {
		if got := Num(value); !math.IsNaN(got) {
			t.Errorf("Num(%#v) = %v, want NaN", value, got)
		}
	}
}

func TestTruthyIsJavaScriptsTruthiness(t *testing.T) {
	cases := []struct {
		name  string
		value Value
		want  bool
	}{
		{name: "undefined", value: nil, want: false},
		{name: "null", value: Null{}, want: false},
		{name: "false", value: Bool(false), want: false},
		{name: "true", value: Bool(true), want: true},
		{name: "zero", value: Number("0"), want: false},
		{name: "a number that does not parse", value: Number("bad"), want: false},
		{name: "non-zero", value: Number("2"), want: true},
		{name: "empty string", value: String(""), want: false},
		{name: "non-empty string", value: String("x"), want: true},
		{name: "empty object", value: Object{}, want: true},
		{name: "empty array", value: Array{}, want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Truthy(tc.value); got != tc.want {
				t.Errorf("Truthy(%#v) = %v, want %v", tc.value, got, tc.want)
			}
		})
	}
}

func TestIsHoldsOnlyForTheStringWanted(t *testing.T) {
	cases := []struct {
		value Value
		want  string
		held  bool
	}{
		{value: String("true"), want: "true", held: true},
		{value: String("false"), want: "true", held: false},
		{value: Bool(true), want: "true", held: false},
		{value: nil, want: "", held: false},
		{value: Null{}, want: "", held: false},
		{value: String(""), want: "", held: true},
	}
	for _, tc := range cases {
		if got := Is(tc.value, tc.want); got != tc.held {
			t.Errorf("Is(%#v, %q) = %v, want %v", tc.value, tc.want, got, tc.held)
		}
	}
}
