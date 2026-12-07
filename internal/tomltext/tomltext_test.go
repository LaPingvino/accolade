// SPDX-License-Identifier: MIT OR GPL-3.0-or-later

package tomltext

import (
	"errors"
	"strings"
	"testing"
)

func TestSplitAndJoinKey(t *testing.T) {
	t.Parallel()
	got := SplitKey(`a."b.c".d`)
	if len(got) != 3 || got[0] != "a" || got[1] != "b.c" || got[2] != "d" {
		t.Fatalf("SplitKey = %#v", got)
	}
	if j := JoinKey(got); j != `a."b.c".d` {
		t.Fatalf("JoinKey = %q", j)
	}
}

func TestSetAndDropPathPreservesComments(t *testing.T) {
	t.Parallel()
	in := "# keep me\n[paper]\nsize = \"letter\" # US default\n"
	out, err := SetPath(in, []string{"paper", "size"}, "a4")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "# keep me") || !strings.Contains(out, `size = "a4" # US default`) {
		t.Fatalf("unexpected output:\n%s", out)
	}
	out, err = DropPath(out, []string{"paper", "size"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "size") || !strings.Contains(out, "# keep me") {
		t.Fatalf("after DropPath:\n%s", out)
	}
}

func TestInlineRewriteAndBlocks(t *testing.T) {
	t.Parallel()
	in := "[fmt]\npadding = { top = 1, bottom = 2 }\n"
	out, err := SetPath(in, []string{"fmt", "padding", "top"}, 4)
	if err != nil {
		t.Fatal(err)
	}
	m, err := Map(out)
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := MapAt(m, []string{"fmt", "padding", "top"}); !ok || v != int64(4) {
		t.Fatalf("MapAt = %v, %v", v, ok)
	}
	b := AddBlock("", []string{"items"}, map[string]any{"name": "one"}, []string{"name"})
	b = AddBlock(b, []string{"items"}, map[string]any{"name": "two"}, []string{"name"})
	b, err = MoveBlock(b, []string{"items"}, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Index(b, `"two"`) > strings.Index(b, `"one"`) {
		t.Fatalf("MoveBlock did not reorder:\n%s", b)
	}
	if _, err := DropBlock(b, []string{"items"}, 9); !errors.Is(err, ErrNoSuchBlock) {
		t.Fatalf("expected ErrNoSuchBlock, got %v", err)
	}
}
