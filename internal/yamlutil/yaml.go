// Package yamlutil provides a lightweight, deterministic YAML subset parser and
// encoder tailored for Agent Skills frontmatter and harness configuration files.
package yamlutil

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// OrderedMap preserves insertion order for deterministic YAML serialization.
type OrderedMap struct {
	Keys   []string
	Values map[string]any
}

// NewOrderedMap creates an empty OrderedMap.
func NewOrderedMap() *OrderedMap {
	return &OrderedMap{
		Values: make(map[string]any),
	}
}

// Set inserts or updates key with val, preserving order for existing keys.
func (m *OrderedMap) Set(key string, val any) {
	if m.Values == nil {
		m.Values = make(map[string]any)
	}
	if _, exists := m.Values[key]; !exists {
		m.Keys = append(m.Keys, key)
	}
	m.Values[key] = val
}

// Get retrieves key from the map.
func (m *OrderedMap) Get(key string) (any, bool) {
	if m == nil || m.Values == nil {
		return nil, false
	}
	v, ok := m.Values[key]
	return v, ok
}

// GetString returns the string value for key, or empty string if absent.
func (m *OrderedMap) GetString(key string) (string, bool) {
	v, ok := m.Get(key)
	if !ok || v == nil {
		return "", false
	}
	switch t := v.(type) {
	case string:
		return t, true
	case bool:
		return strconv.FormatBool(t), true
	case int:
		return strconv.Itoa(t), true
	case int64:
		return strconv.FormatInt(t, 10), true
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64), true
	default:
		return fmt.Sprintf("%v", v), true
	}
}

// Delete removes a key from the OrderedMap.
func (m *OrderedMap) Delete(key string) {
	if m == nil || m.Values == nil {
		return
	}
	if _, ok := m.Values[key]; !ok {
		return
	}
	delete(m.Values, key)
	filtered := make([]string, 0, len(m.Keys)-1)
	for _, k := range m.Keys {
		if k != key {
			filtered = append(filtered, k)
		}
	}
	m.Keys = filtered
}

// Len returns the number of entries.
func (m *OrderedMap) Len() int {
	if m == nil {
		return 0
	}
	return len(m.Keys)
}

type line struct {
	num    int
	indent int
	raw    string
	text   string // trimmed left
}

// Parse parses a YAML document whose root is a mapping into an OrderedMap.
func Parse(input string) (*OrderedMap, error) {
	rawLines := strings.Split(strings.ReplaceAll(input, "\r\n", "\n"), "\n")
	lines := make([]line, 0, len(rawLines))
	for i, rl := range rawLines {
		trimmed := strings.TrimLeft(rl, " ")
		indent := len(rl) - len(trimmed)
		if strings.HasPrefix(trimmed, "\t") {
			return nil, fmt.Errorf("line %d: tabs are not allowed for YAML indentation", i+1)
		}
		lines = append(lines, line{
			num:    i + 1,
			indent: indent,
			raw:    rl,
			text:   trimmed,
		})
	}

	idx := skipBlankAndComments(lines, 0)
	if idx >= len(lines) {
		return NewOrderedMap(), nil
	}
	if lines[idx].text == "---" {
		idx = skipBlankAndComments(lines, idx+1)
		if idx >= len(lines) {
			return NewOrderedMap(), nil
		}
	}

	val, nextIdx, err := parseMapping(lines, idx, lines[idx].indent)
	if err != nil {
		return nil, err
	}
	nextIdx = skipBlankAndComments(lines, nextIdx)
	if nextIdx < len(lines) && lines[nextIdx].text != "..." {
		return nil, fmt.Errorf("line %d: unexpected content %q", lines[nextIdx].num, lines[nextIdx].text)
	}
	return val, nil
}

func skipBlankAndComments(lines []line, idx int) int {
	for idx < len(lines) {
		t := strings.TrimSpace(lines[idx].text)
		if t == "" || strings.HasPrefix(t, "#") {
			idx++
			continue
		}
		break
	}
	return idx
}

func parseMapping(lines []line, idx int, baseIndent int) (*OrderedMap, int, error) {
	m := NewOrderedMap()
	for {
		idx = skipBlankAndComments(lines, idx)
		if idx >= len(lines) {
			break
		}
		l := lines[idx]
		if l.text == "..." || l.text == "---" {
			break
		}
		if l.indent < baseIndent {
			break
		}
		if l.indent > baseIndent {
			return nil, idx, fmt.Errorf("line %d: unexpected indentation (got %d, expected %d)", l.num, l.indent, baseIndent)
		}
		if strings.HasPrefix(l.text, "- ") || l.text == "-" {
			break
		}

		key, rest, ok := splitKeyValue(l.text)
		if !ok {
			return nil, idx, fmt.Errorf("line %d: expected key: value pair, got %q", l.num, l.text)
		}
		key = unquoteKey(key)
		rest = stripInlineComment(strings.TrimSpace(rest))

		idx++
		if rest == "" {
			// Nested mapping, sequence, or empty value.
			next := skipBlankAndComments(lines, idx)
			if next >= len(lines) || lines[next].indent <= baseIndent {
				m.Set(key, "")
				idx = next
				continue
			}
			if strings.HasPrefix(lines[next].text, "- ") || lines[next].text == "-" {
				seq, nextIdx, err := parseSequence(lines, next, lines[next].indent)
				if err != nil {
					return nil, nextIdx, err
				}
				m.Set(key, seq)
				idx = nextIdx
			} else {
				sub, nextIdx, err := parseMapping(lines, next, lines[next].indent)
				if err != nil {
					return nil, nextIdx, err
				}
				m.Set(key, sub)
				idx = nextIdx
			}
			continue
		}

		if isBlockScalarHeader(rest) {
			s, nextIdx, err := parseBlockScalar(lines, idx, baseIndent, rest)
			if err != nil {
				return nil, nextIdx, err
			}
			m.Set(key, s)
			idx = nextIdx
			continue
		}

		val, err := parseInlineValue(rest, l.num)
		if err != nil {
			return nil, idx, err
		}
		m.Set(key, val)
	}
	return m, idx, nil
}

func parseSequence(lines []line, idx int, baseIndent int) ([]any, int, error) {
	var seq []any
	for {
		idx = skipBlankAndComments(lines, idx)
		if idx >= len(lines) {
			break
		}
		l := lines[idx]
		if l.indent < baseIndent {
			break
		}
		if l.indent > baseIndent {
			return nil, idx, fmt.Errorf("line %d: unexpected sequence indentation", l.num)
		}
		if !strings.HasPrefix(l.text, "- ") && l.text != "-" {
			break
		}

		afterDash := ""
		if len(l.text) > 2 {
			afterDash = strings.TrimSpace(l.text[2:])
		}
		afterDashNoComment := stripInlineComment(afterDash)
		idx++

		if afterDashNoComment == "" {
			next := skipBlankAndComments(lines, idx)
			if next >= len(lines) || lines[next].indent <= baseIndent {
				seq = append(seq, "")
				idx = next
				continue
			}
			if strings.HasPrefix(lines[next].text, "- ") || lines[next].text == "-" {
				subSeq, nextIdx, err := parseSequence(lines, next, lines[next].indent)
				if err != nil {
					return nil, nextIdx, err
				}
				seq = append(seq, subSeq)
				idx = nextIdx
			} else {
				subMap, nextIdx, err := parseMapping(lines, next, lines[next].indent)
				if err != nil {
					return nil, nextIdx, err
				}
				seq = append(seq, subMap)
				idx = nextIdx
			}
			continue
		}

		// Inline mapping item starting on the same line as "- key: val"
		if k, r, ok := splitKeyValue(afterDash); ok {
			itemMap := NewOrderedMap()
			k = unquoteKey(k)
			r = stripInlineComment(strings.TrimSpace(r))
			itemIndent := baseIndent + 2
			if r == "" {
				next := skipBlankAndComments(lines, idx)
				if next < len(lines) && lines[next].indent > itemIndent {
					if strings.HasPrefix(lines[next].text, "- ") || lines[next].text == "-" {
						subSeq, nextIdx, err := parseSequence(lines, next, lines[next].indent)
						if err != nil {
							return nil, nextIdx, err
						}
						itemMap.Set(k, subSeq)
						idx = nextIdx
					} else {
						subMap, nextIdx, err := parseMapping(lines, next, lines[next].indent)
						if err != nil {
							return nil, nextIdx, err
						}
						itemMap.Set(k, subMap)
						idx = nextIdx
					}
				} else {
					itemMap.Set(k, "")
				}
			} else if isBlockScalarHeader(r) {
				s, nextIdx, err := parseBlockScalar(lines, idx, itemIndent, r)
				if err != nil {
					return nil, nextIdx, err
				}
				itemMap.Set(k, s)
				idx = nextIdx
			} else {
				v, err := parseInlineValue(r, l.num)
				if err != nil {
					return nil, idx, err
				}
				itemMap.Set(k, v)
			}

			// Parse any additional keys belonging to this sequence item mapping.
			next := skipBlankAndComments(lines, idx)
			if next < len(lines) && lines[next].indent >= itemIndent && !strings.HasPrefix(lines[next].text, "- ") {
				restMap, nextIdx, err := parseMapping(lines, next, lines[next].indent)
				if err != nil {
					return nil, nextIdx, err
				}
				for _, rk := range restMap.Keys {
					itemMap.Set(rk, restMap.Values[rk])
				}
				idx = nextIdx
			}
			seq = append(seq, itemMap)
			continue
		}

		if isBlockScalarHeader(afterDashNoComment) {
			s, nextIdx, err := parseBlockScalar(lines, idx, baseIndent, afterDashNoComment)
			if err != nil {
				return nil, nextIdx, err
			}
			seq = append(seq, s)
			idx = nextIdx
			continue
		}

		val, err := parseInlineValue(afterDashNoComment, l.num)
		if err != nil {
			return nil, idx, err
		}
		seq = append(seq, val)
	}
	return seq, idx, nil
}

func isBlockScalarHeader(s string) bool {
	return s == ">" || s == ">-" || s == ">+" || s == "|" || s == "|-" || s == "|+"
}

func parseBlockScalar(lines []line, idx int, parentIndent int, header string) (string, int, error) {
	folded := strings.HasPrefix(header, ">")
	chompStrip := strings.HasSuffix(header, "-")
	chompKeep := strings.HasSuffix(header, "+")

	var blockLines []string
	contentIndent := -1

	for idx < len(lines) {
		l := lines[idx]
		if strings.TrimSpace(l.raw) == "" {
			blockLines = append(blockLines, "")
			idx++
			continue
		}
		if l.indent <= parentIndent {
			break
		}
		if contentIndent == -1 {
			contentIndent = l.indent
		}
		if l.indent < contentIndent {
			break
		}
		blockLines = append(blockLines, l.raw[contentIndent:])
		idx++
	}

	// Count trailing blank lines
	trailingBlanks := 0
	for i := len(blockLines) - 1; i >= 0 && blockLines[i] == ""; i-- {
		trailingBlanks++
	}
	trimmed := blockLines[:len(blockLines)-trailingBlanks]

	var result string
	if folded {
		var b strings.Builder
		for i, bl := range trimmed {
			if i > 0 {
				if bl == "" {
					b.WriteByte('\n')
				} else if trimmed[i-1] == "" {
					b.WriteByte('\n')
				} else {
					b.WriteByte(' ')
				}
			}
			b.WriteString(bl)
		}
		result = b.String()
	} else {
		result = strings.Join(trimmed, "\n")
	}

	if chompStrip {
		// No trailing newline
	} else if chompKeep {
		if len(trimmed) > 0 {
			result += "\n"
		}
		result += strings.Repeat("\n", trailingBlanks)
	} else {
		if len(trimmed) > 0 {
			result += "\n"
		}
	}

	return result, idx, nil
}

func splitKeyValue(s string) (string, string, bool) {
	inSingle := false
	inDouble := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\\' && inDouble && i+1 < len(s) {
			i++
			continue
		}
		if c == '\'' && !inDouble {
			inSingle = !inSingle
			continue
		}
		if c == '"' && !inSingle {
			inDouble = !inDouble
			continue
		}
		if !inSingle && !inDouble && c == ':' {
			if i+1 == len(s) || s[i+1] == ' ' || s[i+1] == '\t' {
				key := strings.TrimSpace(s[:i])
				val := ""
				if i+1 < len(s) {
					val = s[i+1:]
				}
				if key == "" {
					return "", "", false
				}
				return key, val, true
			}
		}
	}
	return "", "", false
}

func unquoteKey(s string) string {
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		if u, err := strconv.Unquote(s); err == nil {
			return u
		}
	}
	if len(s) >= 2 && s[0] == '\'' && s[len(s)-1] == '\'' {
		return strings.ReplaceAll(s[1:len(s)-1], "''", "'")
	}
	return s
}

func stripInlineComment(s string) string {
	inSingle := false
	inDouble := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\\' && inDouble && i+1 < len(s) {
			i++
			continue
		}
		if c == '\'' && !inDouble {
			inSingle = !inSingle
			continue
		}
		if c == '"' && !inSingle {
			inDouble = !inDouble
			continue
		}
		if !inSingle && !inDouble && c == '#' && (i == 0 || s[i-1] == ' ' || s[i-1] == '\t') {
			return strings.TrimSpace(s[:i])
		}
	}
	return s
}

func parseInlineValue(s string, lineNum int) (any, error) {
	if len(s) >= 2 && s[0] == '[' && s[len(s)-1] == ']' {
		inner := strings.TrimSpace(s[1 : len(s)-1])
		if inner == "" {
			return []any{}, nil
		}
		parts := splitFlowItems(inner)
		out := make([]any, 0, len(parts))
		for _, p := range parts {
			v, err := parseInlineValue(strings.TrimSpace(p), lineNum)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		return out, nil
	}
	if len(s) >= 2 && s[0] == '{' && s[len(s)-1] == '}' {
		inner := strings.TrimSpace(s[1 : len(s)-1])
		m := NewOrderedMap()
		if inner == "" {
			return m, nil
		}
		parts := splitFlowItems(inner)
		for _, p := range parts {
			k, r, ok := splitKeyValue(strings.TrimSpace(p))
			if !ok {
				return nil, fmt.Errorf("line %d: invalid flow mapping entry %q", lineNum, p)
			}
			v, err := parseInlineValue(strings.TrimSpace(r), lineNum)
			if err != nil {
				return nil, err
			}
			m.Set(unquoteKey(k), v)
		}
		return m, nil
	}
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		u, err := strconv.Unquote(s)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid double-quoted string %q: %w", lineNum, s, err)
		}
		return u, nil
	}
	if len(s) >= 2 && s[0] == '\'' && s[len(s)-1] == '\'' {
		return strings.ReplaceAll(s[1:len(s)-1], "''", "'"), nil
	}
	switch s {
	case "true":
		return true, nil
	case "false":
		return false, nil
	case "null", "~":
		return nil, nil
	}
	if n, err := strconv.Atoi(s); err == nil && !strings.HasPrefix(s, "0") || s == "0" {
		if n2, err2 := strconv.Atoi(s); err2 == nil {
			return n2, nil
		}
		_ = n
	}
	return s, nil
}

func splitFlowItems(s string) []string {
	var parts []string
	var cur strings.Builder
	inSingle := false
	inDouble := false
	depth := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\\' && inDouble && i+1 < len(s) {
			cur.WriteByte(c)
			i++
			cur.WriteByte(s[i])
			continue
		}
		if c == '\'' && !inDouble {
			inSingle = !inSingle
		} else if c == '"' && !inSingle {
			inDouble = !inDouble
		} else if !inSingle && !inDouble {
			if c == '[' || c == '{' {
				depth++
			} else if c == ']' || c == '}' {
				depth--
			} else if c == ',' && depth == 0 {
				parts = append(parts, cur.String())
				cur.Reset()
				continue
			}
		}
		cur.WriteByte(c)
	}
	if cur.Len() > 0 {
		parts = append(parts, cur.String())
	}
	return parts
}

// Marshal serializes an OrderedMap into deterministic YAML.
func Marshal(m *OrderedMap) string {
	var b strings.Builder
	marshalMap(&b, m, 0)
	return b.String()
}

func marshalMap(b *strings.Builder, m *OrderedMap, indent int) {
	prefix := strings.Repeat(" ", indent)
	for _, k := range m.Keys {
		v := m.Values[k]
		keyStr := formatKey(k)
		switch tv := v.(type) {
		case *OrderedMap:
			if tv.Len() == 0 {
				fmt.Fprintf(b, "%s%s: {}\n", prefix, keyStr)
			} else {
				fmt.Fprintf(b, "%s%s:\n", prefix, keyStr)
				marshalMap(b, tv, indent+2)
			}
		case map[string]string:
			if len(tv) == 0 {
				fmt.Fprintf(b, "%s%s: {}\n", prefix, keyStr)
			} else {
				fmt.Fprintf(b, "%s%s:\n", prefix, keyStr)
				keys := make([]string, 0, len(tv))
				for sk := range tv {
					keys = append(keys, sk)
				}
				sort.Strings(keys)
				for _, sk := range keys {
					fmt.Fprintf(b, "%s  %s: %s\n", prefix, formatKey(sk), formatScalar(tv[sk], true))
				}
			}
		case []string:
			if len(tv) == 0 {
				fmt.Fprintf(b, "%s%s: []\n", prefix, keyStr)
			} else {
				fmt.Fprintf(b, "%s%s:\n", prefix, keyStr)
				for _, item := range tv {
					fmt.Fprintf(b, "%s  - %s\n", prefix, formatScalar(item, false))
				}
			}
		case []any:
			if len(tv) == 0 {
				fmt.Fprintf(b, "%s%s: []\n", prefix, keyStr)
			} else {
				fmt.Fprintf(b, "%s%s:\n", prefix, keyStr)
				marshalSeq(b, tv, indent+2)
			}
		default:
			fmt.Fprintf(b, "%s%s: %s\n", prefix, keyStr, formatAnyScalar(v))
		}
	}
}

func marshalSeq(b *strings.Builder, seq []any, indent int) {
	prefix := strings.Repeat(" ", indent)
	for _, item := range seq {
		switch ti := item.(type) {
		case *OrderedMap:
			if ti.Len() == 0 {
				fmt.Fprintf(b, "%s- {}\n", prefix)
				continue
			}
			for i, k := range ti.Keys {
				v := ti.Values[k]
				lead := prefix + "  "
				if i == 0 {
					lead = prefix + "- "
				}
				switch tv := v.(type) {
				case *OrderedMap:
					fmt.Fprintf(b, "%s%s:\n", lead, formatKey(k))
					marshalMap(b, tv, indent+4)
				case []any:
					fmt.Fprintf(b, "%s%s:\n", lead, formatKey(k))
					marshalSeq(b, tv, indent+4)
				case []string:
					fmt.Fprintf(b, "%s%s:\n", lead, formatKey(k))
					for _, s := range tv {
						fmt.Fprintf(b, "%s    - %s\n", prefix, formatScalar(s, false))
					}
				default:
					fmt.Fprintf(b, "%s%s: %s\n", lead, formatKey(k), formatAnyScalar(v))
				}
			}
		default:
			fmt.Fprintf(b, "%s- %s\n", prefix, formatAnyScalar(item))
		}
	}
}

func formatKey(k string) string {
	if k == "" || strings.ContainsAny(k, ": #{}[],&*!|>'\"%@`") {
		return strconv.Quote(k)
	}
	return k
}

func formatAnyScalar(v any) string {
	switch tv := v.(type) {
	case nil:
		return "null"
	case bool:
		return strconv.FormatBool(tv)
	case int:
		return strconv.Itoa(tv)
	case int64:
		return strconv.FormatInt(tv, 10)
	case float64:
		return strconv.FormatFloat(tv, 'f', -1, 64)
	case string:
		return formatScalar(tv, false)
	default:
		return formatScalar(fmt.Sprintf("%v", v), false)
	}
}

func formatScalar(s string, alwaysQuote bool) string {
	if alwaysQuote || needsQuoting(s) {
		return strconv.Quote(s)
	}
	return s
}

func needsQuoting(s string) bool {
	if s == "" {
		return true
	}
	if s == "true" || s == "false" || s == "null" || s == "~" {
		return true
	}
	if _, err := strconv.Atoi(s); err == nil {
		return true
	}
	if strings.HasPrefix(s, " ") || strings.HasSuffix(s, " ") {
		return true
	}
	if strings.ContainsAny(s, "\n\r\t:#{}[]&*!|>'\"%@`") {
		return true
	}
	if strings.HasPrefix(s, "-") || strings.HasPrefix(s, "?") {
		return true
	}
	return false
}
