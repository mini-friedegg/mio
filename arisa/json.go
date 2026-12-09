package arisa

import (
	"bytes"
	"io"
	"strconv"

	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
)

// jsonMarshalOptions는 예전 encoding/json(v1)과 같은 모양으로 인코딩한다.
// 맵 키 정렬, nil 슬라이스·맵은 null, HTML 이스케이프 없음, U+2028·U+2029 이스케이프.
var jsonMarshalOptions = jsonv2.JoinOptions(
	jsonv2.Deterministic(true),
	jsonv2.FormatNilMapAsNull(true),
	jsonv2.FormatNilSliceAsNull(true),
	jsontext.EscapeForHTML(false),
	jsontext.EscapeForJS(true),
)

// jsonUnmarshalOptions는 예전 디코딩 동작을 유지한다.
// 필드 이름 대소문자 무시, 중복 키 허용, 잘못된 UTF-8 허용.
var jsonUnmarshalOptions = jsonv2.JoinOptions(
	jsonv2.MatchCaseInsensitiveNames(true),
	jsontext.AllowDuplicateNames(true),
	jsontext.AllowInvalidUTF8(true),
)

// JSONNumber는 JSON 숫자를 원문 그대로 들고 있는 타입이다.
// v1의 json.Number 자리를 대신해 64비트 ID가 float64로 반올림되지 않게 한다.
type JSONNumber string

func (n JSONNumber) String() string { return string(n) }

func (n JSONNumber) Int64() (int64, error) { return strconv.ParseInt(string(n), 10, 64) }

func (n JSONNumber) Float64() (float64, error) { return strconv.ParseFloat(string(n), 64) }

func (n JSONNumber) MarshalJSONTo(enc *jsontext.Encoder) error {
	if n == "" {
		return enc.WriteValue(jsontext.Value("null"))
	}
	return enc.WriteValue(jsontext.Value(n))
}

// UnmarshalJSONFrom은 숫자와 숫자 문자열을 모두 받는다.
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

// newJSONEncoder는 예전 Encoder와 같은 문자열 이스케이프로 인코더를 만든다.
// indent가 비어 있지 않면 여러 줄로 출력한다.
func newJSONEncoder(w io.Writer, indent string) *jsontext.Encoder {
	opts := []jsontext.Options{jsontext.EscapeForJS(true)}
	if indent != "" {
		opts = append(opts, jsontext.WithIndent(indent))
	}
	return jsontext.NewEncoder(w, opts...)
}

// decodeJSON은 JSON을 map[string]any·[]any·string·bool·nil·JSONNumber로 푼다.
// 숫자를 JSONNumber로 남겨 정밀도를 잃지 않는다.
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
