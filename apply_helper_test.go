package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestApplyHelperQ2app(t *testing.T) {
	q := hiddenApplyHelperQ2app
	if !strings.Contains(q, "takeover=1\n") || !strings.Contains(q, "hidden=1\n") || !strings.HasPrefix(q, "name=Apply Toolbox Changes\n") {
		t.Fatal(q)
	}
	if w := sans14.width(applyUnavailableMessage); w > 340 {
		t.Fatalf("home message is %d px, over 340", w)
	}
}

func TestToolboxIsATakeoverApp(t *testing.T) {
	b, e := os.ReadFile("card/q2app")
	if e != nil || !strings.Contains(string(b), "takeover=1\n") || strings.Contains(string(b), "game=") || strings.Contains(string(b), "hidden=") {
		t.Fatalf("%q %v", b, e)
	}
}

func TestRetireApplyHelper(t *testing.T) {
	root, data := t.TempDir(), t.TempDir()
	target := filepath.Join(data, "boot-target")
	if e := retireApplyHelper(root, target); e != nil { t.Fatal("no helper", e) }
	// Boot to names it: kept, hidden.
	if e := os.WriteFile(filepath.Join(root, ".x"), nil, 0600); e != nil { t.Fatal(e) }
	if e := ensureApplyHelperWithCaps(root, nil); e != nil { t.Fatal(e) }
	if e := os.WriteFile(target, []byte("toolbox-apply\n"), 0600); e != nil { t.Fatal(e) }
	if e := retireApplyHelper(root, target); e != nil { t.Fatal(e) }
	if b, _ := os.ReadFile(filepath.Join(root, applyHelperDir, "q2app")); string(b) != hiddenApplyHelperQ2app { t.Fatal("kept helper", string(b)) }
	// Boot to elsewhere: removed.
	if e := os.WriteFile(target, []byte("q2pod"), 0600); e != nil { t.Fatal(e) }
	if e := retireApplyHelper(root, target); e != nil { t.Fatal(e) }
	if _, e := os.Stat(filepath.Join(root, applyHelperDir)); !os.IsNotExist(e) { t.Fatal("helper left", e) }
	// Not Toolbox's: left alone.
	dir := filepath.Join(root, applyHelperDir)
	if e := os.MkdirAll(dir, 0755); e != nil { t.Fatal(e) }
	if e := os.WriteFile(filepath.Join(dir, "q2app"), []byte("name=Other\n"), 0600); e != nil { t.Fatal(e) }
	if retireApplyHelper(root, target) == nil { t.Fatal("removed a foreign folder") }
	if _, e := os.Stat(dir); e != nil { t.Fatal(e) }
}

func TestEnsureApplyHelper(t *testing.T) {
	root := t.TempDir()
	if e := ensureApplyHelperWithCaps(root, nil); e != nil {
		t.Fatal(e)
	}
	dir := filepath.Join(root, ".toolbox-apply")
	launcher := filepath.Join(dir, "q2-toolbox-apply")
	q2app := filepath.Join(dir, "q2app")
	if b, e := os.ReadFile(q2app); e != nil || string(b) != hiddenApplyHelperQ2app {
		t.Fatal(string(b), e)
	}
	st, e := os.Stat(launcher)
	if e != nil || st.Mode().Perm() != 0755 {
		t.Fatal(st, e)
	}
	script, _ := applyHelperScript(root)
	if b, _ := os.ReadFile(launcher); string(b) != script || !strings.Contains(script, "'"+filepath.Join(root, ".toolbox", "q2-toolbox")+"'") {
		t.Fatal(string(b))
	}

	// Already right: nothing is rewritten.
	old := time.Now().Add(-time.Hour)
	for _, p := range []string{launcher, q2app} {
		if e := os.Chtimes(p, old, old); e != nil {
			t.Fatal(e)
		}
	}
	if e := ensureApplyHelperWithCaps(root, nil); e != nil {
		t.Fatal(e)
	}
	for _, p := range []string{launcher, q2app} {
		if st, _ := os.Stat(p); !st.ModTime().Equal(old) {
			t.Fatal("rewrote", p)
		}
	}

	// An older helper (visible, old launcher, not executable) is repaired.
	if e := os.WriteFile(q2app, []byte("name=Apply Toolbox Changes\nrow=library\ntakeover=1\n"), 0644); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(launcher, []byte("#!/bin/sh\nexec /mnt/mmc/.toolbox/q2-toolbox --apply-customizations\n"), 0644); e != nil {
		t.Fatal(e)
	}
	if e := os.Chmod(launcher, 0644); e != nil {
		t.Fatal(e)
	}
	if e := ensureApplyHelperWithCaps(root, nil); e != nil {
		t.Fatal(e)
	}
	if b, _ := os.ReadFile(q2app); string(b) != hiddenApplyHelperQ2app {
		t.Fatal(string(b))
	}
	if st, _ := os.Stat(launcher); st.Mode().Perm() != 0755 {
		t.Fatal(st.Mode())
	}
	if b, _ := os.ReadFile(launcher); string(b) != script {
		t.Fatal(string(b))
	}
}

func TestEnsureApplyHelperRefusesLinks(t *testing.T) {
	root := t.TempDir()
	other := t.TempDir()
	if e := os.Symlink(other, filepath.Join(root, ".toolbox-apply")); e != nil {
		t.Fatal(e)
	}
	if ensureApplyHelperWithCaps(root, nil) == nil {
		t.Fatal("followed a linked folder")
	}
	root = t.TempDir()
	dir := filepath.Join(root, ".toolbox-apply")
	if e := os.Mkdir(dir, 0755); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink(filepath.Join(other, "x"), filepath.Join(dir, "q2app")); e != nil {
		t.Fatal(e)
	}
	if ensureApplyHelperWithCaps(root, nil) == nil {
		t.Fatal("followed a linked q2app")
	}
	if _, e := os.Stat(filepath.Join(other, "x")); !os.IsNotExist(e) {
		t.Fatal("wrote through a link")
	}
}

func TestApplyHelperScriptPath(t *testing.T) {
	for _, bad := range []string{"relative", "/mnt/it's", "/mnt/a\nb"} {
		if _, e := applyHelperScript(bad); e == nil {
			t.Fatal("accepted", bad)
		}
	}
}

func TestApplyHelperLauncher(t *testing.T) {
	if _, e := exec.LookPath("sh"); e != nil {
		t.Skip("no sh")
	}
	root := t.TempDir()
	if e := ensureApplyHelperWithCaps(root, nil); e != nil {
		t.Fatal(e)
	}
	launcher := filepath.Join(root, ".toolbox-apply", "q2-toolbox-apply")

	// With Toolbox installed it runs the binary's apply mode.
	bin := filepath.Join(root, ".toolbox", "q2-toolbox")
	out := filepath.Join(root, "args")
	if e := os.MkdirAll(filepath.Dir(bin), 0755); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(bin, []byte("#!/bin/sh\necho \"$@\" > '"+out+"'\n"), 0755); e != nil {
		t.Fatal(e)
	}
	if b, e := exec.Command("sh", launcher).CombinedOutput(); e != nil {
		t.Fatal(string(b), e)
	}
	if b, _ := os.ReadFile(out); string(b) != "--apply-customizations\n" {
		t.Fatalf("%q", b)
	}

	// With Toolbox removed (the App Store deletes only .toolbox/) it removes itself.
	if e := os.RemoveAll(filepath.Join(root, ".toolbox")); e != nil {
		t.Fatal(e)
	}
	if b, e := exec.Command("sh", launcher).CombinedOutput(); e != nil {
		t.Fatal(string(b), e)
	}
	if _, e := os.Stat(filepath.Join(root, ".toolbox-apply")); !os.IsNotExist(e) {
		t.Fatal("helper left behind", e)
	}
}
