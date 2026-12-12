package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/image/font/gofont/goregular"
)

func planChange(p overlayPlan, key string) ([]byte, bool) {
	for _, c := range p.changes {
		if c.key == key {
			return c.data, true
		}
	}
	return nil, false
}

func TestThemeFontsFollowTheSystemFont(t *testing.T) {
	root := t.TempDir()
	tmp, m := overlayFixture(t)
	if e := initCustom(root); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(customDir(root, customFont), "Go.ttf"), goregular.TTF, 0600); e != nil {
		t.Fatal(e)
	}
	// Stock system font: the theme faces stay stock.
	p, e := buildOverlayPlan(root, tmp, m)
	if e != nil {
		t.Fatal(e)
	}
	for _, k := range []string{"bold.ttf", "classic-light.ttf"} {
		if d, ok := planChange(p, k); !ok || d != nil {
			t.Fatal("stock theme face", k)
		}
	}
	if e = saveSelection(root, customFont, "Go.ttf"); e != nil {
		t.Fatal(e)
	}
	p, e = buildOverlayPlan(root, tmp, m)
	if e != nil {
		t.Fatal(e)
	}
	for _, k := range []string{"font.ttf", "bold.ttf", "classic-light.ttf"} {
		d, ok := planChange(p, k)
		if !ok || d == nil || sumFontBytes(d) != 0xB1B0AFBA {
			t.Fatal("custom face missing", k)
		}
	}
	if e = executeOverlay(tmp, p, m); e != nil || m.mounted[boldTarget] == "" || m.mounted[classicTarget] == "" {
		t.Fatal("theme faces not mounted", e, m.mounted)
	}
	if b, _ := os.ReadFile(filepath.Join(tmp, "original-bold.ttf")); !bytes.Equal(b, []byte("stock")) {
		t.Fatal("baseline", string(b))
	}
	// Off: back to stock faces, the system font kept.
	if e = saveThemeFonts(root, false); e != nil {
		t.Fatal(e)
	}
	p, e = buildOverlayPlan(root, tmp, m)
	if e != nil {
		t.Fatal(e)
	}
	if e = executeOverlay(tmp, p, m); e != nil || m.mounted[boldTarget] != "" || m.mounted[fontTarget] == "" {
		t.Fatal("off", e, m.mounted)
	}
	if v, _ := themeFontsSetting(root); v != "off" || p.desired[themeFontsKey] != "off" {
		t.Fatal("setting", v)
	}
}

func TestThemeFontsRefuseWhatTheFacesNeed(t *testing.T) {
	if themeFontsUsable(goregular.TTF) != "" {
		t.Fatal("Go Regular has Basic Latin")
	}
	if themeFontsUsable(make([]byte, themeFontLimit+1)) == "" {
		t.Fatal("over the limit")
	}
}

func TestApplyFromToolboxHandsOver(t *testing.T) {
	s, _, _ := flow(t)
	s.root = t.TempDir()
	s.home, s.customDirty = true, true
	dir := t.TempDir()
	addonCapsPath, handoverPath = filepath.Join(dir, "caps"), filepath.Join(dir, "q2-toolbox.handover")
	defer func() { addonCapsPath, handoverPath = "/tmp/q2-addon.caps", "/tmp/q2-toolbox.handover" }()
	if e := os.WriteFile(addonCapsPath, []byte("game takeover handover\n"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := ensureApplyHelperWithCaps(s.root, []byte("handover")); e != nil {
		t.Fatal(e)
	}
	s.press(keyReturn)
	if !s.menuExitPrompt || s.confirmRow != 0 {
		t.Fatal("review")
	}
	if !s.handle(event{kind: 'k', act: 'u', code: keyCentre}, &wheelMotion{units: 1}) || !s.applyRequested {
		t.Fatal("Apply should leave for the helper")
	}
	if b, _ := os.ReadFile(handoverPath); string(b) != "toolbox-apply\n" {
		t.Fatalf("handover %q", b)
	}
}
