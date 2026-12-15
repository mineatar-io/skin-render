package skin

import "image"

const (
	// headInflation is how far the overlay of the head floats above it on every side, in skin pixels
	headInflation float64 = 0.5
	// bodyInflation is how far the overlay of the torso, arms and legs floats above them on every side, in skin pixels
	bodyInflation float64 = 0.25
)

var (
	// regularModel and slimModel are the parts of the player models with arms 4 and 3 skin pixels wide
	regularModel [partCount]part = playerModel(false)
	slimModel    [partCount]part = playerModel(true)
)

// part is a part of the player model: a cuboid of the base layer, with the overlay floating around it, that turns
// around a joint.
type part struct {
	// low and high are opposite corners of the cuboid of the base layer, with the player standing upright
	low  vector
	high vector
	// joint is the point the part turns around
	joint vector
	// base and overlay are where the textures of the sides of the base layer and of the overlay start in the skin
	base    image.Point
	overlay image.Point
	// inflation is how far the overlay floats above the base layer on every side, in skin pixels
	inflation float64
}

// playerModel returns the parts of the player model in the order of Parts, laid out as in the game with the player
// standing on Y = 0. The arms are 3 skin pixels wide on the slim model and 4 on the regular one. The game places the
// legs 0.1 skin pixels closer together than they are here, where they line up with the torso.
func playerModel(slim bool) [partCount]part {
	armWidth := 4.0

	if slim {
		armWidth = 3
	}

	return [partCount]part{
		{
			low:       vector{-4, 24, -4},
			high:      vector{4, 32, 4},
			joint:     vector{0, 24, 0},
			base:      image.Pt(0, 0),
			overlay:   image.Pt(32, 0),
			inflation: headInflation,
		},
		{
			low:       vector{-4, 12, -2},
			high:      vector{4, 24, 2},
			base:      image.Pt(16, 16),
			overlay:   image.Pt(16, 32),
			inflation: bodyInflation,
		},
		{
			low:       vector{-4 - armWidth, 12, -2},
			high:      vector{-4, 24, 2},
			joint:     vector{-5, 22, 0},
			base:      image.Pt(40, 16),
			overlay:   image.Pt(40, 32),
			inflation: bodyInflation,
		},
		{
			low:       vector{4, 12, -2},
			high:      vector{4 + armWidth, 24, 2},
			joint:     vector{5, 22, 0},
			base:      image.Pt(32, 48),
			overlay:   image.Pt(48, 48),
			inflation: bodyInflation,
		},
		{
			low:       vector{-4, 0, -2},
			high:      vector{0, 12, 2},
			joint:     vector{-2, 12, 0},
			base:      image.Pt(0, 16),
			overlay:   image.Pt(0, 32),
			inflation: bodyInflation,
		},
		{
			low:       vector{0, 0, -2},
			high:      vector{4, 12, 2},
			joint:     vector{2, 12, 0},
			base:      image.Pt(16, 48),
			overlay:   image.Pt(0, 48),
			inflation: bodyInflation,
		},
	}
}

// model returns the parts of the slim or regular player model.
func model(slim bool) *[partCount]part {
	if slim {
		return &slimModel
	}

	return &regularModel
}

// Sides returns the sides of the base layer of the part, or of its overlay floating inflation skin pixels above it.
func (p part) Sides(overlay bool, inflation float64) [6]side {
	var (
		width  int         = int(p.high.X - p.low.X)
		height int         = int(p.high.Y - p.low.Y)
		depth  int         = int(p.high.Z - p.low.Z)
		origin image.Point = p.base
		grow   vector      = vector{inflation, inflation, inflation}
	)

	if overlay {
		origin = p.overlay
	}

	return cuboidSides(p.low.Sub(grow), p.high.Add(grow), origin, width, height, depth)
}
