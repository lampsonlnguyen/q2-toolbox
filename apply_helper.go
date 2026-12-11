package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// The App Store unpacks only .toolbox/, but the firmware finds takeover apps
// only as folders in the card root. So Toolbox writes its apply helper,
// .toolbox-apply/, itself at every start. Its row in Library > Apps hands the
// device over (takeover=1): Q2 Pod stops, the helper applies as root, and Q2 Pod
// starts again. Power > Boot to can run it at every power-on as well.
const applyHelperDir = ".toolbox-apply"
// row=library puts it in Library > Apps; without it the firmware lists it on Streaming.
const applyHelperQ2app = "name=Apply Toolbox Changes\nrow=library\ntakeover=1\n"
const applyHelperMessage = "Library > Apps > Apply Toolbox Changes"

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

// ensureApplyHelper writes the helper's launcher, then its q2app (which makes
// the firmware list it), rewriting only what differs.
func ensureApplyHelper(root string) error {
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
	return helperFile(filepath.Join(dir, "q2app"), []byte(applyHelperQ2app), 0644)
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
