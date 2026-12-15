package skin

import "cmp"

// face is a side of the player model set up to be drawn onto a canvas: the pixels it covers, and the texel of the
// skin's texture at each of them.
type face struct {
	// texture is the index in the skin's texture of the texel at the top left of the side, and width and height are
	// the size of the side's texture in texels
	texture int
	width   int
	height  int
	// minX, minY, maxX and maxY bound the pixels of the canvas the side covers, the maximums being exclusive
	minX int
	minY int
	maxX int
	maxY int
	// u, v and w locate the center of a pixel in the side's texture, in texels, as (u/w, v/w). w is 1 without
	// perspective.
	u plane
	v plane
	w plane
	// depth is how near the side is to the camera at the center of a pixel, see camera.Nearness()
	depth plane
	// nearness is how near the center of the side is to the camera, which orders the faces drawn
	nearness float64
	// brightness is how bright the side is drawn, out of 256
	brightness uint32
	// part is the index of the part of the player model the side belongs to, in the order of Parts, and layer the
	// layer of the skin
	part  int
	layer layer
}

// compareFaces orders the faces to draw. The base layer is drawn first, nearest first, so that the depth test skips
// the pixels of faces it hides. Both sides of the overlay are drawn after it, farthest first, so that its translucent
// pixels blend with what is behind them.
func compareFaces(a, b face) int {
	var (
		aBase bool = a.layer == baseLayer
		bBase bool = b.layer == baseLayer
	)

	switch {
	case aBase && !bBase:
		return -1
	case !aBase && bBase:
		return 1
	case aBase:
		return cmp.Compare(b.nearness, a.nearness)
	default:
		return cmp.Compare(a.nearness, b.nearness)
	}
}
