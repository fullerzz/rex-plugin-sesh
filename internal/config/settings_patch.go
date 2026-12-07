package config

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"

	"github.com/pelletier/go-toml/v2/unstable"
)

func nodeKeys(node *unstable.Node) []string {
	var keys []string
	it := node.Key()
	for it.Next() {
		keys = append(keys, string(it.Node().Data))
	}
	return keys
}

func valueStart(data []byte, node *unstable.Node) int {
	it := node.Key()
	end := 0
	for it.Next() {
		r := it.Node().Raw
		end = int(r.Offset + r.Length)
	}
	for end < len(data) && (data[end] == ' ' || data[end] == '\t' || data[end] == '=') {
		end++
	}
	return end
}

// Scalar ranges include TOML quoting. Container ranges only contain their
// opener (or are empty), so find their end after the AST's last child.
func valueEnd(data []byte, node *unstable.Node, start int) (int, []string) {
	if node.Kind != unstable.Array && node.Kind != unstable.InlineTable {
		return int(node.Raw.Offset + node.Raw.Length), nil
	}
	end := start + 1
	var comments []string
	for child := node.Child(); child != nil; child = child.Next() {
		if child.Kind == unstable.Comment {
			comments = append(comments, strings.TrimSuffix(string(child.Data), "\r"))
			end = max(end, int(child.Raw.Offset+child.Raw.Length))
			continue
		}
		value := child
		childStart := int(child.Raw.Offset)
		if child.Kind == unstable.KeyValue {
			value = child.Value()
			childStart = valueStart(data, child)
		}
		childEnd, nested := valueEnd(data, value, childStart)
		end = max(end, childEnd)
		comments = append(comments, nested...)
	}
	close := byte(']')
	if node.Kind == unstable.InlineTable {
		close = '}'
	}
	for end < len(data) && data[end] != close {
		end++
	}
	return min(end+1, len(data)), comments
}

func patchValue(data []byte, node *unstable.Node, value string) []byte {
	start := valueStart(data, node)
	raw := node.Value().Raw
	end := int(raw.Offset + raw.Length)
	if node.Value().Kind == unstable.Array || node.Value().Kind == unstable.InlineTable {
		var comments []string
		end, comments = valueEnd(data, node.Value(), start)
		if node.Value().Kind == unstable.Array && len(comments) > 0 {
			// Preserve array comments as standalone comments inside the edited array.
			// Review explicitly discloses that element formatting/attachment may change.
			value = "[\n" + strings.Join(comments, "\n") + "\n" + strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(value, "["), "]")) + "\n]"
		}
	}
	return spliceSetting(data, start, end, settingNewlines(value, data))
}

func settingNewlines(s string, data []byte) string {
	if bytes.Contains(data, []byte("\r\n")) {
		return strings.ReplaceAll(s, "\n", "\r\n")
	}
	return s
}

// settingSpellings counts the spellings of section and the assignments of
// section.key in data, matching names in any case as the decoder does, and
// gives the section's name in a dotted key, or section when none has it.
func settingSpellings(data []byte, section, key string) (sections, keys int, dotted string, err error) {
	var p unstable.Parser
	p.Reset(data)
	table := ""
	dotted = section
	spellings := map[string]bool{}
	for p.NextExpression() {
		n := p.Expression()
		names := nodeKeys(n)
		switch n.Kind {
		case unstable.Table, unstable.ArrayTable:
			table = strings.Join(names, ".")
			if n.Kind == unstable.Table && len(names) == 1 && strings.EqualFold(table, section) {
				spellings[table] = true
			}
			if n.Kind == unstable.ArrayTable {
				table = "[]" + table
			}
		case unstable.KeyValue:
			switch {
			case strings.EqualFold(table, section) && len(names) == 1 && strings.EqualFold(names[0], key):
				keys++
			case table == "" && len(names) == 2 && strings.EqualFold(names[0], section):
				dotted = names[0]
				spellings[names[0]] = true
				if strings.EqualFold(names[1], key) {
					keys++
				}
			case table == "" && len(names) == 1 && strings.EqualFold(names[0], section) && n.Value().Kind == unstable.InlineTable:
				spellings[names[0]] = true
				for child := n.Value().Child(); child != nil; child = child.Next() {
					if childKeys := nodeKeys(child); child.Kind == unstable.KeyValue && len(childKeys) == 1 && strings.EqualFold(childKeys[0], key) {
						keys++
					}
				}
			}
		}
	}
	return len(spellings), keys, dotted, p.Error()
}

// tomlKey writes name as a TOML key, quoted unless it is a bare key.
func tomlKey(name string) string {
	bare := func(r rune) bool {
		return r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '_' || r == '-'
	}
	for _, r := range name {
		if !bare(r) {
			return strconv.Quote(name)
		}
	}
	return name
}

func patchSetting(data []byte, section, key, value string) ([]byte, error) {
	sections, assignments, dottedSection, err := settingSpellings(data, section, key)
	if err != nil {
		return nil, err
	}
	// The decoder reads one of several spellings, so editing another could
	// save a value that never loads.
	if sections > 1 {
		return nil, fmt.Errorf("%s appears more than once with different capitalization; keep one", section)
	}
	if assignments > 1 {
		return nil, fmt.Errorf("%s.%s appears more than once with different capitalization; keep one", section, key)
	}
	var p unstable.Parser
	p.KeepComments = true
	p.Reset(data)
	table := ""
	insert := -1
	rootEnd := len(data)
	dotted := false
	for p.NextExpression() {
		n := p.Expression()
		if n.Kind == unstable.Comment {
			continue
		}
		keys := nodeKeys(n)
		switch n.Kind {
		case unstable.Table, unstable.ArrayTable:
			first := n.Child().Raw.Offset
			// Find the beginning of this table's line, not its quoted key.
			line := bytes.LastIndexByte(data[:first], '\n') + 1
			rootEnd = min(rootEnd, line)
			table = strings.Join(keys, ".")
			if n.Kind == unstable.ArrayTable {
				table = "[]" + table
			}
			if len(keys) == 1 && strings.EqualFold(table, section) {
				end := bytes.IndexByte(data[first:], '\n')
				insert = len(data)
				if end >= 0 {
					insert = int(first) + end + 1
				}
			}
		case unstable.KeyValue:
			// The decoder matches names in any case, so edit the line it reads.
			if strings.EqualFold(table, section) && len(keys) == 1 && strings.EqualFold(keys[0], key) {
				return patchValue(data, n, value), nil
			}
			if table != "" {
				continue
			}
			if len(keys) == 2 && strings.EqualFold(keys[0], section) {
				dotted = true
				if strings.EqualFold(keys[1], key) {
					return patchValue(data, n, value), nil
				}
			}
			if len(keys) != 1 || !strings.EqualFold(keys[0], section) || n.Value().Kind != unstable.InlineTable {
				continue
			}
			return patchInlineSetting(data, n, key, value), nil
		}
	}
	if err := p.Error(); err != nil {
		return nil, err
	}
	line := key + " = " + value + "\n"
	if insert >= 0 {
		if insert > 0 && data[insert-1] != '\n' {
			line = "\n" + line
		}
		return spliceSetting(data, insert, insert, settingNewlines(line, data)), nil
	}
	if dotted {
		line = tomlKey(dottedSection) + "." + line
		if rootEnd > 0 && data[rootEnd-1] != '\n' {
			line = "\n" + line
		}
		return spliceSetting(data, rootEnd, rootEnd, settingNewlines(line, data)), nil
	}
	return append(data, []byte(settingNewlines(fmt.Sprintf("\n[%s]\n%s", section, line), data))...), nil
}

func spliceSetting(data []byte, start, end int, value string) []byte {
	out := make([]byte, 0, len(data)+len(value))
	out = append(out, data[:start]...)
	out = append(out, value...)
	return append(out, data[end:]...)
}

func patchInlineSetting(data []byte, n *unstable.Node, key, value string) []byte {
	var last *unstable.Node
	for child := n.Value().Child(); child != nil; child = child.Next() {
		if child.Kind != unstable.KeyValue {
			continue
		}
		childKeys := nodeKeys(child)
		if len(childKeys) == 1 && strings.EqualFold(childKeys[0], key) {
			return patchValue(data, child, value)
		}
		last = child
	}
	insert := valueStart(data, n) + 1
	prefix := ""
	if last != nil {
		insert, _ = valueEnd(data, last.Value(), valueStart(data, last))
		prefix = ","
	}
	// Insert before any existing trailing comma or comment, using the AST's
	// last value boundary rather than guessing from the table's raw suffix.
	return spliceSetting(data, insert, insert, settingNewlines(prefix+" "+key+" = "+value+" ", data))
}
