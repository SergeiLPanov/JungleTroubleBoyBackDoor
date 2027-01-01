// Package weapon описывает оружие. Новое оружие = новая переменная Weapon.
package weapon

import "math"

type Weapon struct {
	Name                   string
	Magazine, MaxClips     int
	Cooldown, ReloadTicks  int
	Damage                 int
	Range, Width, Spread   float64 // форма зоны поражения
	ShotSound, ReloadSound string
}

var Shotgun = &Weapon{
	Name: "Shotgun", Magazine: 5, MaxClips: 5,
	Cooldown: 20, ReloadTicks: 15, Damage: 1,
	Range: 90, Width: 16, Spread: 0.17,
	ShotSound: "shot", ReloadSound: "reload",
}

// Hits проверяет, попадает ли выстрел из (x, y) с поворотом rot в точку (tx, ty).
func (w *Weapon) Hits(x, y, rot, tx, ty float64) bool {
	a := (rot - 180) * math.Pi / 180
	dx, dy := tx-x, ty-y
	along := dx*math.Cos(a) + dy*math.Sin(a) - 40
	side := -dx*math.Sin(a) + dy*math.Cos(a) - 12
	return along > -10 && along < w.Range && math.Abs(side) < w.Width+along*w.Spread
}
