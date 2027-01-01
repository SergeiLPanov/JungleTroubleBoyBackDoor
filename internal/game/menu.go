package game

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"hunter/internal/assets"
	"hunter/internal/world"
)

// Какое окно открыто поверх стартового экрана.
const (
	noPanel = iota
	helpPanel
	settingsPanel
)

var bestScore int // лучший счёт, хранится до закрытия игры

var (
	helpButton     = image.Rect(485, 562, 625, 594)
	settingsButton = image.Rect(640, 562, 780, 594)
)

func clicked() (image.Point, bool) {
	x, y := ebiten.CursorPosition()
	return image.Pt(x, y), inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
}

// updateTitle обрабатывает стартовый экран, подсказки и настройки.
func (g *Game) updateTitle(enter bool) {
	p, click := clicked()
	back := enter || inpututil.IsKeyJustPressed(ebiten.KeyEscape)
	switch g.panel {
	case noPanel:
		switch {
		case inpututil.IsKeyJustPressed(ebiten.KeyH) || click && p.In(helpButton):
			g.panel = helpPanel
		case inpututil.IsKeyJustPressed(ebiten.KeyS) || click && p.In(settingsButton):
			g.panel = settingsPanel
		case enter:
			g.mode = playing
		}
	case helpPanel:
		if back || click {
			g.panel = noPanel
		}
	case settingsPanel:
		if back {
			g.panel = noPanel
		}
		updateSettings(p, click)
	}
}

// updateSettings переключает настройки цифрой или щелчком по строке.
func updateSettings(p image.Point, click bool) {
	row := func(i int, key ebiten.Key) bool {
		top := 105 + 100 + i*60 // 105 — верх окна
		return inpututil.IsKeyJustPressed(key) || click && p.In(image.Rect(140, top, 660, top+40))
	}
	if row(0, ebiten.KeyDigit1) {
		assets.ToggleMusic()
	}
	if row(1, ebiten.KeyDigit2) {
		assets.SoundOn = !assets.SoundOn
	}
	if row(2, ebiten.KeyDigit3) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	}
}

// updatePause обрабатывает паузу и настройки, открытые из неё.
func (g *Game) updatePause() {
	p, click := clicked()
	esc := inpututil.IsKeyJustPressed(ebiten.KeyEscape)
	if g.panel == settingsPanel {
		if esc || inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
			g.panel = noPanel // назад в паузу
			return
		}
		updateSettings(p, click)
		return
	}
	button := func(i int) bool {
		top := 150 + 90 + i*60 // 150 — верх окна паузы
		return click && p.In(image.Rect(250, top, 550, top+45))
	}
	switch {
	case esc || button(0):
		g.paused = false
	case inpututil.IsKeyJustPressed(ebiten.KeyS) || button(1):
		g.panel = settingsPanel
	case inpututil.IsKeyJustPressed(ebiten.KeyM) || button(2):
		*g = *New()
	}
}

func drawSettings(s *ebiten.Image) {
	drawImage(s, "panel_settings", 140, 105)
	for i, on := range []bool{assets.MusicOn, assets.SoundOn, ebiten.IsFullscreen()} {
		name := "val_off"
		if on {
			name = "val_on"
		}
		drawImage(s, name, 520, float64(210+i*60))
	}
}

func (g *Game) drawPause(s *ebiten.Image) {
	dim(s)
	if g.panel == settingsPanel {
		drawSettings(s)
		return
	}
	drawImage(s, "panel_pause", 190, 150)
}

// drawImage ставит картинку левым верхним углом в точку (x, y).
func drawImage(s *ebiten.Image, name string, x, y float64) {
	assets.Draw(s, name, x, y, 0, 0, 0, 1, 1)
}

func dim(s *ebiten.Image) { vector.DrawFilledRect(s, 0, 0, world.W, world.H, shade, false) }

func (g *Game) drawMenu(s *ebiten.Image) {
	drawImage(s, "btn_help", float64(helpButton.Min.X), float64(helpButton.Min.Y))
	drawImage(s, "btn_settings", float64(settingsButton.Min.X), float64(settingsButton.Min.Y))
	switch g.panel {
	case helpPanel:
		dim(s)
		drawImage(s, "panel_help", 140, 105)
	case settingsPanel:
		dim(s)
		drawSettings(s)
	}
}

// drawGameOver рисует окно с результатами.
func (g *Game) drawGameOver(s *ebiten.Image) {
	dim(s)
	drawImage(s, "panel_result", 190, 130)
	for i, n := range []int{g.score, g.level, g.total, bestScore} {
		drawNumber(s, n, 490, float64(224+i*40))
	}
}
