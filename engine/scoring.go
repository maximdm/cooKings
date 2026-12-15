package engine

// assignRoles draws the chef cards for a service. Rotation is fair: nobody is
// saboteur twice before everyone has been saboteur once.
func (e *Engine) assignRoles() {
	for _, p := range e.players {
		p.Role = RoleKing
	}
	want := SaboteurCount(len(e.players))
	if want > len(e.players) {
		want = len(e.players)
	}
	chosen := map[int]bool{}
	var skipped []int
	for len(chosen) < want {
		if len(e.rotation) == 0 {
			e.rotation = e.rng.Perm(len(e.players))
		}
		id := e.rotation[0]
		e.rotation = e.rotation[1:]
		if chosen[id] {
			skipped = append(skipped, id)
			continue
		}
		chosen[id] = true
	}
	if len(skipped) > 0 {
		e.rotation = append(skipped, e.rotation...)
	}
	for id := range chosen {
		e.players[id].Role = RoleSaboteur
	}
}
