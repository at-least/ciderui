// Package ojson is JSON as a page's JavaScript builds it: objects keep their keys'
// order, numbers their literal text, and Marshal writes what JSON.stringify(v, null, 1)
// writes, so a record the Node probes wrote is rewritten byte for byte.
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

// Value is one JSON value: Object, Array, String, Number, Bool or Null. A nil Value is
// JavaScript's undefined: Marshal leaves an object's member of it out and writes it
// as null in an array, as JSON.stringify does.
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

// Float is value as JavaScript writes a number: the shortest text that reads back
// as value, with an exponent below 1e-6 and from 1e21; it panics on NaN or infinity.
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

// With is o and members spread over it, as {...o, ...members}: a key o has keeps its
// place and takes the new value, a new key goes last.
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

// Marshal is JSON.stringify(val, null, 1). It panics if a key or String is not
// valid UTF-8.
func Marshal(val Value) []byte {
	var buf bytes.Buffer
	write(&buf, val, 0, true)
	return buf.Bytes()
}

// MarshalCompact is JSON.stringify(val) with no indentation. It panics if a key
// or String is not valid UTF-8.
func MarshalCompact(val Value) []byte {
	var buf bytes.Buffer
	write(&buf, val, 0, false)
	return buf.Bytes()
}

func write(buf *bytes.Buffer, val Value, depth int, indented bool) {
	indent := func(level int) {
		if !indented {
			return
		}
		buf.WriteByte('\n')
		buf.WriteString(strings.Repeat(" ", level))
	}
	switch typed := val.(type) {
	case Object:
		var defined Object
		for _, member := range typed {
			if member.Value != nil {
				defined = append(defined, member)
			}
		}
		if len(defined) == 0 {
			buf.WriteString("{}")
			return
		}
		buf.WriteByte('{')
		for i, member := range defined {
			if i > 0 {
				buf.WriteByte(',')
			}
			indent(depth + 1)
			quote(buf, member.Key)
			if indented {
				buf.WriteString(": ")
			} else {
				buf.WriteByte(':')
			}
			write(buf, member.Value, depth+1, indented)
		}
		indent(depth)
		buf.WriteByte('}')
	case Array:
		if len(typed) == 0 {
			buf.WriteString("[]")
			return
		}
		buf.WriteByte('[')
		for i, elem := range typed {
			if i > 0 {
				buf.WriteByte(',')
			}
			indent(depth + 1)
			write(buf, elem, depth+1, indented)
		}
		indent(depth)
		buf.WriteByte(']')
	case String:
		quote(buf, string(typed))
	case Number:
		buf.WriteString(string(typed))
	case Bool:
		buf.WriteString(strconv.FormatBool(bool(typed)))
	case Null, nil:
		buf.WriteString("null")
	default:
		panic(fmt.Sprintf("ojson: %T is no Value", typed))
	}
}

// @external: JSON.stringify's escapes: the quote, the backslash, and the control
// characters (\b \f \n \r \t by name, the rest as \u00xx); nothing else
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
