package ojson

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

type Value interface{ value() }

type Member struct {
	Key   string
	Value Value
}

type Object []Member

type Array []Value

type String string

type Number string

type Bool bool

type Null struct{}

func (Object) value() {}
func (Array) value()  {}
func (String) value() {}
func (Number) value() {}
func (Bool) value()   {}
func (Null) value()   {}

func Float(value float64) Number {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		panic(fmt.Sprintf("ojson: %v has no JSON form", value))
	}
	if value == 0 {
		return "0"
	}
	if abs := math.Abs(value); abs >= 1e21 || abs < 1e-6 {
		formatted := strconv.FormatFloat(value, 'e', -1, 64)
		mantissa, exp, _ := strings.Cut(formatted, "e")
		sign := exp[0]
		exp = strings.TrimLeft(exp[1:], "0")
		return Number(mantissa + "e" + string(sign) + exp)
	}
	return Number(strconv.FormatFloat(value, 'f', -1, 64))
}

func (o Object) Get(key string) Value {
	for _, member := range o {
		if member.Key == key {
			return member.Value
		}
	}
	return nil
}

func (o Object) With(members ...Member) Object {
	out := append(Object(nil), o...)
	for _, member := range members {
		found := -1
		for i, have := range out {
			if have.Key == member.Key {
				found = i
			}
		}
		if found >= 0 {
			out[found].Value = member.Value
		} else {
			out = append(out, member)
		}
	}
	return out
}

// At follows path from value, a string step a key of an object and an int step an index of an array; nil where a
// step finds nothing, which Num reads as NaN and Truthy and Is as false.
func At(value Value, path ...any) Value {
	for _, step := range path {
		switch step := step.(type) {
		case string:
			obj, ok := value.(Object)
			if !ok {
				return nil
			}
			value = obj.Get(step)
		case int:
			arr, ok := value.(Array)
			if !ok || step < 0 || step >= len(arr) {
				return nil
			}
			value = arr[step]
		default:
			panic(fmt.Sprintf("ojson: a path step is a key or an index, not %T", step))
		}
	}
	return value
}

// Num is a number's value, NaN for anything else: every comparison with it fails, as JavaScript's with undefined.
func Num(value Value) float64 {
	text, ok := value.(Number)
	if !ok {
		return math.NaN()
	}
	parsed, err := strconv.ParseFloat(string(text), 64)
	if err != nil {
		return math.NaN()
	}
	return parsed
}

// Truthy is JavaScript's truthiness of value; nil (undefined) and Null are false.
func Truthy(value Value) bool {
	switch typed := value.(type) {
	case Bool:
		return bool(typed)
	case Number:
		parsed := Num(typed)
		return parsed != 0 && !math.IsNaN(parsed)
	case String:
		return typed != ""
	case Object, Array:
		return true
	}
	return false
}

// Is holds where value is the string want, and for nothing else.
func Is(value Value, want string) bool {
	text, ok := value.(String)
	return ok && string(text) == want
}

func Parse(raw []byte) (Value, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	val, err := parse(decoder)
	if err != nil {
		return nil, fmt.Errorf("ojson: %w", err)
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("ojson: more after the value")
	}
	return val, nil
}

func parse(decoder *json.Decoder) (Value, error) {
	token, err := decoder.Token()
	if err != nil {
		return nil, err
	}
	switch tok := token.(type) {
	case json.Delim:
		switch tok {
		case '{':
			obj := Object{}
			for decoder.More() {
				rawKey, err := decoder.Token()
				if err != nil {
					return nil, err
				}
				key, ok := rawKey.(string)
				if !ok {
					return nil, fmt.Errorf("%v where a key belongs", rawKey)
				}
				val, err := parse(decoder)
				if err != nil {
					return nil, err
				}
				obj = append(obj, Member{Key: key, Value: val})
			}
			if _, err := decoder.Token(); err != nil {
				return nil, err
			}
			return obj, nil
		case '[':
			arr := Array{}
			for decoder.More() {
				val, err := parse(decoder)
				if err != nil {
					return nil, err
				}
				arr = append(arr, val)
			}
			if _, err := decoder.Token(); err != nil {
				return nil, err
			}
			return arr, nil
		}
		return nil, fmt.Errorf("%v where a value belongs", tok)
	case string:
		return String(tok), nil
	case json.Number:
		return Number(tok), nil
	case bool:
		return Bool(tok), nil
	case nil:
		return Null{}, nil
	}
	return nil, fmt.Errorf("%v where a value belongs", token)
}

func Marshal(val Value) []byte {
	var buf bytes.Buffer
	encoder{buf: &buf, indented: true}.write(val, 0)
	return buf.Bytes()
}

func MarshalCompact(val Value) []byte {
	var buf bytes.Buffer
	encoder{buf: &buf}.write(val, 0)
	return buf.Bytes()
}

type encoder struct {
	buf      *bytes.Buffer
	indented bool
}

func (e encoder) indent(level int) {
	if !e.indented {
		return
	}
	e.buf.WriteByte('\n')
	e.buf.WriteString(strings.Repeat(" ", level))
}

func (e encoder) write(val Value, depth int) {
	switch typed := val.(type) {
	case Object:
		var defined Object
		for _, member := range typed {
			if member.Value != nil {
				defined = append(defined, member)
			}
		}
		if len(defined) == 0 {
			e.buf.WriteString("{}")
			return
		}
		e.buf.WriteByte('{')
		for i, member := range defined {
			if i > 0 {
				e.buf.WriteByte(',')
			}
			e.indent(depth + 1)
			quote(e.buf, member.Key)
			if e.indented {
				e.buf.WriteString(": ")
			} else {
				e.buf.WriteByte(':')
			}
			e.write(member.Value, depth+1)
		}
		e.indent(depth)
		e.buf.WriteByte('}')
	case Array:
		if len(typed) == 0 {
			e.buf.WriteString("[]")
			return
		}
		e.buf.WriteByte('[')
		for i, elem := range typed {
			if i > 0 {
				e.buf.WriteByte(',')
			}
			e.indent(depth + 1)
			e.write(elem, depth+1)
		}
		e.indent(depth)
		e.buf.WriteByte(']')
	case String:
		quote(e.buf, string(typed))
	case Number:
		e.buf.WriteString(string(typed))
	case Bool:
		e.buf.WriteString(strconv.FormatBool(bool(typed)))
	case Null, nil:
		e.buf.WriteString("null")
	default:
		panic(fmt.Sprintf("ojson: %T is no Value", typed))
	}
}

func quote(buf *bytes.Buffer, text string) {
	if !utf8.ValidString(text) {
		panic(fmt.Sprintf("ojson: %q is not UTF-8", text))
	}
	buf.WriteByte('"')
	for _, ch := range text {
		switch ch {
		case '"':
			buf.WriteString(`\"`)
		case '\\':
			buf.WriteString(`\\`)
		case '\b':
			buf.WriteString(`\b`)
		case '\f':
			buf.WriteString(`\f`)
		case '\n':
			buf.WriteString(`\n`)
		case '\r':
			buf.WriteString(`\r`)
		case '\t':
			buf.WriteString(`\t`)
		default:
			if ch < 0x20 {
				fmt.Fprintf(buf, `\u%04x`, ch)
			} else {
				buf.WriteRune(ch)
			}
		}
	}
	buf.WriteByte('"')
}
