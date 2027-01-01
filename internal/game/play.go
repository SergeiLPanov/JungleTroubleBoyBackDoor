package game

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"hunter/internal/assets"
	"hunter/internal/entity"
	"hunter/internal/world"
)

func (g *Game) updatePlay(enter bool) {
	g.tick++
	g.hunter.Anim.Step()
	for _, e := range g.enemies {
		e.Animate()
	}
	if g.caught > 0 {
		if g.caught--; g.caught == 0 {
			g.loseLife()
		} else if g.caught == caughtTicks-cloudTicks { // облако закончилось
			g.hunter.Anim.Loop(entity.Stand) // дальше идут кадры из папки caught
		}
		return
	}
	switch {
	case g.busy > 0:
		if g.busy--; g.busy == 0 {
			g.hunter.Anim.Loop(entity.Stand)
		}
	case inpututil.IsKeyJustPressed(ebiten.KeySpace):
		g.fire()
	case g.clips > 0 && (enter || inpututil.IsKeyJustPressed(ebiten.KeyControl)):
		g.reload()
	}
	if g.tick%3 != 0 || g.busy == 0 && g.move() {
		return
	}
	for _, e := range g.enemies {
		if e.Chase(g.hunter.X, g.hunter.Y, g.level, g.world.Blocked) {
			g.caught = caughtTicks
			g.hunter.Anim.Loop(entity.Cloud)
			g.hunter.Anim.Slow(2) // облако пыли
			assets.Play("caught")
			return
		}
	}
}

func (g *Game) fire() {
	if g.shots == 0 {
		g.busy = 6
		g.hunter.Anim.Once(entity.Empty)
		assets.Play("empty")
		return
	}
	g.shots--
	g.busy = g.weapon.Cooldown
	g.hunter.Anim.Once(entity.Fire)
	g.hunter.Anim.Slow(3)
	assets.Play(g.weapon.ShotSound)
	h := g.hunter
	for _, e := range g.enemies {
		if e.Alive() && g.weapon.Hits(h.X, h.Y, h.Rot, e.X, e.Y) && e.Hit(g.weapon.Damage) {
			g.killed++
			g.total++
			g.score += e.Kind.Score
		}
	}
}

func (g *Game) reload() {
	g.clips--
	g.shots, g.busy = g.weapon.Magazine, g.weapon.ReloadTicks
	g.hunter.Anim.Once(entity.Reload)
	g.hunter.Anim.Slow(3)
	assets.Play(g.weapon.ReloadSound)
}

// move возвращает true, если охотник ушёл на следующий уровень.
func (g *Game) move() bool {
	h := &g.hunter
	if ebiten.IsKeyPressed(ebiten.KeyLeft) {
		h.Rot -= 15
	}
	if ebiten.IsKeyPressed(ebiten.KeyRight) {
		h.Rot += 15
	}
	step := 0.0
	if ebiten.IsKeyPressed(ebiten.KeyUp) {
		step = 10
	} else if ebiten.IsKeyPressed(ebiten.KeyDown) {
		step = -10
	}
	if step == 0 {
		if ebiten.IsKeyPressed(ebiten.KeyLeft) || ebiten.IsKeyPressed(ebiten.KeyRight) {
			h.Anim.Loop(entity.Turn)
		} else {
			h.Anim.Loop(entity.Stand)
		}
		return false
	}
	h.Anim.Loop(entity.Walk)
	oldX, oldY := h.X, h.Y
	x, y := h.Ahead(step)
	side := -1
	switch {
	case y < 0:
		side = world.Up
	case x >= world.W:
		side = world.Right
	case y >= world.H:
		side = world.Down
	case x < 0:
		side = world.Left
	}
	if side >= 0 {
		if side == g.world.Entry {
			return false
		}
		g.finishLevel((side + 2) % 4)
		return true
	}
	if g.world.Open(x, y) && !g.world.Blocked(x, y) {
		h.X, h.Y = x, y
	}
	// Шаг звучит только когда охотник действительно сдвинулся.
	if (h.X != oldX || h.Y != oldY) && g.tick%9 == 0 {
		assets.Play("step")
	}
	if g.clips < g.weapon.MaxClips && g.world.Pickup(h.X, h.Y) {
		g.clips++
		assets.Play("pickup")
	}
	return false
}

func (g *Game) finishLevel(entry int) {
	all := g.killed == len(g.enemies)
	if all {
		g.score += 100 * (g.level + 1)
	}
	if all && g.lives < 5 && g.level < 15 {
		g.lives++
	}
	g.level++
	g.start(entry) // следующий уровень начинается сразу
}

func (g *Game) loseLife() {
	if g.lives <= 1 {
		g.mode, g.tick = gameOver, 0
		bestScore = max(bestScore, g.score)
		assets.Play("gameover")
		return
	}
	g.lives--
	g.hunter.Anim.Loop(entity.Stand)
	for _, e := range g.enemies {
		if e.Alive() {
			e.Reset()
		}
	}
}
