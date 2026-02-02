//go:build js && wasm

package draw

import (
	"LuaPad/ui"
	"image/color"
	"math"
	"syscall/js"

	_ "embed"

	lua "github.com/yuin/gopher-lua"
	"golang.org/x/image/colornames"
)

type Draw struct {
	L *lua.LState //luar:exclude
}

//luar:exclude
func (d *Draw) OnRequire(L *lua.LState) {
	ui.EnableCanvas()
}

func (d *Draw) TextAt(x, y int, size float32, text string, color string) {
	js.Global().Call("drawText", x, y, size, text, stringToColor(color))
}

func (d *Draw) Rect(x, y, w, h int, color string) {
	js.Global().Call("drawRect", x, y, w, h, stringToColor(color))
}

func (d *Draw) FillRect(x, y, w, h int, color string) {
	js.Global().Call("drawFillRect", x, y, w, h, stringToColor(color))
}

func (d *Draw) Line(x1, y1, x2, y2 int, color string) {
	js.Global().Call("drawLine", x1, y1, x2, y2, stringToColor(color))
}

func (d *Draw) Circle(x, y, rad int, color string) {
	js.Global().Call("drawCircle", x, y, rad, stringToColor(color))
}

func (d *Draw) PartialCircle(x, y, rad, s, e int, color string) {
	js.Global().Call("drawPartialCircle", x, y, rad, s, e, stringToColor(color))
}

func (d *Draw) ClearScreen() {
	js.Global().Call("drawClearCanvas")
}

/*
func (d *Draw) KeyDown(key int) bool {
return d.Win.Key(byte(key))
}
*/

func (d *Draw) RegisterColorRGBA(name string, r, g, b, a uint8) {
	colors[name] = color.RGBA{r, g, b, a}
}

func (d *Draw) RegisterColorHSLA(name string, H, Si, Li, A uint) {
	var S float64 = float64(Si) / 100
	var L float64 = float64(Li) / 100
	var C float64 = (1 - math.Abs(2*L-1)) * S
	var X float64 = C * (1 - math.Abs((math.Mod(float64(H)/60, 2))-1))

	h := float64(H) / 60

	var r, g, b float64
	switch {
	case 0 <= h && h < 1:
		r, g, b = C, X, 0
	case 1 <= h && h < 2:
		r, g, b = X, C, 0
	case 2 <= h && h < 3:
		r, g, b = 0, C, X
	case 3 <= h && h < 4:
		r, g, b = 0, X, C
	case 4 <= h && h < 5:
		r, g, b = X, 0, C
	default: // 5 <= h && h < 6
		r, g, b = C, 0, X
	}

	var m float64 = L - C/2

	R := uint8((r + m) * 255)
	G := uint8((g + m) * 255)
	B := uint8((b + m) * 255)

	d.RegisterColorRGBA(name, R, G, B, uint8(A))
}

func stringToColor(color string) map[string]any {
	c := colors[color]
	return map[string]any{
		"r": int(c.R),
		"g": int(c.G),
		"b": int(c.B),
		"a": int(c.A),
	}
}

var colors = map[string]color.RGBA{
	"green":  colornames.Green,
	"red":    colornames.Red,
	"blue":   colornames.Blue,
	"black":  colornames.Black,
	"white":  colornames.White,
	"yellow": colornames.Yellow,
	"purple": colornames.Purple,
	"orange": colornames.Orange,
}
