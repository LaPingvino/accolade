// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package tomltext

import (
	"errors"
	"slices"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"
)

// TOML edited as text, so that what a person wrote stays: the comments,
// the order, the keys Accolade does not know. Every change is one
// operation on one path (a key set or taken out, a table taken out, a
// [[block]] moved); the text around it is left as it was. The editing is
// by lines, as people write TOML: a [table] or [[array]] header on a line
// of its own, a key's value starting on its line and going on until its
// brackets and strings close. What calls these reads the result back
// (tomlCheck) before it keeps it.

// Section is a table of the text: its header's path, whether it is
// an [[array]] block, the header's line (-1 for the root, the keys before
// any header), where it starts (with the comments right above its
// header, which go with it) and where it ends (where the next starts).
type Section struct {
	Path               []string
	Array              bool
	Header, Start, End int
}

// body are the lines of the section's keys.
func (s Section) body() (int, int) { return s.Header + 1, s.End }

// SplitKey is a dotted key's parts: a."b.c".d is a, b.c, d.
func SplitKey(s string) []string {
	var parts []string
	var cur strings.Builder
	quote := byte(0)
	quoted := false
	for i := 0; i < len(s); i++ {
		ch := s[i]
		switch {
		case quote != 0:
			if ch == '\\' && quote == '"' && i+1 < len(s) {
				i++
				cur.WriteByte(s[i])
			} else if ch == quote {
				quote = 0
			} else {
				cur.WriteByte(ch)
			}
		case ch == '"' || ch == '\'':
			quote, quoted = ch, true
		case ch == '.':
			parts = append(parts, strings.TrimSpace(cur.String()))
			cur.Reset()
			quoted = false
		case ch == ' ' || ch == '\t':
			if quoted {
				continue
			}
			cur.WriteByte(ch)
		default:
			cur.WriteByte(ch)
		}
	}
	return append(parts, strings.TrimSpace(cur.String()))
}

// tomlBareKey reports whether a key can be written without quotes.
func tomlBareKey(k string) bool {
	if k == "" {
		return false
	}
	for _, r := range k {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-') {
			return false
		}
	}
	return true
}

// KeyText is a key as TOML writes it: bare, else quoted.
func KeyText(k string) string {
	if tomlBareKey(k) {
		return k
	}
	return Value(k)
}

// JoinKey is a path written as a dotted key.
func JoinKey(path []string) string {
	parts := make([]string, len(path))
	for i, p := range path {
		parts[i] = KeyText(p)
	}
	return strings.Join(parts, ".")
}

// tomlHeaderOf reads a header line: its path and whether it is an
// [[array]] block; ok false for another line.
func tomlHeaderOf(line string) (path []string, array, ok bool) {
	t := strings.TrimSpace(line)
	if !strings.HasPrefix(t, "[") {
		return nil, false, false
	}
	array = strings.HasPrefix(t, "[[")
	inner := t[1:]
	if array {
		inner = t[2:]
	}
	end := closingBracket(inner)
	if end < 0 {
		return nil, false, false
	}
	return SplitKey(inner[:end]), array, true
}

// closingBracket is where the header's ] is, outside quotes.
func closingBracket(s string) int {
	quote := byte(0)
	for i := 0; i < len(s); i++ {
		switch ch := s[i]; {
		case quote != 0:
			if ch == quote {
				quote = 0
			}
		case ch == '"' || ch == '\'':
			quote = ch
		case ch == ']':
			return i
		}
	}
	return -1
}

// tomlHeader is the table a header line opens ("Elements.mine" for
// [Elements.mine]), ok false for another line and for an [[array]].
func Header(line string) (string, bool) {
	p, array, ok := tomlHeaderOf(line)
	if !ok || array {
		return "", false
	}
	return strings.Join(p, "."), true
}

// tomlLineKey is the key a line sets (its parts: a.b = 1 is a, b), nil
// for a line that sets none.
func tomlLineKey(line string) []string {
	t := strings.TrimSpace(line)
	if t == "" || strings.HasPrefix(t, "#") || strings.HasPrefix(t, "[") {
		return nil
	}
	quote := byte(0)
	for i := 0; i < len(t); i++ {
		switch ch := t[i]; {
		case quote != 0:
			if ch == '\\' && quote == '"' {
				i++
			} else if ch == quote {
				quote = 0
			}
		case ch == '"' || ch == '\'':
			quote = ch
		case ch == '=':
			return SplitKey(t[:i])
		}
	}
	return nil
}

// tomlKeyOf is the key a line sets ("eo" for eo = [...]), "" for none.
func tomlKeyOf(line string) string {
	if k := tomlLineKey(line); k != nil {
		return strings.Join(k, ".")
	}
	return ""
}

// ValueEnd is the line after the value started on lines[i] ends: its
// brackets closed, its strings (also """ over several lines) ended.
func ValueEnd(lines []string, i int) int {
	depth := 0
	multi := "" // the multi-line string we are in: """ or '''
	started := false
	for j := i; j < len(lines); j++ {
		l := lines[j]
		k := 0
		if j == i { // after the =
			if eq := strings.Index(l, "="); eq >= 0 && tomlLineKey(l) != nil {
				k = eq + 1
			}
		}
		for ; k < len(l); k++ {
			ch := l[k]
			if multi != "" {
				if ch == '\\' && multi == `"""` {
					k++
					continue
				}
				if strings.HasPrefix(l[k:], multi) {
					k += 2
					multi = ""
				}
				continue
			}
			switch {
			case strings.HasPrefix(l[k:], `"""`) || strings.HasPrefix(l[k:], `'''`):
				multi = l[k : k+3]
				k += 2
				started = true
			case ch == '"' || ch == '\'':
				quote := ch
				for k++; k < len(l) && l[k] != quote; k++ {
					if l[k] == '\\' && quote == '"' {
						k++
					}
				}
				started = true
			case ch == '#':
				k = len(l)
			case ch == '[' || ch == '{':
				depth++
				started = true
			case ch == ']' || ch == '}':
				depth--
			case ch != ' ' && ch != '\t':
				started = true
			}
		}
		if multi == "" && depth <= 0 && (started || j > i) {
			return j + 1
		}
	}
	return len(lines)
}

// Sections are the text's tables, the root first.
func Sections(lines []string) []Section {
	root := Section{Header: -1, Start: 0, End: len(lines)}
	out := []Section{root}
	for i := 0; i < len(lines); i++ {
		if p, array, ok := tomlHeaderOf(lines[i]); ok {
			start := i
			for start > out[len(out)-1].Header+1 && strings.HasPrefix(strings.TrimSpace(lines[start-1]), "#") {
				start--
			}
			out[len(out)-1].End = start
			out = append(out, Section{Path: p, Array: array, Header: i, Start: start, End: len(lines)})
			continue
		}
		if tomlLineKey(lines[i]) != nil {
			i = ValueEnd(lines, i) - 1
		}
	}
	return out
}

// Table is the section that is the [table] with path (the root for
// none), ok false if the text has no header for it.
func Table(secs []Section, path []string) (Section, bool) {
	for _, s := range secs {
		if !s.Array && slices.Equal(s.Path, path) {
			return s, true
		}
	}
	return Section{}, false
}

// KeyLine is the line in s that sets key (one part), -1 for none.
func KeyLine(lines []string, s Section, key string) int {
	from, to := s.body()
	for i := from; i < to; i++ {
		k := tomlLineKey(lines[i])
		if k == nil {
			continue
		}
		if len(k) == 1 && k[0] == key {
			return i
		}
		i = ValueEnd(lines, i) - 1
	}
	return -1
}

// dottedIn reports whether s sets keys under key with dotted keys
// (key.sub = 1), which these edits leave alone.
func dottedIn(lines []string, s Section, key string) bool {
	from, to := s.body()
	for i := from; i < to; i++ {
		if k := tomlLineKey(lines[i]); len(k) > 1 && k[0] == key {
			return true
		}
	}
	return false
}

// lastFilled is where a line goes at the end of a table ending before
// line End: after its last line that is not blank.
func lastFilled(lines []string, end int) int {
	for end > 0 && strings.TrimSpace(lines[end-1]) == "" {
		end--
	}
	return end
}

// indentOf is the white space a section's keys start with.
func indentOf(lines []string, s Section) string {
	from, to := s.body()
	for i := from; i < to; i++ {
		if tomlLineKey(lines[i]) != nil {
			return lines[i][:len(lines[i])-len(strings.TrimLeft(lines[i], " \t"))]
		}
	}
	if s.Header >= 0 {
		h := lines[s.Header]
		return h[:len(h)-len(strings.TrimLeft(h, " \t"))]
	}
	return ""
}

// replaceValue puts line (key = value) in the place of the key's line(s)
// at i, with their indent, and the comment at the end of a value on one
// line (Base = "bd" # Lexington's).
func replaceValue(lines []string, i int, line string) []string {
	indent := lines[i][:len(lines[i])-len(strings.TrimLeft(lines[i], " \t"))]
	end := ValueEnd(lines, i)
	if end == i+1 {
		line += trailingComment(lines[i])
	}
	return slices.Replace(lines, i, end, indent+line)
}

// trailingComment is the comment ending a key's line, with the space
// before it ("" for none).
func trailingComment(l string) string {
	eq := strings.Index(l, "=")
	if eq < 0 {
		return ""
	}
	for k := eq + 1; k < len(l); k++ {
		switch ch := l[k]; ch {
		case '"', '\'':
			if strings.HasPrefix(l[k:], `"""`) || strings.HasPrefix(l[k:], "'''") {
				return "" // a string over lines: not here
			}
			for k++; k < len(l) && l[k] != ch; k++ {
				if l[k] == '\\' && ch == '"' {
					k++
				}
			}
		case '#':
			j := k
			for j > eq+1 && (l[j-1] == ' ' || l[j-1] == '\t') {
				j--
			}
			return l[j:]
		}
	}
	return ""
}

// errInline: the path goes through a value written inline (a = {…}),
// which is set as a whole (SetPath does).
// ErrInline means the path goes through a value written inline.
type ErrInline struct{ At int }

func (e ErrInline) Error() string { return "written inline" }

// ErrNoSuchBlock is returned when an [[array]] block index is out of range.
var ErrNoSuchBlock = errors.New("no such block")

// ErrDottedKeys is returned when a key is written with dotted syntax.
type ErrDottedKeys struct{ Key string }

func (e ErrDottedKeys) Error() string { return e.Key + " is written with dotted keys" }

// ErrNotTable is returned when an intermediate path is not a table.
type ErrNotTable struct{ Key string }

func (e ErrNotTable) Error() string { return e.Key + " is not a table" }

// inlineAt is how much of path is the table or key that holds the rest
// inline: a key path[n-1] set in table path[:n-1] whose value is
// path[n:] (n > 0), or 0 if none.
func inlineAt(lines []string, secs []Section, path []string) int {
	for n := len(path) - 1; n >= 1; n-- {
		s, ok := Table(secs, path[:n-1])
		if !ok && n-1 > 0 {
			continue
		}
		if KeyLine(lines, s, path[n-1]) >= 0 {
			return n
		}
	}
	return 0
}

// SetKey sets path's key to value (written TOML): its line(s) replaced,
// else added at the end of its table (the root: at the top), else the
// table added at the end of the text. A path through a value written
// inline is errInline; one set with dotted keys an error.
func SetKey(text string, path []string, value string) (string, error) {
	lines := strings.Split(text, "\n")
	secs := Sections(lines)
	table, key := path[:len(path)-1], path[len(path)-1]
	line := KeyText(key) + " = " + value
	if s, ok := Table(secs, table); ok || len(table) == 0 {
		if dottedIn(lines, s, key) {
			return "", ErrDottedKeys{Key: JoinKey(path)}
		}
		if i := KeyLine(lines, s, key); i >= 0 {
			return strings.Join(replaceValue(lines, i, line), "\n"), nil
		}
		if len(table) == 0 {
			from, to := s.body()
			// after the root's last key, else at the very top
			at := 0
			for i := from; i < to; i++ {
				if tomlLineKey(lines[i]) != nil {
					i = ValueEnd(lines, i) - 1
					at = i + 1
				}
			}
			return strings.Join(slices.Insert(lines, at, line), "\n"), nil
		}
		at := lastFilled(lines, s.End)
		if at <= s.Header {
			at = s.Header + 1
		}
		return strings.Join(slices.Insert(lines, at, indentOf(lines, s)+line), "\n"), nil
	}
	if n := inlineAt(lines, secs, path); n > 0 {
		return "", ErrInline{At: n}
	}
	return AppendTables(text, "["+JoinKey(table)+"]\n"+line+"\n"), nil
}

// DropKey takes path's key (its line(s)) out of its table, or the
// tables at path if it names tables; nothing if the text has neither.
func DropKey(text string, path []string) (string, error) {
	lines := strings.Split(text, "\n")
	secs := Sections(lines)
	table, key := path[:len(path)-1], path[len(path)-1]
	if s, ok := Table(secs, table); ok || len(table) == 0 {
		if i := KeyLine(lines, s, key); i >= 0 {
			return strings.Join(slices.Delete(lines, i, ValueEnd(lines, i)), "\n"), nil
		}
		if dottedIn(lines, s, key) {
			return "", ErrDottedKeys{Key: JoinKey(path)}
		}
	}
	if n := inlineAt(lines, secs, path); n > 0 {
		return "", ErrInline{At: n}
	}
	return DropTablesAt(text, path), nil
}

// DropTablesAt takes out the table at path and every one under it
// ([path.…] and [[path.…]]), with the comments right above them.
func DropTablesAt(text string, path []string) string {
	lines := strings.Split(text, "\n")
	var out []string
	last := 0
	for _, s := range Sections(lines)[1:] {
		if len(s.Path) >= len(path) && slices.Equal(s.Path[:len(path)], path) {
			out = append(out, lines[last:s.Start]...)
			last = s.End
		}
	}
	out = append(out, lines[last:]...)
	return strings.Join(out, "\n")
}

// arrayBlocks are the [[path]] blocks, in order.
func arrayBlocks(lines []string, path []string) []Section {
	var out []Section
	secs := Sections(lines)
	for i, s := range secs {
		if s.Array && slices.Equal(s.Path, path) {
			// a block goes on over the tables under it ([path.sub])
			for j := i + 1; j < len(secs) && len(secs[j].Path) > len(path) && slices.Equal(secs[j].Path[:len(path)], path); j++ {
				s.End = secs[j].End
			}
			out = append(out, s)
		}
	}
	return out
}

// MoveBlock moves the i-th [[path]] block to be the j-th, its comments
// with it.
func MoveBlock(text string, path []string, i, j int) (string, error) {
	lines := strings.Split(text, "\n")
	blocks := arrayBlocks(lines, path)
	if i < 0 || j < 0 || i >= len(blocks) || j >= len(blocks) {
		return "", ErrNoSuchBlock
	}
	if i == j {
		return text, nil
	}
	chunk := func(b Section) []string {
		c := slices.Clone(lines[b.Start:lastFilled(lines, b.End)])
		return append(c, "")
	}
	order := make([]int, len(blocks))
	for k := range order {
		order[k] = k
	}
	moved := order[i]
	order = slices.Delete(order, i, i+1)
	order = slices.Insert(order, j, moved)
	var out []string
	last := 0
	for k, b := range blocks {
		out = append(out, lines[last:b.Start]...)
		out = append(out, chunk(blocks[order[k]])...)
		last = b.End
		if k == len(blocks)-1 && b.End == len(lines) {
			out = out[:lastFilled(out, len(out))]
			out = append(out, "")
		}
	}
	out = append(out, lines[last:]...)
	return strings.Join(out, "\n"), nil
}

// DropBlock takes the i-th [[path]] block out.
func DropBlock(text string, path []string, i int) (string, error) {
	lines := strings.Split(text, "\n")
	blocks := arrayBlocks(lines, path)
	if i < 0 || i >= len(blocks) {
		return "", ErrNoSuchBlock
	}
	return strings.Join(slices.Delete(lines, blocks[i].Start, blocks[i].End), "\n"), nil
}

// AddBlock adds a [[path]] block with the keys of m after the last one
// (at the end if none).
func AddBlock(text string, path []string, m map[string]any, order []string) string {
	lines := strings.Split(text, "\n")
	blocks := arrayBlocks(lines, path)
	indent := ""
	var b []string
	if len(blocks) > 0 {
		last := blocks[len(blocks)-1]
		indent = indentOf(lines, last)
		h := lines[last.Header]
		b = append(b, h[:len(h)-len(strings.TrimLeft(h, " \t"))]+"[["+JoinKey(path)+"]]")
	} else {
		b = append(b, "[["+JoinKey(path)+"]]")
	}
	for _, k := range KeysInOrder(m, order) {
		b = append(b, indent+KeyText(k)+" = "+Inline(m[k]))
	}
	if len(blocks) == 0 {
		return AppendTables(text, strings.Join(b, "\n")+"\n")
	}
	at := lastFilled(lines, blocks[len(blocks)-1].End)
	ins := append([]string{""}, b...)
	return strings.Join(slices.Insert(lines, at, ins...), "\n")
}

// AppendTables joins a TOML block onto text with a blank line between them.
func AppendTables(text, block string) string {
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	if text != "" {
		text += "\n"
	}
	return text + block
}

// SetInBlock sets key in the i-th [[path]] block ("" value: takes it out).
func SetInBlock(text string, path []string, i int, key, value string) (string, error) {
	lines := strings.Split(text, "\n")
	blocks := arrayBlocks(lines, path)
	if i < 0 || i >= len(blocks) {
		return "", ErrNoSuchBlock
	}
	s := blocks[i]
	s.End = tableEnd(lines, s)
	if at := KeyLine(lines, s, key); at >= 0 {
		if value == "" {
			return strings.Join(slices.Delete(lines, at, ValueEnd(lines, at)), "\n"), nil
		}
		return strings.Join(replaceValue(lines, at, KeyText(key)+" = "+value), "\n"), nil
	}
	if value == "" {
		return text, nil
	}
	at := lastFilled(lines, s.End)
	return strings.Join(slices.Insert(lines, at, indentOf(lines, s)+KeyText(key)+" = "+value), "\n"), nil
}

// tableEnd is where a block's own keys end (before a table under it).
func tableEnd(lines []string, s Section) int {
	for i := s.Header + 1; i < s.End; i++ {
		if _, _, ok := tomlHeaderOf(lines[i]); ok {
			return i
		}
		if tomlLineKey(lines[i]) != nil {
			i = ValueEnd(lines, i) - 1
		}
	}
	return s.End
}

// KeysInOrder are m's keys: those of order first, in that order, then
// the rest sorted.
func KeysInOrder(m map[string]any, order []string) []string {
	var out []string
	for _, k := range order {
		if _, ok := m[k]; ok {
			out = append(out, k)
		}
	}
	var rest []string
	for k := range m {
		if !slices.Contains(order, k) {
			rest = append(rest, k)
		}
	}
	sort.Strings(rest)
	return append(out, rest...)
}

// Value is v written as a TOML value.
func Value(v any) string {
	var b strings.Builder
	_ = toml.NewEncoder(&b).Encode(struct{ V any }{v})
	return strings.TrimSpace(strings.TrimPrefix(b.String(), "V = "))
}

// Inline is v written as a TOML value on one line, a table as an
// inline table.
func Inline(v any) string {
	switch x := v.(type) {
	case map[string]any:
		var parts []string
		for _, k := range KeysInOrder(x, nil) {
			parts = append(parts, KeyText(k)+" = "+Inline(x[k]))
		}
		return "{" + strings.Join(parts, ", ") + "}"
	case map[string]string:
		m := map[string]any{}
		for k, s := range x {
			m[k] = s
		}
		return Inline(m)
	case []any:
		parts := make([]string, len(x))
		for i, e := range x {
			parts[i] = Inline(e)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case []string:
		parts := make([]string, len(x))
		for i, e := range x {
			parts[i] = Value(e)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	}
	return Value(v)
}

// Map is the text read as TOML.
func Map(text string) (map[string]any, error) {
	m := map[string]any{}
	_, err := toml.Decode(text, &m)
	return m, err
}

// MapAt is the value at path in m, and whether there is one.
func MapAt(m map[string]any, path []string) (any, bool) {
	var cur any = m
	for _, p := range path {
		t, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		if cur, ok = t[p]; !ok {
			return nil, false
		}
	}
	return cur, true
}

// WithAt is a copy of m with path set to v (deleted for nil), the tables
// on the way made.
func WithAt(m map[string]any, path []string, v any) map[string]any {
	out := make(map[string]any, len(m))
	for k, x := range m {
		out[k] = x
	}
	if len(path) == 1 {
		if v == nil {
			delete(out, path[0])
		} else {
			out[path[0]] = v
		}
		return out
	}
	sub, _ := out[path[0]].(map[string]any)
	if sub == nil {
		if v == nil {
			return out
		}
		sub = map[string]any{}
	}
	out[path[0]] = WithAt(sub, path[1:], v)
	return out
}

// SetPath sets path to v (a Go value) in the text: as a key of its
// table, or the inline value holding it rewritten whole.
func SetPath(text string, path []string, v any) (string, error) {
	out, err := SetKey(text, path, Inline(v))
	var in ErrInline
	if errors.As(err, &in) {
		return rewriteInline(text, path, in.At, v)
	}
	return out, err
}

// DropPath takes path out of the text (nothing if it is not there).
func DropPath(text string, path []string) (string, error) {
	out, err := DropKey(text, path)
	var in ErrInline
	if errors.As(err, &in) {
		return rewriteInline(text, path, in.At, nil)
	}
	return out, err
}

// rewriteInline sets path to v (nil: takes it out) inside the value of
// path[:at], written inline, which is written again whole.
func rewriteInline(text string, path []string, at int, v any) (string, error) {
	m, err := Map(text)
	if err != nil {
		return "", err
	}
	holder, _ := MapAt(m, path[:at])
	t, ok := holder.(map[string]any)
	if !ok {
		return "", ErrNotTable{Key: JoinKey(path[:at])}
	}
	t = WithAt(t, path[at:], v)
	return SetKey(text, path[:at], Inline(t))
}
