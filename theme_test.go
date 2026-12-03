package main

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"testing"
	"time"
)

var noon = time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)

const aubergine = "q2theme 1\nname Aubergine\naccent #C04A8A\ncolor bg #1e1226\nbattery inside\nend\n"

func lookOf(t *testing.T, ini, card, popup string, now time.Time) look {
	t.Helper()
	d := t.TempDir()
	c, k := filepath.Join(d, "config.ini"), filepath.Join(d, "theme")
	for path, s := range map[string]string{c: "[IPOD]\n" + ini + "\n", k: card} {
		if e := os.WriteFile(path, []byte(s), 0644); e != nil {
			t.Fatal(e)
		}
	}
	return readLook(c, k, popup, now)
}

func hexOf(c ...color.RGBA) (s string) {
	for _, c := range c {
		s += fmt.Sprintf(" %02x%02x%02x", c.R, c.G, c.B)
	}
	return s[1:]
}

func TestLookThemes(t *testing.T) { // page, bar, its line, ink, a second line, a control, the chosen row, its ink
	for ini, want := range map[string]string{
		"THEME=0":                    "000000 000000 000000 ffffff 8c8c8c 2c2c2e 424242 ffffff",
		"THEME=0\nLIGHT=1":           "f4f4f4 f4f4f4 f4f4f4 161616 7b7b7b e9e9ec bbbbbb 161616",
		"THEME=1":                    "000000 1c1c1c 333333 ffffff 949294 2c2c2e 007dde ffffff",
		"THEME=1\nLIGHT=1":           "ffffff cecbce 5a595a 000000 6b6d6b e9e9ec 007dde ffffff",
		"THEME=2\nACCENT=4":          "000000 000000 000000 ffffff aaaaaa 2c2c2e 2a6ad8 ffffff",
		"THEME=2\nACCENT=4\nLIGHT=1": "f4f4f4 dedede dedede 161616 606060 e9e9ec 2a6ad8 ffffff",
		"THEME=3":                    "000000 1c1c1c 333333 ffffff 949294 2c2c2e 007dde ffffff",
		"THEME=3\nLIGHT=1":           "ffffff cecbce 5a595a 000000 6b6d6b e9e9ec 007dde ffffff",
	} {
		l := lookOf(t, ini, "", "", noon)
		if got := hexOf(l.page, l.bar, l.line, l.ink, l.quiet, l.rest, l.pick, l.pickInk); got != want {
			t.Errorf("%q: %s, want %s", ini, got, want)
		}
	}
}

func TestLookAccents(t *testing.T) {
	picks := [11]string{"424242", "e8123f", "13838d", "8c732c", "2a6ad8", "c45400", "903868", "eeeeec", "647f34", "007dde", "ffbbdd"}
	for theme, v := range []struct {
		key, def string
		not      []int // not in the theme's list
	}{
		{"MINIMAL_ACCENT", picks[0], []int{9}},
		{"CLASSIC_LIGHT_ACCENT", picks[9], []int{7}},
		{"ACCENT", picks[0], []int{7, 9}},
		{"CLASSIC_LIGHT_ACCENT", picks[9], []int{7}},
	} {
		for a, want := range picks {
			for _, n := range v.not {
				if a == n {
					want = v.def
				}
			}
			ink := "ffffff"
			if want == "eeeeec" || want == "ffbbdd" {
				ink = "171717"
			}
			l := lookOf(t, fmt.Sprintf("THEME=%d\n%s=%d", theme, v.key, a), "", "", noon)
			if got := hexOf(l.pick, l.pickInk); got != want+" "+ink {
				t.Errorf("theme %d accent %d: %s", theme, a, got)
			}
		}
	}
	for ini, want := range map[string]string{ // the chosen row, its ink, and what is lit
		"THEME=0\nMINIMAL_ACCENT=7\nLIGHT=1":        "252527 e0e0e0 383838 ffffff",
		"THEME=2\nACCENT=0":                         "424242 ffffff d8d8d8 171717",
		"THEME=2\nACCENT=10\nLIGHT=1":               "ffbbdd 171717 ffbbdd 171717",
		"THEME=1":                                   "007dde ffffff 207cde ffffff",
		"THEME=1\nCLASSIC_LIGHT_ACCENT=0\nLIGHT=1":  "424242 ffffff 272727 ffffff",
		"THEME=3\nCLASSIC_LIGHT_ACCENT=10":          "ffbbdd 171717 ffb6de 171717",
		"THEME=1\nCLASSIC_LIGHT_ACCENT=10\nLIGHT=1": "ffbbdd 171717 c96396 ffffff",
		"THEME=0\nMINIMAL_ACCENT=1":                 "e8123f ffffff e8123f ffffff",
	} {
		l := lookOf(t, ini, "", "", noon)
		if got := hexOf(l.pick, l.pickInk, l.on, l.onInk); got != want {
			t.Errorf("%q: %s, want %s", ini, got, want)
		}
	}
}

func TestLookAuto(t *testing.T) {
	for hour, want := range map[int]bool{0: false, 6: false, 7: true, 18: true, 19: false} {
		if l := lookOf(t, "LIGHT=2", "", "", time.Date(2026, 12, 3, hour, 59, 0, 0, time.UTC)); l.light != want {
			t.Error("hour", hour, l.light)
		}
	}
}

func TestLookMalformed(t *testing.T) {
	def := readLook("", "", "", noon)
	if def.theme != themeMinimal || def.light || !def.rounded || hexOf(def.pick) != "424242" {
		t.Fatal("defaults", def)
	}
	for _, ini := range []string{"", "[IPOD", "[SYSSET]\nTHEME=2\nLIGHT=1", "THEME=4\nLIGHT=3\nMINIMAL_ACCENT=11\nROUNDED=2",
		"THEME=0x2\nLIGHT=-1\nMINIMAL_ACCENT=1a", "THEME=0002\nLIGHT=\nMINIMAL_ACCENT", "THEME=+2", "\x00\xff"} {
		if l := lookOf(t, ini, "", "", noon); l != def {
			t.Errorf("%q: %+v", ini, l)
		}
	}
	if l := lookOf(t, " THEME = 2 \r\nACCENT=4\r\nTHEME=0\r", "", "", noon); l.theme != themeModern || hexOf(l.pick) != "2a6ad8" {
		t.Error("spaces, CRLF and a second THEME", l)
	}
	for ini, want := range map[string]bool{"ROUNDED=0": false, "THEME=2": false, "THEME=2\nROUNDED=1": true, "THEME=1\nROUNDED=1": false} {
		if l := lookOf(t, ini, "", "", noon); l.rounded != want {
			t.Error("rounded", ini)
		}
	}
}

func TestLookCardTheme(t *testing.T) {
	for _, theme := range []int{0, 2} {
		l := lookOf(t, fmt.Sprintf("THEME=%d\nLIGHT=1", theme), aubergine, "", noon)
		if got := hexOf(l.page, l.bar, l.line, l.ink, l.rest, l.pick, l.pickInk, l.on); l.light || got != "1e1226 1e1226 1e1226 ffffff 443a4b c04a8a ffffff c04a8a" {
			t.Error("theme", theme, l.light, got)
		}
	}
	for _, theme := range []int{1, 3} {
		ini := fmt.Sprintf("THEME=%d\nLIGHT=1", theme)
		if lookOf(t, ini, aubergine, "", noon) != lookOf(t, ini, "", "", noon) {
			t.Error("Classic took the card theme", theme)
		}
	}
	l := lookOf(t, "THEME=2", "\xef\xbb\xbfq2theme 1\r\ncolor bg #ffeedd\r\naccent #ffff00\r\nend\r\n\r\n", "", noon)
	if got := hexOf(l.page, l.bar, l.ink, l.pick, l.pickInk); !l.light || got != "ffeedd ffeedd 161616 8c8c00 ffffff" {
		t.Error("a light page and a pale accent", got)
	}
	plain := lookOf(t, "THEME=2", "", "", noon)
	for _, card := range []string{"accent #c04a8a\nend\n", "q2theme 2\naccent #c04a8a\nend\n", "q2theme 1\naccent #c04a8a\n", "q2theme 1\naccent #c04a8a\nend\nname x\n",
		"q2theme 1\naccent #c04a8\ncolor bg 1e1226\naccent  #c04a8a\nend\n", "q2theme 1\nname \x00\naccent #c04a8a\nend\n"} {
		if lookOf(t, "THEME=2", card, "", noon) != plain {
			t.Errorf("%q", card)
		}
	}
}

func TestLookPopup(t *testing.T) {
	all := func(p popup) string { return hexOf(p.box, p.frame, p.title, p.text, p.pick, p.pickText) }
	env := "363636 4a4a4a ffffff aaaaaa c04a8a 123456"
	if l := lookOf(t, "THEME=2\nLIGHT=2\nACCENT=4", "", "modern "+env+" 1 2 3", noon); l.pop.style != themeModern || all(l.pop) != env || l.light || hexOf(l.pick) != "2a6ad8" {
		t.Error(l)
	}
	if l := lookOf(t, "THEME=1", "", "classic ffffff 848584 000000 000000 0081de ffffff", noon); !l.light || all(l.pop) != "ffffff 848584 000000 000000 007dde ffffff" {
		t.Error("Classic's, in the half the firmware is in", l)
	}
	plain := lookOf(t, "THEME=2", "", "", noon)
	for _, s := range []string{"", "glass " + env, "modern 363636", "modern 36363 4a4a4a ffffff aaaaaa c04a8a ffffff", "classic invalid"} {
		if lookOf(t, "THEME=2", "", s, noon) != plain {
			t.Errorf("%q", s)
		}
	}
	for ini, want := range map[string]string{ // without Q2_POPUP, as the firmware works them out
		"THEME=0":           "000000 4a4a4a ffffff 8c8c8c ffffff ffffff",
		"THEME=1\nLIGHT=1":  "ffffff 5a595a 000000 000000 007dde ffffff",
		"THEME=2\nACCENT=4": "1c1c1c 3a3a3a ffffff aaaaaa 2a6ad8 ffffff",
	} {
		if got := all(lookOf(t, ini, "", "", noon).pop); got != want {
			t.Errorf("%q: %s", ini, got)
		}
	}
}
