package weapon

// Ignore rounding residue when subtracting fixed simulation steps from seconds.
const reloadReadyTolerance = 1e-9

// FiringState belongs to a game session. Its zero value makes all weapons ready.
// Each weapon reloads independently, using active game time rather than wall time.
type FiringState struct {
	reloadRemaining [Count]float64
}

// Update advances every weapon's reload timer by delta seconds.
func (state *FiringState) Update(delta float64) {
	if delta <= 0 {
		return
	}
	for kind, remaining := range state.reloadRemaining {
		remaining = max(0, remaining-delta)
		if remaining < reloadReadyTolerance {
			remaining = 0
		}
		state.reloadRemaining[kind] = remaining
	}
}

// TryFire spends exactly one charge and starts a reload only on success.
// It returns whether the caller should apply the shot's effects and damage.
func (state *FiringState) TryFire(kind Kind, ammo *AmmoStock) bool {
	if kind >= Count || state.reloadRemaining[kind] > 0 {
		return false
	}
	if !ammo.Consume(kind) {
		return false
	}
	state.reloadRemaining[kind] = max(0, kind.Settings().ReloadDuration.Seconds())
	return true
}

func (state *FiringState) ReloadRemaining(kind Kind) float64 {
	if kind >= Count {
		return 0
	}
	return state.reloadRemaining[kind]
}

// ReloadProgress goes from zero just after a shot to one when ready again.
func (state *FiringState) ReloadProgress(kind Kind) float64 {
	if kind >= Count {
		return 0
	}
	duration := kind.Settings().ReloadDuration.Seconds()
	if duration <= 0 {
		return 1
	}
	return max(0, min(1-state.reloadRemaining[kind]/duration, 1))
}
