package game

import (
	"github.com/hajimehoshi/ebiten/v2"

	"hunter/internal/assets"
	"hunter/internal/world"
)

// drawTitle рисует стартовый экран; весь текст уже есть на картинке. Фон меняется заменой title.png.
func drawTitle(s *ebiten.Image) {
	// Картинка заполняет экран без искажений, лишнее по бокам обрезается.
	b := assets.Image("title").Bounds()
	k := max(float64(world.W)/float64(b.Dx()), float64(world.H)/float64(b.Dy()))
	assets.Draw(s, "title", world.W/2, world.H/2, float64(b.Dx())/2, float64(b.Dy())/2, 0, k, k)
}
