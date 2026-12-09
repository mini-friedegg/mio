package arisa

import (
	"bytes"
	"io"
	"strconv"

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

func newJSONEncoder(w io.Writer, indent string) *jsontext.Encoder {
	opts := []jsontext.Options{jsontext.EscapeForJS(true)}
	if indent != "" {
		opts = append(opts, jsontext.WithIndent(indent))
	}
	return jsontext.NewEncoder(w, opts...)
}

func decodeJSON(raw []byte) (any, error) {
	dec := jsontext.NewDecoder(bytes.NewReader(raw), jsontext.AllowDuplicateNames(true), jsontext.AllowInvalidUTF8(true))
	value, err := dec.ReadValue()
	if err != nil {
		return nil, err
	}
	return jsonValueToGo(value)
}

func jsonValueToGo(value jsontext.Value) (any, error) {
	if len(value) == 0 {
		return nil, nil
	}
	switch value[0] {
	case '{':
		var members map[string]jsontext.Value
		if err := jsonv2.Unmarshal(value, &members, jsonUnmarshalOptions); err != nil {
			return nil, err
		}
		out := make(map[string]any, len(members))
		for key, member := range members {
			decoded, err := jsonValueToGo(member)
			if err != nil {
				return nil, err
			}
			out[key] = decoded
		}
		return out, nil
	case '[':
		var elements []jsontext.Value
		if err := jsonv2.Unmarshal(value, &elements, jsonUnmarshalOptions); err != nil {
			return nil, err
		}
		out := make([]any, len(elements))
		for i, element := range elements {
			decoded, err := jsonValueToGo(element)
			if err != nil {
				return nil, err
			}
			out[i] = decoded
		}
		return out, nil
	case '"':
		var s string
		if err := jsonv2.Unmarshal(value, &s, jsonUnmarshalOptions); err != nil {
			return nil, err
		}
		return s, nil
	case 't':
		return true, nil
	case 'f':
		return false, nil
	case 'n':
		return nil, nil
	default:
		return JSONNumber(bytes.TrimSpace(value)), nil
	}
}
