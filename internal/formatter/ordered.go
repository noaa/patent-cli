package formatter

import (
	"bytes"
	"encoding/json"
	"strings"
)

// StatusFor returns "ok" or "empty" for a successful response.
func StatusFor(n int) string {
	if n == 0 {
		return "empty"
	}
	return "ok"
}

// MarshalOrdered marshals m with keys in the given order (absent keys are
// skipped, keys not listed are dropped).
func MarshalOrdered(m map[string]interface{}, keys []string, minify bool) string {
	var sb strings.Builder
	sb.WriteByte('{')
	first := true
	for _, k := range keys {
		v, ok := m[k]
		if !ok {
			continue
		}
		if !first {
			sb.WriteByte(',')
		}
		first = false
		kb, _ := json.Marshal(k)
		vb := marshalNoEscape(v)
		sb.Write(kb)
		sb.WriteByte(':')
		sb.Write(vb)
	}
	sb.WriteByte('}')
	if minify {
		return sb.String()
	}
	var out bytes.Buffer
	if json.Indent(&out, []byte(sb.String()), "", "  ") != nil {
		return sb.String()
	}
	return out.String()
}

// marshalNoEscape marshals v without escaping <, >, & (e.g. "<=" in conditions).
func marshalNoEscape(v interface{}) []byte {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.Encode(v)
	return bytes.TrimRight(buf.Bytes(), "\n")
}
