package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFontBaselineLivesOnCard(t *testing.T) {
	root, tmp := t.TempDir(), t.TempDir()
	if fontBaseline(root, tmp) != "" {
		t.Fatal("no snapshot yet")
	}
	legacy := filepath.Join(tmp, fontBaselineName)
	if e := os.WriteFile(legacy, []byte("old"), 0644); e != nil {
		t.Fatal(e)
	}
	if got := fontBaseline(root, tmp); got != legacy {
		t.Fatalf("legacy /tmp snapshot not found: %q", got)
	}
	if e := saveFontBaseline(root, tmp, []byte("stock")); e != nil {
		t.Fatal(e)
	}
	want := filepath.Join(root, ".toolbox", fontBaselineName)
	if got := fontBaseline(root, tmp); got != want {
		t.Fatalf("snapshot at %q, want %q", got, want)
	}
	if _, e := os.Lstat(legacy); !os.IsNotExist(e) {
		t.Fatal("the /tmp copy should be gone")
	}
	if b, _ := os.ReadFile(want); string(b) != "stock" {
		t.Fatalf("snapshot holds %q", b)
	}
	st, _ := os.Stat(want)
	if e := saveFontBaseline(root, tmp, []byte("stock")); e != nil {
		t.Fatal(e)
	}
	if st2, _ := os.Stat(want); !os.SameFile(st, st2) {
		t.Fatal("an identical snapshot should not be rewritten")
	}
}
