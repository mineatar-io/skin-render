package skin

// Rotation is how far a part of the player model is turned around its joint, in degrees. The part is pitched first,
// then yawed, then rolled.
type Rotation struct {
	// Pitch swings the part forward or backward: positive values make the head look up and swing an arm or leg
	// forward, and negative values do the opposite.
	Pitch float64
	// Yaw turns the part around the vertical axis: positive values turn it to the player's left.
	Yaw float64
	// Roll tilts the part to the side: positive values raise an arm or leg out to its side, away from the body, and
	// tilt the head toward the player's left shoulder.
	Roll float64
}

// matrix returns the matrix that turns the part. A part on the left side of the player is rolled the other way, so
// that positive rolls raise the arms and legs of both sides outward.
func (r Rotation) matrix(left bool) matrix {
	roll := -finite(r.Roll)

	if left {
		roll = -roll
	}

	return newRotation(-finite(r.Pitch), finite(r.Yaw), roll)
}

// rightAngled returns whether every angle of the rotation is a multiple of 90 degrees.
func (r Rotation) rightAngled() bool {
	return isRightAngle(finite(r.Pitch)) && isRightAngle(finite(r.Yaw)) && isRightAngle(finite(r.Roll))
}
