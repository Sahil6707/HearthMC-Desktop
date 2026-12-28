package main

import (
	"image"
	"image/png"
	"os"
	"runtime"
	"testing"
)

// Capture just the test app's client area. Never capture the desktop.
func renderApp(t *testing.T, window uintptr) *image.RGBA {
	t.Helper()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var pin runtime.Pinner
	defer pin.Unpin()
	var bounds rect
	pin.Pin(&bounds)
	if call("GetClientRect", window, ptr(&bounds)) == 0 {
		t.Fatal("client bounds")
	}
	w, h := int(bounds.R), int(bounds.B)
	if w != 834 || h != 548 {
		t.Fatalf("unexpected layout %dx%d", w, h)
	}
	screen := call("GetDC", window)
	defer call("ReleaseDC", window, screen)
	dc := g("CreateCompatibleDC", screen)
	defer g("DeleteDC", dc)
	bmp := g("CreateCompatibleBitmap", screen, uintptr(w), uintptr(h))
	defer g("DeleteObject", bmp)
	old := g("SelectObject", dc, bmp)
	if call("PrintWindow", window, dc, 1) == 0 {
		t.Fatal("could not paint app window")
	}
	g("SelectObject", dc, old)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	pin.Pin(&img.Pix[0])
	header := [11]int32{40, int32(w), int32(-h), 32<<16 | 1}
	pin.Pin(&header)
	if g("GetDIBits", dc, bmp, 0, uintptr(h), ptr(&img.Pix[0]), ptr(&header[0]), 0) != uintptr(h) {
		t.Fatal("reading app pixels")
	}
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+2], img.Pix[i+3] = img.Pix[i+2], img.Pix[i], 255
	}
	return img
}
func verifyButtons(t *testing.T, window uintptr, name string, ids ...int) {
	t.Helper()
	img := renderApp(t, window)
	if name != "" {
		f, e := os.Create(name)
		if e != nil {
			t.Fatal(e)
		}
		e = png.Encode(f, img)
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, id := range ids {
		hwnd := call("GetDlgItem", window, uintptr(id))
		var r rect
		var pin runtime.Pinner
		pin.Pin(&r)
		if call("GetWindowRect", hwnd, ptr(&r)) == 0 || call("IsWindowVisible", hwnd) == 0 {
			t.Fatalf("missing button %d", id)
		}
		call("MapWindowPoints", 0, window, ptr(&r), 2)
		pin.Unpin()
		// Exclude the frame and focus rectangle. A blank owner-drawn button
		// still reports the correct text via WM_GETTEXT.
		inner := image.Rect(int(r.L), int(r.T), int(r.R), int(r.B)).Inset(8)
		if !inner.In(img.Bounds()) || inner.Empty() {
			t.Fatalf("button %d outside window", id)
		}
		var histogram [256]int
		for y := inner.Min.Y; y < inner.Max.Y; y++ {
			for x := inner.Min.X; x < inner.Max.X; x++ {
				c := img.RGBAAt(x, y)
				histogram[(int(c.R)+int(c.B)+int(c.G))/3]++
			}
		}
		dark, light := 0, 255
		for dark < 255 && histogram[dark] < 10 {
			dark++
		}
		for light > 0 && histogram[light] < 10 {
			light--
		}
		if light-dark < 32 {
			t.Errorf("button %d appears blank in %v (contrast %d)", id, inner, light-dark)
		}
	}
}
