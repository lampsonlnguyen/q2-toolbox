package main

import (
	"image"
	"testing"
)

// A prompt opens on Cancel; only its act acts, from Centre or a touch.
func TestPrompt(t *testing.T) {
	key := func(c int) event { return event{kind: 'k', act: 'u', code: c} }
	w := wheelMotion{units: 1}
	s := &store{confirm: true}
	if s.prompted(key(keyCentre), &w) || s.confirm {
		t.Error("Centre on Cancel")
	}
	s.confirm = true
	if s.prompted(key(keyReturn), &w) || s.confirm {
		t.Error("Return")
	}
	s.confirm, s.confirmRow = true, 0
	if s.prompted(event{kind: 'w', code: -9}, &w); s.confirmRow != 1 || !s.prompted(key(keyCentre), &w) || s.confirm {
		t.Error("the act")
	}
	_, _, top := promptBox()
	x := viewW / 2
	for i, v := range []struct{ y, row int }{{top - 1, -1}, {top, 0}, {top + popRow, 1}, {top + 2*popRow, -1}} {
		if got := promptRow(x, v.y); got != v.row {
			t.Error(i, got)
		}
		s.ask()
		if s.prompted(event{kind: 't', act: 'u', x: x, y: v.y}, &w) || !s.confirm {
			t.Error("a lift with no press", i)
		}
		s.prompted(event{kind: 't', act: 'd', x: x, y: v.y}, &w)
		if s.prompted(event{kind: 't', act: 'u', x: x, y: v.y}, &w) != (v.row == 1) || s.confirm != (v.row < 0) {
			t.Error("touch", i)
		}
	}
	s.ask()
	s.prompted(event{kind: 't', act: 'd', x: x, y: top}, &w)
	if s.prompted(event{kind: 't', act: 'u', x: x, y: top + popRow}, &w) || !s.confirm || promptRow(popX-1, top) != -1 || promptRow(popX+popW, top) != -1 {
		t.Error("a swipe across the rows, or a touch beside them")
	}
}

func TestTabs(t *testing.T) {
	w := wheelMotion{units: 1}
	for x, tab := range map[int]int{0: 0, 20: 0, 100: 0, 129: 1, 187: 1, 244: 2, 355: 2, 374: 2} {
		s := &store{tab: 1}
		if s.handle(event{kind: 't', act: 'u', x: x, y: rowsTop() - 1}, &w); s.tab != tab {
			t.Error(x, s.tab)
		}
	}
	for code, tab := range map[int]int{keyPrev: 2, keyNext: 1} {
		s := &store{}
		if s.press(code); s.tab != tab {
			t.Error(code, s.tab)
		}
	}
}

func TestBox(t *testing.T) {
	im := image.NewRGBA(image.Rect(0, 0, 60, 40))
	box(im, 0, 0, 60, 40, 20, white)
	sum := 0
	for i := 0; i < len(im.Pix); i += 4 {
		sum += int(im.Pix[i])
	}
	if at := 20*40 + 1256; sum/255 < at-4 || sum/255 > at+4 || im.Pix[0] != 0 || im.RGBAAt(30, 0) != white || im.RGBAAt(0, 20) != white {
		t.Error(sum/255, at)
	}
}
