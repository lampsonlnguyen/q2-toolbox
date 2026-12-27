package main

// Theme Fonts: Q2 Pod draws Classic's labels in fonts/classic-light.ttf and
// bold labels (Modern's Now Playing title, Classic's fallback) in
// fonts/bold.ttf, not default.ttf. With a custom System Font and Theme Fonts
// on, the same font is mounted over both, each sized to the capitals of the
// face it replaces, so every theme shows it. Each copy is the font cut to the
// characters the firmware draws from those faces (font_subset.go), and a font
// without Basic Latin is never used for them.

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

const (
	boldTarget    = "/release/assets/default/raw/fonts/bold.ttf"
	classicTarget = "/release/assets/default/raw/fonts/classic-light.ttf"
	themeFontsKey = customKind("theme-fonts")
	basicLatin    = " !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~"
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

// addThemeFontOverlays plans bold.ttf and classic-light.ttf: face (themeFace)
// sized to each, or stock when it is nil: no custom font, the setting off or a
// font that can't stand in. A firmware without the face is left alone.
func addThemeFontOverlays(p *overlayPlan, tmp string, ops overlayOps, face []byte, scale string) error {
	for _, t := range themeFontTargets {
		if face == nil {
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
		data, e := fitFontBytes(customFont, bytes.Clone(face), scale, fitCap, faceCapRatio(orig))
		if e != nil {
			return e
		}
		if e = p.add(t.key, data); e != nil {
			return e
		}
	}
	return nil
}
