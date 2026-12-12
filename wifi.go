package main

// Wi-Fi in a takeover. S90play turns Wi-Fi off when Q2 Pod hands over
// (WIFI_OFF, q2-pod docs/boot.md), and again 2 s later. When the user's Wi-Fi
// switch is on (config.ini [SYSSET] WIFI=1), Toolbox starts it as Q2 Pod's own
// networkStart(1) does, after that second pass, so the wallpaper and boot
// animation catalogs work. Before Q2 Pod comes back it is stopped the same
// way WIFI_OFF stops it; Q2 Pod starts it again at its start.

import (
	"bufio"
	"os"
	"os/exec"
	"strings"
	"time"
)

const (
	wifiStart = "/usr/bin/wifi_connect.sh >/dev/null 2>&1 &"
	wifiStop  = "killall -9 wifi_connect.sh udhcpc wpa_supplicant 2>/dev/null; ifconfig wlan0 down 2>/dev/null"
	wifiAfter = 3500 * time.Millisecond
)

type takeoverWifi struct{ started chan struct{} }

func wifiSwitchOn(path string) bool {
	f, e := os.Open(path)
	if e != nil {
		return false
	}
	defer f.Close()
	section := ""
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		l := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(l, "[") && strings.HasSuffix(l, "]") {
			section = l[1 : len(l)-1]
			continue
		}
		if k, v, ok := strings.Cut(l, "="); ok && section == "SYSSET" && strings.TrimSpace(k) == "WIFI" {
			return strings.TrimSpace(v) == "1"
		}
	}
	return false
}

// startTakeoverWifi starts Wi-Fi in the background when the switch is on.
func startTakeoverWifi(config string) *takeoverWifi {
	w := &takeoverWifi{started: make(chan struct{})}
	if !wifiSwitchOn(config) {
		return w
	}
	go func() {
		time.Sleep(wifiAfter)
		if exec.Command("/bin/sh", "-c", wifiStart).Run() == nil {
			close(w.started)
		}
	}()
	return w
}

// stop ends what start began, before Q2 Pod returns.
func (w *takeoverWifi) stop() {
	select {
	case <-w.started:
		exec.Command("/bin/sh", "-c", wifiStop).Run()
	default:
	}
}
