package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Tests never touch the real Boot to; the ones about it opt in.
func init() { canApplyAtBoot = func() bool { return false } }

func TestApplyAtBootSetsBootTo(t *testing.T) {
	root, data := t.TempDir(), t.TempDir()
	bootTargetPath = filepath.Join(data, "boot-target")
	defer func() { bootTargetPath = "/mnt/data/boot-target" }()
	for _, before := range []string{"", "q2pod\n", "toolbox-apply"} {
		if before != "" {
			os.WriteFile(bootTargetPath, []byte(before), 0644)
		} else {
			os.Remove(bootTargetPath)
		}
		if e := applyAtBoot(root); e != nil {
			t.Fatal(before, e)
		}
		if b, _ := os.ReadFile(bootTargetPath); string(b) != "toolbox-apply" && string(b) != "toolbox-apply\n" {
			t.Fatalf("%q -> %q", before, b)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(root, applyHelperDir, "q2app")); string(b) != hiddenApplyHelperQ2app {
		t.Fatal("helper", string(b))
	}
	os.WriteFile(bootTargetPath, []byte("rockbox\n"), 0644)
	if applyAtBoot(root) == nil {
		t.Fatal("changed Rockbox's Boot to")
	}
	if b, _ := os.ReadFile(bootTargetPath); string(b) != "rockbox\n" {
		t.Fatal("Rockbox's choice", string(b))
	}
}

func TestApplyAtNextStartFromReview(t *testing.T) {
	s, _, _ := flow(t)
	s.root = t.TempDir()
	s.home, s.customDirty = true, true
	bootTargetPath = filepath.Join(t.TempDir(), "boot-target")
	canApplyAtBoot = func() bool { return true }
	defer func() { bootTargetPath = "/mnt/data/boot-target"; canApplyAtBoot = func() bool { return false } }()
	s.press(keyReturn)
	if s.handle(event{kind: 'k', act: 'u', code: keyCentre}, &wheelMotion{units: 1}) || s.applyRequested || s.homeMessage != restartToApplyMessage {
		t.Fatal("apply at next start", s.homeMessage)
	}
	if b, _ := os.ReadFile(bootTargetPath); string(b) != "toolbox-apply" {
		t.Fatalf("boot target %q", b)
	}
	// Back now leaves without asking again.
	if !s.handle(event{kind: 'k', act: 'u', code: keyReturn}, &wheelMotion{units: 1}) {
		t.Fatal("Back should leave")
	}
	if w := sans14.width(restartToApplyMessage); w > viewW-36-15-12 {
		t.Fatal("message too wide", w)
	}
}

func TestToolboxRunsAsRoot(t *testing.T) {
	b, _ := os.ReadFile("card/q2app")
	if q := string(b); !strings.Contains(q, "root=1\n") || !strings.Contains(q, "wifi=1\n") || !strings.Contains(q, "removes=toolbox-apply\n") {
		t.Fatal(q)
	}
}

