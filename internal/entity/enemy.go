package entity

import (
	"fmt"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"hunter/internal/assets"
)

// Kind описывает тип врага. Новый враг = новая переменная Kind.
type Kind struct {
	Sprite           string // префикс файлов: n1.png, n2.png...
	AnchorX, AnchorY float64
	Sight            float64 // с какого расстояния замечает
	Speed, MaxSpeed  float64
	Health, Score    int
	Wait, Walk, Die  Clip
	HitSound         string
}

var Runner = &Kind{
	Sprite: "n", AnchorX: 63, AnchorY: 65,
	Sight: 200, Speed: 8, MaxSpeed: 15,
	Health: 1, Score: 10,
	Wait: Clip{33, 43}, Walk: Clip{1, 10}, Die: Clip{16, 30},
	HitSound: "hit",
}

type state int

const (
	waiting state = iota
	walking
	dying
	gone
)

type Enemy struct {
	Kind         *Kind
	X, Y         float64
	homeX, homeY float64
	angle        float64
	health       int
	state        state
	anim         Anim
}

func NewEnemy(k *Kind, x, y float64) *Enemy {
	e := &Enemy{Kind: k, homeX: x, homeY: y, health: k.Health}
	e.Reset()
	return e
}

func (e *Enemy) Alive() bool { return e.state == waiting || e.state == walking }

// Reset возвращает живого врага в укрытие.
func (e *Enemy) Reset() {
	e.X, e.Y, e.state = e.homeX, e.homeY, waiting
	e.anim.Loop(e.Kind.Wait)
}

// Hit наносит урон и возвращает true, если враг убит.
func (e *Enemy) Hit(damage int) bool {
	assets.Play(e.Kind.HitSound)
	if e.health -= damage; e.health > 0 {
		return false
	}
	e.state = dying
	e.anim.Once(e.Kind.Die)
	return true
}

// Animate переключает кадр; вызывается каждый тик.
func (e *Enemy) Animate() {
	if e.state == dying && e.anim.Done() {
		e.state = gone
	}
	e.anim.Step()
}

// Chase двигает врага к цели (tx, ty) и возвращает true, если догнал.
func (e *Enemy) Chase(tx, ty float64, level int, blocked func(x, y float64) bool) bool {
	if !e.Alive() {
		return false
	}
	dx, dy := tx-e.X, ty-e.Y
	if e.state == waiting {
		if math.Hypot(dx, dy) >= e.Kind.Sight {
			return false
		}
		e.state = walking
		e.anim.Loop(e.Kind.Walk)
	}
	speed := math.Min(e.Kind.Speed+float64(level-1), e.Kind.MaxSpeed)
	e.angle = math.Atan2(dx, -dy)
	x, y := e.X+speed*math.Sin(e.angle), e.Y-speed*math.Cos(e.angle)
	// Своё дерево не мешает выбраться из укрытия.
	if !blocked(x, y) || math.Hypot(x-e.homeX, y-e.homeY) < 40 {
		e.X, e.Y = x, y
	}
	if math.Hypot(tx-e.X, ty-e.Y) >= 25 {
		return false
	}
	e.state = gone
	return true
}

func (e *Enemy) Draw(s *ebiten.Image) {
	if e.state != gone {
		assets.Draw(s, fmt.Sprintf("%s%d", e.Kind.Sprite, e.anim.Frame),
			e.X, e.Y, e.Kind.AnchorX, e.Kind.AnchorY, e.angle*180/math.Pi, 1, 1)
	}
}
