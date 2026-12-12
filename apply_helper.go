package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// Toolbox is a takeover app (card/q2app): opening it stops Q2 Pod, it runs as
// root, and Apply works in place before Q2 Pod starts again. Up to v0.8.0-beta.1
// it was a game, with a separate takeover helper, .toolbox-apply/, to apply.
// That helper is retired at start, unless Power > Boot to still names it: then
// it is kept, hidden, so power-on reapplying goes on as the user set it.
const applyHelperDir = ".toolbox-apply"
const applyHelperID = "toolbox-apply"
const hiddenApplyHelperQ2app = "name=Apply Toolbox Changes\nrow=library\ntakeover=1\nhidden=1\n"

// inTakeover: running on a Q2 as its takeover, root with Q2 Pod stopped.
var inTakeover bool

func applyHelperManifest(caps []byte) string { return hiddenApplyHelperQ2app }

// retireApplyHelper removes the old helper, or keeps it hidden while Boot to names it.
func retireApplyHelper(root, bootTarget string) error {
	dir := filepath.Join(root, applyHelperDir)
	st, e := os.Lstat(dir)
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil || !st.IsDir() {
		return errors.New("unsafe helper folder")
	}
	if b, e := os.ReadFile(bootTarget); e == nil && strings.TrimSpace(string(b)) == applyHelperID {
		return ensureApplyHelperWithCaps(root, nil)
	}
	q, e := os.ReadFile(filepath.Join(dir, "q2app"))
	if e != nil || !strings.HasPrefix(string(q), "name=Apply Toolbox Changes\n") && !strings.HasPrefix(string(q), "name=Toolbox Apply\n") {
		return errors.New("helper folder is not Toolbox's; left alone")
	}
	return os.RemoveAll(dir)
}

// applyHelperScript is the launcher. Store removal deletes only .toolbox/, so a
// launcher without the binary removes its own folder; Boot to then falls back
// to Q2 Pod.
func applyHelperScript(root string) (string, error) {
	if !filepath.IsAbs(root) || strings.ContainsAny(root, "'\r\n\x00") {
		return "", errors.New("unsupported card path")
	}
	root = filepath.Clean(root)
	return "#!/bin/sh\n" +
		"# Written by Toolbox at each start.\n" +
		"bin='" + filepath.Join(root, ".toolbox", "q2-toolbox") + "'\n" +
		"if [ ! -f \"$bin\" ]; then rm -rf '" + filepath.Join(root, applyHelperDir) + "'; exit 0; fi\n" +
		"exec \"$bin\" --apply-customizations\n", nil
}

// ensureApplyHelperWithCaps writes the helper's launcher, then its hidden q2app,
// rewriting only what differs.
func ensureApplyHelperWithCaps(root string, caps []byte) error {
	script, e := applyHelperScript(root)
	if e != nil {
		return e
	}
	dir := filepath.Join(root, applyHelperDir)
	if e = safeDir(dir); e != nil {
		return e
	}
	if e = helperFile(filepath.Join(dir, "q2-"+applyHelperDir[1:]), []byte(script), 0755); e != nil {
		return e
	}
	return helperFile(filepath.Join(dir, "q2app"), []byte(applyHelperManifest(caps)), 0644)
}

func helperFile(path string, want []byte, mode os.FileMode) error {
	st, e := os.Lstat(path)
	if e == nil && !st.Mode().IsRegular() {
		return errors.New("unsafe helper file: " + path)
	}
	if e != nil && !os.IsNotExist(e) {
		return e
	}
	if e == nil {
		if have, re := os.ReadFile(path); re == nil && bytes.Equal(have, want) && st.Mode().Perm()&mode&0111 == mode&0111 {
			return nil
		}
	}
	if e = atomicFile(path, want); e != nil {
		return e
	}
	// A card file system may refuse modes; what counts is that the launcher can run.
	if ce := os.Chmod(path, mode); ce != nil {
		if st, se := os.Stat(path); se != nil || st.Mode().Perm()&mode&0111 != mode&0111 {
			return ce
		}
	}
	return nil
}

// applyUnavailableMessage: Apply off a Q2 (a desktop host), where nothing can be mounted.
const applyUnavailableMessage = "Apply works only on a Q2. Choices kept."
