package game

import "hunter/internal/entity"

type plan struct {
	enemies        []*entity.Kind
	trees, pickups int
}

// planFor задаёт состав уровня. Новые враги и баланс настраиваются здесь.
func planFor(level int) plan {
	var p plan
	for range min(level, 9) {
		p.enemies = append(p.enemies, entity.Runner)
	}
	p.trees = max(4, len(p.enemies)) // каждому врагу своё дерево
	switch {
	case level >= 10:
		p.pickups = 1
	case level >= 5:
		p.pickups = 2
	case level >= 3:
		p.pickups = 1
	}
	return p
}
