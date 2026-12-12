package main

// Theme Fonts: Q2 Pod draws Classic's labels in fonts/classic-light.ttf and
// bold labels (Modern's Now Playing title, Classic's fallback) in
// fonts/bold.ttf, not default.ttf. With a custom System Font and Theme Fonts
// on, the same font is mounted over both, each sized to the capitals of the
// face it replaces, so every theme shows it. The firmware assumes those faces
// hold their own character sets, so a font without Basic Latin is never used
// for them, and a font over themeFontLimit is left to default.ttf alone
// (RAM: each face is a /tmp copy).

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

const (
	boldTarget     = "/release/assets/default/raw/fonts/bold.ttf"
	classicTarget  = "/release/assets/default/raw/fonts/classic-light.ttf"
	themeFontLimit = 6 * 1024 * 1024
	themeFontsKey  = customKind("theme-fonts")
	basicLatin     = " !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~"
)

var themeFontTargets = []overlayTarget{{"bold.ttf", boldTarget, fontAssetLimit}, {"classic-light.ttf", classicTarget, fontAssetLimit}}

func themeFontsPath(root string) string { return filepath.Join(customBase(root), "theme_fonts.txt") }

// themeFontsSetting is "" (on, the default) or "off".
func themeFontsSetting(root string) (string, error) {
	b, e := customRead(themeFontsPath(root), 16)
	if os.IsNotExist(e) {
		return "", nil
	}
	if e != nil {
		return "", e
	}
	switch v := strings.TrimSpace(string(b)); v {
	case "", "on":
		return "", nil
	case "off":
		return "off", nil
	}
	return "", errors.New("Invalid Theme Fonts setting")
}

func saveThemeFonts(root string, on bool) error {
	if e := initCustom(root); e != nil {
		return e
	}
	v := "on\n"
	if !on {
		v = "off\n"
	}
	return atomicFile(themeFontsPath(root), []byte(v))
}

func themeFontsLabel(v string) string {
	if v == "off" {
		return "Off"
	}
	return "On"
}

// themeFontsUsable says why a font can't stand in for the theme faces, "" when it can.
func themeFontsUsable(raw []byte) string {
	if len(raw) > themeFontLimit {
		return "Theme Fonts skip fonts over 6 MB"
	}
	if !covers(raw, basicLatin) {
		return "Theme Fonts need A–Z, 0–9 and punctuation"
	}
	return ""
}

// addThemeFontOverlays plans bold.ttf and classic-light.ttf: raw sized to each
// face, or nil (stock) when there is no custom font, the setting is off or the
// font can't stand in. A firmware without the face is left alone.
func addThemeFontOverlays(p *overlayPlan, tmp string, ops overlayOps, raw []byte, scale string, on bool) error {
	use := raw != nil && on && themeFontsUsable(raw) == ""
	for _, t := range themeFontTargets {
		if !use {
			if e := p.add(t.key, nil); e != nil {
				return e
			}
			continue
		}
		owned, e := ops.owned(filepath.Join(tmp, t.key), t.dst)
		if e != nil {
			return e
		}
		if e = ops.check(t.dst); e != nil {
			if os.IsNotExist(e) && !owned {
				continue
			}
			return e
		}
		baseline := filepath.Join(tmp, "original-"+t.key)
		var orig []byte
		if owned {
			orig, e = customRead(baseline, t.limit)
		} else if orig, e = ops.read(t.dst, t.limit); e == nil {
			e = atomicFile(baseline, orig)
		}
		if e != nil {
			return e
		}
		data, e := fitFontBytes(customFont, bytes.Clone(raw), scale, fitCap, faceCapRatio(orig))
		if e != nil {
			return e
		}
		if e = p.add(t.key, data); e != nil {
			return e
		}
	}
	return nil
}
