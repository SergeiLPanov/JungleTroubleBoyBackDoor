// Package entity содержит охотника и врагов.
package entity

// Clip это диапазон кадров анимации.
type Clip struct{ From, To int }

type Anim struct {
	Frame int
	clip  Clip
	once  bool

	hold, wait int // тиков на кадр и сколько уже прошло
}

func (a *Anim) Loop(c Clip) {
	if a.clip != c || a.once {
		*a = Anim{Frame: c.From, clip: c}
	}
}

func (a *Anim) Once(c Clip) { *a = Anim{Frame: c.From, clip: c, once: true} }

// Slow задерживает каждый кадр на ticks тиков.
func (a *Anim) Slow(ticks int) { a.hold = ticks }

func (a *Anim) Done() bool { return a.Frame == a.clip.To }

func (a *Anim) Step() {
	if a.wait++; a.wait < a.hold {
		return
	}
	a.wait = 0
	switch {
	case a.Frame < a.clip.To:
		a.Frame++
	case !a.once:
		a.Frame = a.clip.From
	}
}
