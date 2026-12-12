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
// .toolbox-apply/, itself at every start. It is always hidden (no row in
// Library > Apps); Power > Boot to still lists it. Apply in Toolbox writes the
// helper's id to /tmp/q2-toolbox.handover and leaves: firmware with the
// handover capability then runs the helper as a takeover, which applies as
// root and starts Q2 Pod again.
const applyHelperDir = ".toolbox-apply"
const applyHelperID = "toolbox-apply"
const hiddenApplyHelperQ2app = "name=Apply Toolbox Changes\nrow=library\ntakeover=1\nhidden=1\n"
var addonCapsPath = "/tmp/q2-addon.caps"

// handoverPath is the game's own request file (q2-pod addon.c game_handover,
// https://github.com/DiamondBond/q2-pod/pull/750).
var handoverPath = "/tmp/q2-toolbox.handover"

func supportsHandover(caps []byte) bool {
	for _, word := range strings.Fields(string(caps)) {
		if word == "handover" { return true }
	}
	return false
}

func applyHelperManifest(caps []byte) string { return hiddenApplyHelperQ2app }

const applyUpdateMessage = "Update Q2 Pod to apply. Choices kept."

// requestHandover asks the firmware to run the helper once Toolbox ends.
func requestHandover() error { return atomicFile(handoverPath, []byte(applyHelperID+"\n")) }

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
	caps, _ := os.ReadFile(addonCapsPath)
	return ensureApplyHelperWithCaps(root, caps)
}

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
