package main

// The apply helper's screen. The takeover has stopped Q2 Pod, so the panel is free: the helper
// shows what it changes and how that went, then exits and the firmware starts Q2 Pod again.

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"log"
	"strings"
	"time"
)

func applyWithScreen(root string) int {
	var ks []customKind
	if customPending(root) {
		ks = pendingKinds(root, readCustomStatus(root))
	}
	var lines []string
	var scr *framebuffer
	if customPending(root) { // show even if only startup animation is pending; routine boot stays quiet
		initLanguage(configFile)
		for _, k := range ks {
			title, v := pendingLabel(root, k)
			lines = append(lines, title+"  "+v)
		}
		var e error
		if scr, e = openFramebuffer("/dev/fb0"); e != nil {
			log.Print(e)
		}
	}
	im := image.NewRGBA(image.Rect(0, 0, viewW, viewH))
	show := func(title string, titleInk color.RGBA, sub, state string, stateInk color.RGBA, foot string) {
		if scr == nil {
			return
		}
		applyScreen(im, lines, title, titleInk, sub, state, stateInk, foot)
		if e := scr.present(im); e != nil {
			log.Print(e)
		}
	}
	grey := color.RGBA{0x8c, 0x8c, 0x8c, 0xff}
	show("Applying changes", tool, "Q2 Pod is paused. Keep the card in.", "applying", tool, "")
	err := errors.Join(applyStartup(), applyCustomizations(root))
	if err == nil {
		err = clearCustomPending(root)
	}
	if err != nil {
		first, _, _ := strings.Cut(err.Error(), "\n")
		show("Not applied", tool, first, "not applied", grey, "Your choices stay pending in Toolbox")
	} else {
		show("Changes applied", white, fmt.Sprint(len(lines), " changed"), "done", grey, "Q2 Pod starts again in a moment")
	}
	if scr != nil {
		time.Sleep(1500 * time.Millisecond)
		scr.close()
	}
	if err != nil {
		log.Print(err)
		return 1
	}
	return 0
}

// applyScreen is dark in every theme: Q2 Pod's look is not on screen while it is stopped.
func applyScreen(im *image.RGBA, lines []string, title string, titleInk color.RGBA, sub, state string, stateInk color.RGBA, foot string) {
	grey, dim := color.RGBA{0x8c, 0x8c, 0x8c, 0xff}, color.RGBA{0x2c, 0x2c, 0x2e, 0xff}
	rect(im, 0, 0, viewW, viewH, color.RGBA{A: 0xff})
	sans20.text(im, 22, 16, 330, 30, alignLeft, title, titleInk)
	sans14.text(im, 22, 44, 330, 22, alignLeft, sub, grey)
	rect(im, 22, 74, viewW-44, 1, dim)
	for i, l := range lines {
		if i == 6 {
			sans14.text(im, 22, 86+i*30, 250, 30, alignLeft, fmt.Sprint("and ", len(lines)-6, " more"), grey)
			break
		}
		sans15.text(im, 22, 86+i*30, 250, 30, alignLeft, l, white)
		sans14.text(im, viewW-22, 86+i*30, 90, 30, alignRight, state, stateInk)
	}
	sans14.text(im, 22, 278, 330, 26, alignLeft, foot, grey)
}
