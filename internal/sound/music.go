package sound

// UpdateMusic keeps the same background loop through menus and game sessions.
// Muting and losing focus pause it; returning resumes from its current position.
func (effects *Effects) UpdateMusic(focused bool, delta float64) {
	if !effects.enabled || effects.musicGain == 0 || !focused {
		effects.music.pause()
		return
	}
	effects.music.update(true, delta)
}
