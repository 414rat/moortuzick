//go:build !js

// Package platform contains the small differences between desktop and web builds.
package platform

const Browser = false

// FrameReady notifies a web loader once the game has rendered its first frame.
func FrameReady() {}
