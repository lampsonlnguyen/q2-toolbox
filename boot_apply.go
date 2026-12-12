package main

// Apply at next start. Toolbox runs as root (root=1 in its q2app), but Q2 Pod
// reads the font and Now Playing files only when it starts, and every restart
// of Q2 Pod is a reboot, which drops Toolbox's bind mounts. So on firmware
// without handover (DiamondBond/q2-pod#750), Apply sets Power > Boot to to the
// hidden helper, as the user could in Q2 Pod's own Boot to row: at every
// power-on the helper applies the saved choices, then Q2 Pod starts. The user
// restarts with Q2 Pod's own clean Restart. Boot to set to another app
// (Rockbox) is never changed.

import (
	"errors"
	"os"
	"strings"
)

var bootTargetPath = "/mnt/data/boot-target"

// canApplyAtBoot: root, so Boot to can be written and the helper does the rest.
var canApplyAtBoot = func() bool { return os.Geteuid() == 0 }

// applyAtBoot points Boot to at the helper; nil when it already does.
func applyAtBoot(root string) error {
	if e := ensureApplyHelper(root); e != nil {
		return e
	}
	b, e := os.ReadFile(bootTargetPath)
	if e != nil && !os.IsNotExist(e) {
		return e
	}
	switch cur := strings.TrimSpace(string(b)); cur {
	case applyHelperID:
		return nil
	case "", "q2pod":
	default:
		return errors.New("Boot to is set to " + cur)
	}
	return durableFile(bootTargetPath, []byte(applyHelperID), 0644)
}

const restartToApplyMessage = "Restart the Q2 to apply. Choices saved."
