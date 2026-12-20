package main

import (
	"os"
	"path/filepath"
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
