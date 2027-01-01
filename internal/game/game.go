// Package game связывает всё вместе: состояния и правила.
package game

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"hunter/internal/assets"
	"hunter/internal/entity"
	"hunter/internal/weapon"
	"hunter/internal/world"
)

type mode int

const (
	title mode = iota
	playing
	gameOver
)

type Game struct {
	mode                mode
	level, lives, score int

	weapon       *weapon.Weapon
	shots, clips int

	hunter  entity.Hunter
	enemies []*entity.Enemy
	world   *world.Level
	killed  int

	busy, caught, tick int

	panel, total int // открытое окно меню и всего убито врагов
	paused       bool
}

func New() *Game {
	g := &Game{level: 1, lives: 1, weapon: weapon.Shotgun}
	g.shots = g.weapon.Magazine
	g.start(world.Left)
	g.mode = title
	return g
}

func (g *Game) start(entry int) {
	p := planFor(g.level)
	g.world = world.New(entry, p.trees, p.pickups)
	g.enemies = nil
	for i, k := range p.enemies {
		s := g.world.Spawns[i]
		g.enemies = append(g.enemies, entity.NewEnemy(k, s.X, s.Y))
	}
	g.hunter = entity.Hunter{}
	g.hunter.X, g.hunter.Y, g.hunter.Rot = g.world.Start()
	g.hunter.Anim.Loop(entity.Stand)
	g.killed, g.busy, g.caught, g.mode = 0, 0, 0, playing
}

func (g *Game) Update() error {
	enter := inpututil.IsKeyJustPressed(ebiten.KeyEnter)
	if g.mode == playing {
		assets.Loop("ambient")
		switch {
		case g.paused:
			g.updatePause()
		case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
			g.paused = true
		default:
			g.updatePlay(enter)
		}
		return nil
	}
	assets.Loop("music")
	g.tick++
	switch g.mode {
	case title:
		g.updateTitle(enter)
	case gameOver:
		switch {
		case g.tick < 20: // короткая пауза, чтобы не пропустить окно случайно
		case enter:
			*g = *New()
			g.mode = playing
		case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
			*g = *New()
		}
	}
	return nil
}

func (g *Game) Draw(s *ebiten.Image) {
	if g.mode == title {
		drawTitle(s)
		g.drawMenu(s)
		return
	}
	g.world.DrawGround(s)
	for _, e := range g.enemies {
		e.Draw(s)
	}
	g.drawHunter(s) // охотник или ваши кадры поимки
	g.world.DrawCover(s)
	g.drawHUD(s)
	if g.paused {
		g.drawPause(s)
	}
	if g.mode == gameOver {
		g.drawGameOver(s)
	}
}

func (g *Game) Layout(int, int) (int, int) { return world.W, world.H }
