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
// .toolbox-apply/, itself at every start. Toolbox runs without root, so the
// helper does the root work. On Q2 Pod with the handover capability it is
// hidden and Apply starts it (/tmp/q2-toolbox.handover); elsewhere it is the
// Apply Toolbox Changes row in Library > Apps, which Toolbox tells the user to run.
const applyHelperDir = ".toolbox-apply"
const applyHelperID = "toolbox-apply"
const hiddenApplyHelperQ2app = "name=Apply Toolbox Changes\nrow=library\ntakeover=1\nhidden=1\n"
var addonCapsPath = "/tmp/q2-addon.caps"

// handoverPath is the game's own request file (q2-pod addon.c game_handover,
// https://github.com/DiamondBond/q2-pod/pull/750).
var handoverPath = "/tmp/q2-toolbox.handover"

func supportsHandover(caps []byte) bool { return hasCap(caps, "handover") }

func hasCap(caps []byte, want string) bool {
	for _, word := range strings.Fields(string(caps)) {
		if word == want { return true }
	}
	return false
}

// firmwareHas asks the capability words, or while Q2 Pod has not started yet (the helper as
// Boot to) those Toolbox kept beside the helper at its last start.
func firmwareHas(root, word string) bool {
	caps, e := os.ReadFile(addonCapsPath)
	if e != nil { caps, _ = os.ReadFile(filepath.Join(root, applyHelperDir, "caps")) }
	return hasCap(caps, word)
}

// applyHelperQ2app is the helper as a row in Library > Apps: on Q2 Pod without
// handover the user runs it there, as Toolbox's message says.
const applyHelperQ2app = "name=Apply Toolbox Changes\nrow=library\ntakeover=1\n"

// applyHelperManifest: hidden where Toolbox can start the helper itself (handover), else a row.
func applyHelperManifest(caps []byte) string {
	if supportsHandover(caps) { return hiddenApplyHelperQ2app }
	return applyHelperQ2app
}

// applyUpdateMessage: where to apply on Q2 Pod without handover. The helper row
// appears after Q2 Pod's next card scan (a restart, USB storage, an App Store job).
const applyUpdateMessage = "Run Library > Apps > Apply Toolbox Changes"

// requestHandover asks the firmware to run the helper once Toolbox ends.
func requestHandover() error { return atomicFile(handoverPath, []byte(applyHelperID+"\n")) }

// applyHelperScript is the launcher. Store removal deletes only Toolbox's own
// folder, so a launcher without the binary removes its own folder; Boot to then
// falls back to Q2 Pod. Toolbox is relocatable: Q2 Pod 2.x keeps it in
// .q2/apps/toolbox/, older firmware (and a manual install until the next mount)
// in .toolbox/, so the launcher runs whichever is there.
func applyHelperScript(root string) (string, error) {
	if !filepath.IsAbs(root) || strings.ContainsAny(root, "'\r\n\x00") {
		return "", errors.New("unsupported card path")
	}
	root = filepath.Clean(root)
	return "#!/bin/sh\n" +
		"# Written by Toolbox at each start.\n" +
		"for bin in '" + filepath.Join(root, ".q2", "apps", "toolbox", "q2-toolbox") + "' '" +
		filepath.Join(root, ".toolbox", "q2-toolbox") + "'; do\n" +
		"    [ -f \"$bin\" ] && exec \"$bin\" --apply-customizations\n" +
		"done\n" +
		"rm -rf '" + filepath.Join(root, applyHelperDir) + "'\n" +
		"exit 0\n", nil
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
	if e = helperFile(filepath.Join(dir, "caps"), caps, 0644); e != nil {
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
