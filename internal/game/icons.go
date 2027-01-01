package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var (
	keyFace = color.RGBA{235, 235, 235, 255}
	ink     = color.RGBA{40, 40, 45, 255}
	shade   = color.RGBA{0, 0, 0, 200}
)

func line(s *ebiten.Image, x1, y1, x2, y2, w float32, c color.Color) {
	vector.StrokeLine(s, x1, y1, x2, y2, w, c, true)
}

// drawKey рисует клавишу клавиатуры.
func drawKey(s *ebiten.Image, x, y, w float32) {
	vector.DrawFilledRect(s, x, y+4, w, 36, empty, false)
	vector.DrawFilledRect(s, x, y, w, 36, keyFace, false)
}

// drawArrow рисует стрелку с центром (x, y), angle в радианах (0 = вправо).
func drawArrow(s *ebiten.Image, x, y float32, angle float64) {
	sin, cos := math.Sincos(angle)
	at := func(dx, dy float64) (float32, float32) {
		return x + float32(dx*cos-dy*sin), y + float32(dx*sin+dy*cos)
	}
	tx, ty := at(10, 0)
	for _, p := range [][2]float64{{-9, 0}, {1, -8}, {1, 8}} {
		px, py := at(p[0], p[1])
		line(s, tx, ty, px, py, 4, ink)
	}
}

// drawEnter рисует клавишу Enter.
func drawEnter(s *ebiten.Image, x, y float32) {
	drawKey(s, x, y, 70)
	line(s, x+50, y+8, x+50, y+21, 4, ink)
	line(s, x+50, y+21, x+24, y+21, 4, ink)
	drawArrow(s, x+28, y+21, math.Pi)
}

// drawCtrl рисует клавишу Ctrl: эта надпись есть на самой клавиатуре.
func drawCtrl(s *ebiten.Image, x, y float32) {
	drawKey(s, x, y, 70)
	label := ebiten.NewImage(28, 16)
	ebitenutil.DebugPrint(label, "Ctrl")
	op := &ebiten.DrawImageOptions{}
	op.ColorScale.Scale(0.15, 0.15, 0.15, 1)
	op.GeoM.Scale(2, 2)
	op.GeoM.Translate(float64(x)+11, float64(y)+2)
	s.DrawImage(label, op)
}

// drawReplay рисует значок «сыграть ещё раз»: круговую стрелку.
func drawReplay(s *ebiten.Image, x, y float32) {
	const r = 17
	for i := range 24 {
		a, b := float64(i)*0.21, float64(i+1)*0.21
		line(s, x+r*float32(math.Cos(a)), y+r*float32(math.Sin(a)),
			x+r*float32(math.Cos(b)), y+r*float32(math.Sin(b)), 5, keyFace)
	}
	end := 24 * 0.21
	ex, ey := x+r*float32(math.Cos(end)), y+r*float32(math.Sin(end))
	line(s, ex, ey, ex-12, ey-1, 5, keyFace)
	line(s, ex, ey, ex-1, ey+12, 5, keyFace)
}
