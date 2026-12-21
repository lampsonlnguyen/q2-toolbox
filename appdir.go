package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
)

// appDir is Toolbox's own folder. Q2 Pod 2.x can keep a relocatable app in
// /mnt/mmc/.q2/apps/toolbox/ instead of /mnt/mmc/.toolbox/ and passes the folder
// in Q2_APP_DIR; older firmware sets nothing, so the program's folder follows,
// then the card root's.
// https://github.com/DiamondBond/q2-pod/blob/main/docs/apps.md#app-directory
func appDir() string {
	if dir := os.Getenv("Q2_APP_DIR"); dir != "" {
		if st, e := os.Stat(filepath.Join(dir, "q2-toolbox")); e == nil && st.Mode().IsRegular() {
			return filepath.Clean(dir)
		}
	}
	if exe, e := os.Executable(); e == nil && filepath.Base(exe) == "q2-toolbox" {
		return filepath.Dir(exe)
	}
	return "/mnt/mmc/.toolbox"
}

// toolboxDir is Toolbox's folder on the card at root: appDir() when it is on
// that card, else root/.toolbox (tests, and a card mounted elsewhere).
func toolboxDir(root string) string {
	if d := appDir(); root != "" && strings.HasPrefix(d, filepath.Clean(root)+"/") {
		return d
	}
	return filepath.Join(root, ".toolbox")
}

// The stock default.ttf snapshot, taken before a custom System Font is mounted
// over it, so Stock + Font Size can be scaled from it later. It lives on the
// card (about 9 MB), not in /tmp: /tmp is RAM on the Q2 (issue #13).
const fontBaselineName = "original-font.ttf"

func fontBaselinePath(root string) string { return filepath.Join(toolboxDir(root), fontBaselineName) }

// fontBaseline finds the snapshot: the card's, else one an older Toolbox left in /tmp.
func fontBaseline(root, tmp string) string {
	for _, p := range []string{fontBaselinePath(root), filepath.Join(tmp, fontBaselineName)} {
		if st, e := os.Lstat(p); e == nil && st.Mode().IsRegular() {
			return p
		}
	}
	return ""
}

// saveFontBaseline writes the snapshot to the card unless an identical one is
// there, and drops any /tmp copy to give the RAM back.
func saveFontBaseline(root, tmp string, b []byte) error {
	p := fontBaselinePath(root)
	if old, e := os.ReadFile(p); e != nil || !bytes.Equal(old, b) {
		if e = os.MkdirAll(filepath.Dir(p), 0755); e != nil {
			return e
		}
		if e = atomicFile(p, b); e != nil {
			return e
		}
	}
	_ = os.Remove(filepath.Join(tmp, fontBaselineName))
	return nil
}
