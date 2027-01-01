package entity

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"hunter/internal/assets"
)

var (
	Stand  = Clip{3, 3}
	Walk   = Clip{4, 14}
	Fire   = Clip{56, 61} // выстрел, отдача, дым и гильза
	Reload = Clip{49, 53}
	Cloud  = Clip{24, 26}
	Turn   = Clip{40, 44}
	Empty  = Clip{49, 53}
)

type Hunter struct {
	X, Y, Rot float64
	Anim      Anim
}

// Ahead возвращает точку на расстоянии step по направлению взгляда.
func (h *Hunter) Ahead(step float64) (float64, float64) {
	a := (h.Rot - 180) * math.Pi / 180
	return h.X + step*math.Cos(a), h.Y + step*math.Sin(a)
}

func (h *Hunter) Draw(s *ebiten.Image) {
	assets.Draw(s, fmt.Sprintf("h%d", h.Anim.Frame), h.X, h.Y, 154, 57, h.Rot, 1, 1)
	if h.Anim.Frame == 57 {
		drawFlash(s, h.X, h.Y, h.Rot)
	}
}

// drawFlash усиливает вспышку у дула: в самом кадре 57 она совсем маленькая.
func drawFlash(s *ebiten.Image, x, y, rot float64) {
	sin, cos := math.Sincos(rot * math.Pi / 180)
	at := func(dx, dy float64) (float32, float32) {
		return float32(x + dx*cos - dy*sin), float32(y + dx*sin + dy*cos)
	}
	for i, r := range []float32{10, 7, 5} {
		cx, cy := at(-58-float64(i)*9, -9)
		vector.DrawFilledCircle(s, cx, cy, r, color.RGBA{255, 160, 30, 255}, true)
		vector.DrawFilledCircle(s, cx, cy, r*0.55, color.RGBA{255, 245, 150, 255}, true)
	}
}
