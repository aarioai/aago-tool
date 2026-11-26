package openapi

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func writeYAML(path string, doc *Document) error {
	var b strings.Builder
	b.WriteString("openapi: ")
	writeYAMLScalar(&b, doc.OpenAPI)
	b.WriteByte('\n')

	b.WriteString("info:\n")
	writeYAMLValue(&b, mustMap(doc.Info), 1)

	if len(doc.Servers) > 0 {
		b.WriteString("servers:\n")
		writeYAMLValue(&b, mustSlice(doc.Servers), 1)
	}
	if len(doc.Tags) > 0 {
		b.WriteString("tags:\n")
		writeYAMLValue(&b, mustSlice(doc.Tags), 1)
	}

	b.WriteString("paths:\n")
	// stable path order
	paths := mustMap(doc.Paths)
	keys := mapKeys(paths)
	sortStrings(keys)
	for _, k := range keys {
		writeIndent(&b, 1)
		b.WriteString(quoteKey(k))
		b.WriteString(":\n")
		writeYAMLValue(&b, paths[k], 2)
	}

	if doc.Components != nil {
		b.WriteString("components:\n")
		writeYAMLValue(&b, mustMap(doc.Components), 1)
	}

	return os.WriteFile(path, []byte(b.String()), 0o644)
}

func mustMap(v any) map[string]any {
	raw, err := json.Marshal(v)
	if err != nil {
		return map[string]any{}
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return map[string]any{}
	}
	return m
}

func mustSlice(v any) []any {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	var s []any
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil
	}
	return s
}

func mapKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

func quoteKey(k string) string {
	if strings.ContainsAny(k, ":#{}[],&*!|>'\"%@ \t") || strings.HasPrefix(k, "/") {
		return quoteYAMLString(k)
	}
	return k
}

func writeYAMLValue(b *strings.Builder, v any, indent int) {
	switch x := v.(type) {
	case map[string]any:
		if len(x) == 0 {
			writeIndent(b, indent)
			b.WriteString("{}\n")
			return
		}
		keys := mapKeys(x)
		sortStrings(keys)
		for _, k := range keys {
			writeIndent(b, indent)
			b.WriteString(quoteKey(k))
			b.WriteString(":")
			child := x[k]
			switch child.(type) {
			case map[string]any:
				m := child.(map[string]any)
				if len(m) == 0 {
					b.WriteString(" {}\n")
					continue
				}
				b.WriteByte('\n')
				writeYAMLValue(b, child, indent+1)
			case []any:
				s := child.([]any)
				if len(s) == 0 {
					b.WriteString(" []\n")
					continue
				}
				b.WriteByte('\n')
				writeYAMLValue(b, child, indent+1)
			default:
				b.WriteByte(' ')
				writeYAMLScalar(b, child)
				b.WriteByte('\n')
			}
		}
	case []any:
		if len(x) == 0 {
			writeIndent(b, indent)
			b.WriteString("[]\n")
			return
		}
		for _, item := range x {
			writeIndent(b, indent)
			b.WriteString("-")
			switch item.(type) {
			case map[string]any, []any:
				b.WriteByte('\n')
				writeYAMLValue(b, item, indent+1)
			default:
				b.WriteByte(' ')
				writeYAMLScalar(b, item)
				b.WriteByte('\n')
			}
		}
	default:
		writeIndent(b, indent)
		writeYAMLScalar(b, x)
		b.WriteByte('\n')
	}
}

func writeYAMLScalar(b *strings.Builder, v any) {
	switch x := v.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		if x {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case float64:
		if x == float64(int64(x)) {
			b.WriteString(strconv.FormatInt(int64(x), 10))
		} else {
			b.WriteString(strconv.FormatFloat(x, 'f', -1, 64))
		}
	case string:
		b.WriteString(quoteYAMLString(x))
	default:
		b.WriteString(quoteYAMLString(fmt.Sprint(x)))
	}
}

func quoteYAMLString(s string) string {
	if s == "" {
		return `""`
	}
	needs := strings.ContainsAny(s, ":#{}[],&*!|>'\"%@`") ||
		strings.Contains(s, "\n") ||
		strings.HasPrefix(s, " ") ||
		strings.HasSuffix(s, " ") ||
		s == "true" || s == "false" || s == "null" ||
		strings.Contains(s, "://")
	if !needs {
		if _, err := strconv.ParseFloat(s, 64); err == nil {
			needs = true
		}
	}
	if !needs {
		return s
	}
	esc := strings.ReplaceAll(s, `\`, `\\`)
	esc = strings.ReplaceAll(esc, `"`, `\"`)
	esc = strings.ReplaceAll(esc, "\n", `\n`)
	return `"` + esc + `"`
}

func writeIndent(b *strings.Builder, n int) {
	for i := 0; i < n; i++ {
		b.WriteString("  ")
	}
}

func sortStrings(a []string) {
	for i := 1; i < len(a); i++ {
		j := i
		for j > 0 && a[j-1] > a[j] {
			a[j-1], a[j] = a[j], a[j-1]
			j--
		}
	}
}
