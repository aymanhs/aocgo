package main

import "aymanhs/aocgo/kit"

// state at the start of the player's turn
type state struct{ HP, Mana, Boss, Shield, Poison, Recharge int }

var bossDmg int

// effects ticks the timed effects; returns armor for this turn
func (s *state) effects() (armor int) {
	if s.Shield > 0 {
		armor = 7
		s.Shield--
	}
	if s.Poison > 0 {
		s.Boss -= 3
		s.Poison--
	}
	if s.Recharge > 0 {
		s.Mana += 101
		s.Recharge--
	}
	return
}

func solve(hard bool, hp, mana, boss int) int {
	win := func(s state) bool { return s.Boss <= 0 }
	next := func(s state) []kit.Edge[state] {
		if s.Boss <= 0 {
			return nil
		}
		if hard {
			s.HP--
			if s.HP <= 0 {
				return nil
			}
		}
		s.effects()
		if s.Boss <= 0 {
			return []kit.Edge[state]{{To: s, Cost: 0}}
		}
		var out []kit.Edge[state]
		for sp := 0; sp < 5; sp++ {
			n := s
			cost := []int{53, 73, 113, 173, 229}[sp]
			if n.Mana < cost {
				continue
			}
			n.Mana -= cost
			switch sp {
			case 0:
				n.Boss -= 4
			case 1:
				n.Boss -= 2
				n.HP += 2
			case 2:
				if n.Shield > 0 {
					continue
				}
				n.Shield = 6
			case 3:
				if n.Poison > 0 {
					continue
				}
				n.Poison = 6
			case 4:
				if n.Recharge > 0 {
					continue
				}
				n.Recharge = 5
			}
			if n.Boss > 0 {
				armor := n.effects()
				if n.Boss > 0 {
					n.HP -= max(1, bossDmg-armor)
					if n.HP <= 0 {
						continue
					}
				}
			}
			out = append(out, kit.Edge[state]{To: n, Cost: cost})
		}
		return out
	}
	dist, last, ok := kit.Dijkstra([]state{{HP: hp, Mana: mana, Boss: boss}}, next, win)
	if !ok {
		panic("no win")
	}
	return dist[last]
}

func main() {
	kit.Init()
	defer kit.Done()

	l := kit.Lines()
	boss, dmg := kit.Ints(l[0])[0], kit.Ints(l[1])[0]
	bossDmg = dmg
	kit.P1(solve(false, 50, 500, boss))
	kit.P2(solve(true, 50, 500, boss))
}
