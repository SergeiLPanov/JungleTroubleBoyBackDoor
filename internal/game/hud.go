package game

import (
	"image/color"
	"math"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"hunter/internal/assets"
)

var (
	hudNumber = ebiten.NewImage(64, 16)
	brass     = color.RGBA{240, 200, 80, 255}
	red       = color.RGBA{215, 60, 45, 255}
	empty     = color.RGBA{90, 90, 90, 255}
)

// drawNumber пишет число крупно: цифры понятны на любом языке.
func drawNumber(s *ebiten.Image, n int, x float64, y ...float64) {
	top := 3.0
	if len(y) > 0 {
		top = y[0]
	}
	hudNumber.Clear()
	ebitenutil.DebugPrint(hudNumber, strconv.Itoa(n))
	// Сначала чёрная тень, потом сама цифра: так её видно на светлой траве.
	for _, d := range []float64{2, 0} {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(2, 2)
		op.GeoM.Translate(x+d, top+d)
		if d > 0 {
			op.ColorScale.Scale(0, 0, 0, 1)
		}
		s.DrawImage(hudNumber, op)
	}
}

// drawStar рисует значок очков.
func drawStar(s *ebiten.Image, x, y, r float64) {
	point := func(i int) (float32, float32) {
		a := -math.Pi/2 + float64(i)*4*math.Pi/5
		return float32(x + r*math.Cos(a)), float32(y + r*math.Sin(a))
	}
	for i := range 5 {
		x1, y1 := point(i)
		x2, y2 := point(i + 1)
		vector.StrokeLine(s, x1, y1, x2, y2, 3, brass, true)
	}
}

// drawHUD рисует верхнюю панель: жизни, враги, обоймы, патроны, очки.
func (g *Game) drawHUD(s *ebiten.Image) {
	for i := range g.lives {
		assets.Draw(s, "s149", float64(5+i*34), 3, 0, 0, 0, .8, .8)
	}

	// Враги: голова противника и сколько их осталось.
	alive := 0
	for _, e := range g.enemies {
		if e.Alive() {
			alive++
		}
	}
	vector.DrawFilledCircle(s, 225, 19, 16, color.RGBA{200, 215, 180, 255}, true)
	assets.Draw(s, "n1", 225, 19, 63, 65, 0, .9, .9)
	drawNumber(s, alive, 248)

	// Обоймы: та же коробка, что лежит на поле.
	assets.Draw(s, "s98", 325, 19, 20, 14, 0, 1, 1)
	drawNumber(s, g.clips, 350)

	// Патроны: по картинке на выстрел, израсходованные серые.
	for i := range g.weapon.Magazine { // по одной на каждое место в ружье
		name := "bullet"  // заряженный патрон
		if i >= g.shots { // этот уже израсходован
			name = "bullet_empty" // серая картинка
		} // конец проверки
		assets.Draw(s, name, float64(429+i*15), 4, 0, 0, 0, 1, 1) // рисуем патрон
	} // конец цикла

	drawStar(s, 565, 20, 13)
	drawNumber(s, g.score, 588)
}
