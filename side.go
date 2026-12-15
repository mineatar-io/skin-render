package skin

import "image"

// side is a side of a cuboid of the player model, with the region of the skin's texture drawn on it.
type side struct {
	// corner is the corner of the side at the top left of its texture, across the edge along the top of the texture
	// and down the edge along its left
	corner vector
	across vector
	down   vector
	// normal is the direction the side faces, out of the cuboid
	normal vector
	// texture is the region of the skin's texture drawn on the side
	texture image.Rectangle
}

// cuboidSides returns the sides of the cuboid from low to high, in the order top, bottom, right, front, left and back,
// with the textures the game lays out from origin for a cuboid of the width, height and depth in texels. Every texture
// is seen from outside the cuboid with the top of the player up, and the top and bottom with the back of the player
// up.
func cuboidSides(low, high vector, origin image.Point, width, height, depth int) [6]side {
	var (
		size vector = high.Sub(low)
		u    int    = origin.X
		v    int    = origin.Y
	)

	return [6]side{
		{
			corner:  vector{low.X, high.Y, low.Z},
			across:  vector{size.X, 0, 0},
			down:    vector{0, 0, size.Z},
			normal:  vector{0, 1, 0},
			texture: image.Rect(u+depth, v, u+depth+width, v+depth),
		},
		{
			corner:  vector{low.X, low.Y, low.Z},
			across:  vector{size.X, 0, 0},
			down:    vector{0, 0, size.Z},
			normal:  vector{0, -1, 0},
			texture: image.Rect(u+depth+width, v, u+depth+2*width, v+depth),
		},
		{
			corner:  vector{low.X, high.Y, low.Z},
			across:  vector{0, 0, size.Z},
			down:    vector{0, -size.Y, 0},
			normal:  vector{-1, 0, 0},
			texture: image.Rect(u, v+depth, u+depth, v+depth+height),
		},
		{
			corner:  vector{low.X, high.Y, high.Z},
			across:  vector{size.X, 0, 0},
			down:    vector{0, -size.Y, 0},
			normal:  vector{0, 0, 1},
			texture: image.Rect(u+depth, v+depth, u+depth+width, v+depth+height),
		},
		{
			corner:  vector{high.X, high.Y, high.Z},
			across:  vector{0, 0, -size.Z},
			down:    vector{0, -size.Y, 0},
			normal:  vector{1, 0, 0},
			texture: image.Rect(u+depth+width, v+depth, u+2*depth+width, v+depth+height),
		},
		{
			corner:  vector{high.X, high.Y, low.Z},
			across:  vector{-size.X, 0, 0},
			down:    vector{0, -size.Y, 0},
			normal:  vector{0, 0, -1},
			texture: image.Rect(u+2*depth+width, v+depth, u+2*depth+2*width, v+depth+height),
		},
	}
}

// Turned returns the side turned by the matrix around the joint.
func (s side) Turned(rotation matrix, joint vector) side {
	s.corner = joint.Add(rotation.Apply(s.corner.Sub(joint)))
	s.across = rotation.Apply(s.across)
	s.down = rotation.Apply(s.down)
	s.normal = rotation.Apply(s.normal)

	return s
}
