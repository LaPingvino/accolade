// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package main

import (
	"errors"
	"fmt"

	"github.com/LaPingvino/accolade/internal/tomltext"
)

// Thin wrappers over internal/tomltext, translating its structured
// errors into the interface's language.

type tomlSection = tomltext.Section

func tomlErr(err error) error {
	if err == nil {
		return nil
	}
	var in tomltext.ErrInline
	if errors.As(err, &in) {
		return errors.New(T("written inline"))
	}
	if errors.Is(err, tomltext.ErrNoSuchBlock) {
		return errors.New(T("no such block"))
	}
	var dk tomltext.ErrDottedKeys
	if errors.As(err, &dk) {
		return fmt.Errorf(T("%s is written with dotted keys"), dk.Key)
	}
	var nt tomltext.ErrNotTable
	if errors.As(err, &nt) {
		return fmt.Errorf(T("%s is not a table"), nt.Key)
	}
	return err
}

func splitTOMLKey(s string) []string                    { return tomltext.SplitKey(s) }
func tomlKeyText(k string) string                       { return tomltext.KeyText(k) }
func joinTOMLKey(path []string) string                  { return tomltext.JoinKey(path) }
func tomlHeader(line string) (string, bool)             { return tomltext.Header(line) }
func tomlSections(lines []string) []tomlSection         { return tomltext.Sections(lines) }
func tomlTable(secs []tomlSection, path []string) (tomlSection, bool) {
	return tomltext.Table(secs, path)
}
func keyLine(lines []string, s tomlSection, key string) int { return tomltext.KeyLine(lines, s, key) }
func valueEnd(lines []string, i int) int                    { return tomltext.ValueEnd(lines, i) }
func dropTablesAt(text string, path []string) string        { return tomltext.DropTablesAt(text, path) }
func keysInOrder(m map[string]any, order []string) []string { return tomltext.KeysInOrder(m, order) }
func tomlValue(v any) string                                { return tomltext.Value(v) }
func tomlInline(v any) string                               { return tomltext.Inline(v) }
func tomlMap(text string) (map[string]any, error)           { return tomltext.Map(text) }
func mapAt(m map[string]any, path []string) (any, bool)     { return tomltext.MapAt(m, path) }
func withAt(m map[string]any, path []string, v any) map[string]any {
	return tomltext.WithAt(m, path, v)
}
func addBlock(text string, path []string, m map[string]any, order []string) string {
	return tomltext.AddBlock(text, path, m, order)
}
func appendTables(text, block string) string { return tomltext.AppendTables(text, block) }

func setKey(text string, path []string, value string) (string, error) {
	s, err := tomltext.SetKey(text, path, value)
	return s, tomlErr(err)
}
func moveBlock(text string, path []string, i, j int) (string, error) {
	s, err := tomltext.MoveBlock(text, path, i, j)
	return s, tomlErr(err)
}
func dropBlock(text string, path []string, i int) (string, error) {
	s, err := tomltext.DropBlock(text, path, i)
	return s, tomlErr(err)
}
func setInBlock(text string, path []string, i int, key, value string) (string, error) {
	s, err := tomltext.SetInBlock(text, path, i, key, value)
	return s, tomlErr(err)
}
func setPath(text string, path []string, v any) (string, error) {
	s, err := tomltext.SetPath(text, path, v)
	return s, tomlErr(err)
}
func dropPath(text string, path []string) (string, error) {
	s, err := tomltext.DropPath(text, path)
	return s, tomlErr(err)
}
