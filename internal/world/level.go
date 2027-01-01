// Package world строит и рисует карту.
package world

import (
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"

	"hunter/internal/assets"
)

const (
	W, H       = 800, 600
	cols, rows = 20, 15
)

// Стороны света по часовой стрелке.
const (
	Up = iota
	Right
	Down
	Left
)

// variants: варианты фона для каждого сочетания проходов.
var variants = [4][]string{{"s61", "s71"}, {"s63", "s72"}, {"s67", "s69"}, {"s65", "s68", "s70"}}

type Point struct{ X, Y float64 }

type prop struct {
	sprite string
	Point
	r float64
}

type Level struct {
	Entry   int
	tiles   [4]string // фон четвертей
	exits   [4]bool
	props   []prop
	pickups []Point
	Spawns  []Point // укрытия для врагов: под деревьями
}

func New(entry, trees, pickups int) *Level {
	l := &Level{Entry: entry}
	for i := range l.exits {
		l.exits[i] = i != entry && rand.Intn(2) == 0
	}
	if l.exits == [4]bool{} {
		l.exits[(entry+2)%4] = true
	}
	for q := range l.tiles {
		vert, hor := Up, Left
		if q%2 == 1 {
			hor = Right
		}
		if q >= 2 {
			vert = Down
		}
		kind := 0 // 1: проход по вертикали, 2: по горизонтали, 3: оба
		if l.side(vert) {
			kind++
		}
		if l.side(hor) {
			kind += 2
		}
		l.tiles[q] = variants[kind][rand.Intn(len(variants[kind]))]
	}
	var free []Point
	for x := 2; x < cols-2; x++ {
		for y := 2; y < rows-2; y++ {
			if (x < 8 || x > 11) && (y < 6 || y > 8) {
				free = append(free, Point{(float64(x) + .5) * W / cols, (float64(y) + .5) * H / rows})
			}
		}
	}
	// Что поставить: сначала кусты, потом два камня или пучка травы, потом обоймы.
	var sprites []string
	for i := range trees + 2 + pickups {
		switch {
		case i >= trees+2:
			sprites = append(sprites, "s98")
		case i >= trees:
			sprites = append(sprites, []string{"s76", "s78"}[rand.Intn(2)])
		case trees > 4: // кустов много: крупные не поместятся
			sprites = append(sprites, "s138")
		default:
			sprites = append(sprites, []string{"s138", "s140"}[rand.Intn(2)])
		}
	}
	for i, p := range place(sprites, free) {
		switch {
		case i < trees:
			l.props = append(l.props, prop{sprites[i], p, 27})
			l.Spawns = append(l.Spawns, p)
		case i < trees+2:
			l.props = append(l.props, prop{sprites[i], p, 16})
		default:
			l.pickups = append(l.pickups, p)
		}
	}
	return l
}

// size: сколько места вокруг своего центра занимает картинка.
var size = map[string]float64{"s138": 55, "s140": 78, "s76": 24, "s78": 30, "s98": 20}

// place подбирает каждой картинке точку так, чтобы они не накладывались.
// Если за много попыток всё не поместилось, допустимый зазор чуть уменьшается.
func place(sprites []string, free []Point) []Point {
	for try, k := 0, 1.0; ; try++ {
		if try > 0 && try%200 == 0 {
			k *= .95
		}
		rand.Shuffle(len(free), func(i, j int) { free[i], free[j] = free[j], free[i] })
		var got []Point
		for _, p := range free {
			if len(got) == len(sprites) {
				break
			}
			r, fits := size[sprites[len(got)]], true
			for i, q := range got {
				if math.Hypot(p.X-q.X, p.Y-q.Y) < k*(r+size[sprites[i]]) {
					fits = false
					break
				}
			}
			if fits {
				got = append(got, p)
			}
		}
		if len(got) == len(sprites) {
			return got
		}
	}
}

// Start возвращает позицию и поворот охотника у входа.
func (l *Level) Start() (x, y, rot float64) {
	s := [4][3]float64{{W / 2, 10, 270}, {W - 10, H / 2, 0}, {W / 2, H - 10, 90}, {10, H / 2, 180}}[l.Entry]
	return s[0], s[1], s[2]
}

func (l *Level) Blocked(x, y float64) bool {
	for _, p := range l.props {
		if math.Hypot(x-p.X, y-p.Y) < p.r {
			return true
		}
	}
	return false
}

func (l *Level) side(s int) bool { return l.exits[s] || l.Entry == s }

// Open сообщает, можно ли стоять в точке: края закрыты, кроме проходов.
func (l *Level) Open(x, y float64) bool {
	const mx, my = 56, 62 // ширина зарослей по краям
	midX, midY := math.Abs(x-W/2) < 62, math.Abs(y-H/2) < 70
	return (y >= my || midX && l.side(Up)) && (x <= W-mx || midY && l.side(Right)) &&
		(y <= H-my || midX && l.side(Down)) && (x >= mx || midY && l.side(Left))
}

// Pickup забирает патроны рядом с точкой.
func (l *Level) Pickup(x, y float64) bool {
	for i, p := range l.pickups {
		if math.Hypot(x-p.X, y-p.Y) < 20 {
			l.pickups = append(l.pickups[:i], l.pickups[i+1:]...)
			return true
		}
	}
	return false
}

// DrawGround рисует фон и предметы на земле.
func (l *Level) DrawGround(s *ebiten.Image) {
	for q := 0; q < 4; q++ {
		sx, sy, x, y := 1.0, 1.0, 0.0, 0.0
		if q%2 == 1 {
			sx, x = -1, W
		}
		if q >= 2 {
			sy, y = -1, H
		}
		// Четверть 320x215 растягивается до четверти экрана.
		assets.Draw(s, l.tiles[q], x, y, 0, 0, 0, sx*W/640, sy*H/430)
	}
	for _, p := range l.pickups {
		assets.Draw(s, "s98", p.X, p.Y, 20, 14, 0, 1, 1)
	}
}

// DrawCover рисует то, что закрывает персонажей: деревья и камни.
func (l *Level) DrawCover(s *ebiten.Image) {
	for _, p := range l.props {
		b := assets.Image(p.sprite).Bounds()
		assets.Draw(s, p.sprite, p.X, p.Y, float64(b.Dx())/2, float64(b.Dy())/2, 0, 1, 1)
	}
}
