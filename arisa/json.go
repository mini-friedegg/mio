package arisa

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"sync"

	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
)

var jsonMarshalOptions = jsonv2.JoinOptions(
	jsonv2.Deterministic(true),
	jsonv2.FormatNilMapAsNull(true),
	jsonv2.FormatNilSliceAsNull(true),
	jsontext.EscapeForHTML(false),
	jsontext.EscapeForJS(true),
)

var jsonUnmarshalOptions = jsonv2.JoinOptions(
	jsonv2.MatchCaseInsensitiveNames(true),
	jsontext.AllowDuplicateNames(true),
	jsontext.AllowInvalidUTF8(true),
)

type JSONNumber string

func (n JSONNumber) String() string { return string(n) }

func (n JSONNumber) Int64() (int64, error) { return strconv.ParseInt(string(n), 10, 64) }

func (n JSONNumber) Float64() (float64, error) { return strconv.ParseFloat(string(n), 64) }

func (n JSONNumber) MarshalJSONTo(enc *jsontext.Encoder) error {
	if n == "" {
		return enc.WriteValue(jsontext.Value("null"))
	}
	value := jsontext.Value(n)
	if value.IsValid() {
		return enc.WriteValue(value)
	}
	return enc.WriteValue(jsontext.Value(strconv.Quote(string(n))))
}

func (n *JSONNumber) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	value, err := dec.ReadValue()
	if err != nil {
		return err
	}
	value = bytes.TrimSpace(value)
	if len(value) == 0 || string(value) == "null" {
		*n = ""
		return nil
	}
	if value[0] == '"' {
		var s string
		if err := jsonv2.Unmarshal(value, &s, jsonUnmarshalOptions); err != nil {
			return err
		}
		*n = JSONNumber(s)
		return nil
	}
	*n = JSONNumber(value)
	return nil
}

type FlexInt64 int64

func (n FlexInt64) Int64() int64 { return int64(n) }

func (n FlexInt64) String() string { return strconv.FormatInt(int64(n), 10) }

func (n FlexInt64) MarshalJSONTo(enc *jsontext.Encoder) error {
	return enc.WriteValue(jsontext.Value(n.String()))
}

func (n *FlexInt64) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	value, err := dec.ReadValue()
	if err != nil {
		return err
	}
	text := strings.TrimSpace(string(value))
	if text == "" || text == "null" {
		*n = 0
		return nil
	}
	text = strings.Trim(text, `"`)
	text = strings.TrimSpace(text)
	if text == "" {
		*n = 0
		return nil
	}
	parsed, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		if f, ferr := strconv.ParseFloat(text, 64); ferr == nil {
			*n = FlexInt64(f)
			return nil
		}
		return fmt.Errorf("arisa: expected an integer, got %s", value)
	}
	*n = FlexInt64(parsed)
	return nil
}

func jsonBool(v any) bool {
	switch value := v.(type) {
	case bool:
		return value
	case string:
		return value == "true" || value == "1"
	case JSONNumber:
		n, err := value.Int64()
		return err == nil && n != 0
	}
	return false
}

type jsonDecoder struct {
	dec *jsontext.Decoder
	brd *bytes.Reader
	srd *strings.Reader
}

var jsonDecoders = sync.Pool{New: func() any {
	dec := jsontext.NewDecoder(strings.NewReader(""), jsontext.AllowDuplicateNames(true), jsontext.AllowInvalidUTF8(true))
	return &jsonDecoder{dec: dec, brd: &bytes.Reader{}, srd: &strings.Reader{}}
}}

func (d *jsonDecoder) resetBytes(raw []byte) {
	d.brd.Reset(raw)
	d.dec.Reset(d.brd, jsontext.AllowDuplicateNames(true), jsontext.AllowInvalidUTF8(true))
}

func (d *jsonDecoder) resetString(raw string) {
	d.srd.Reset(raw)
	d.dec.Reset(d.srd, jsontext.AllowDuplicateNames(true), jsontext.AllowInvalidUTF8(true))
}

func decodeJSON(raw []byte) (any, error) {
	d := jsonDecoders.Get().(*jsonDecoder)
	defer jsonDecoders.Put(d)
	d.resetBytes(raw)
	return readJSONDocument(d.dec)
}

func decodeJSONString(raw string) (any, error) {
	d := jsonDecoders.Get().(*jsonDecoder)
	defer jsonDecoders.Put(d)
	d.resetString(raw)
	return readJSONDocument(d.dec)
}

func readJSONDocument(dec *jsontext.Decoder) (any, error) {
	value, err := readJSONValue(dec)
	if err != nil {
		return nil, err
	}
	if dec.PeekKind() != 0 {
		return nil, fmt.Errorf("arisa: unexpected data after JSON value")
	}
	return value, nil
}

func readJSONValue(dec *jsontext.Decoder) (any, error) {
	tok, err := dec.ReadToken()
	if err != nil {
		return nil, err
	}
	return readJSONToken(dec, tok)
}

func readJSONToken(dec *jsontext.Decoder, tok jsontext.Token) (any, error) {
	switch tok.Kind() {
	case '{':
		return readJSONObject(dec)
	case '[':
		return readJSONArray(dec)
	case '"':
		return tok.String(), nil
	case 't':
		return true, nil
	case 'f':
		return false, nil
	case 'n':
		return nil, nil
	}
	return JSONNumber(tok.String()), nil
}

func readJSONObject(dec *jsontext.Decoder) (any, error) {
	object := make(map[string]any)
	for {
		key, err := dec.ReadToken()
		if err != nil {
			return nil, err
		}
		if key.Kind() == '}' {
			return object, nil
		}
		name := key.String()
		value, err := readJSONValue(dec)
		if err != nil {
			return nil, err
		}
		object[name] = value
	}
}

func readJSONArray(dec *jsontext.Decoder) (any, error) {
	array := make([]any, 0, 4)
	for {
		tok, err := dec.ReadToken()
		if err != nil {
			return nil, err
		}
		if tok.Kind() == ']' {
			return array, nil
		}
		value, err := readJSONToken(dec, tok)
		if err != nil {
			return nil, err
		}
		array = append(array, value)
	}
}
