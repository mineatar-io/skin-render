package skin

import "image"

// cuboid is an axis-aligned box of the player model, such as the head or an arm, spanning from its Min corner to
// its Max corner.
type cuboid struct {
	Min vector3
	Max vector3
}

// cuboidTextures holds the texture of each side of a cuboid, oriented as laid out in the skin. A side with a nil
// texture is not drawn.
type cuboidTextures struct {
	Front  *image.NRGBA
	Back   *image.NRGBA
	Right  *image.NRGBA
	Left   *image.NRGBA
	Top    *image.NRGBA
	Bottom *image.NRGBA
}

// Inflate returns the cuboid grown by the amount on every side, which is how Minecraft sizes the overlay layer of
// a part around its base layer.
func (c cuboid) Inflate(amount float64) cuboid {
	return cuboid{
		Min: vector3{c.Min.X - amount, c.Min.Y - amount, c.Min.Z - amount},
		Max: vector3{c.Max.X + amount, c.Max.Y + amount, c.Max.Z + amount},
	}
}
