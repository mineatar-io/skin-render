package skin

// Pose is how far the head, arms and legs of the player model are turned around their joints. The zero value stands
// the player upright, with their arms and legs straight down.
type Pose struct {
	// Head turns around the neck.
	Head Rotation
	// RightArm turns around the right shoulder.
	RightArm Rotation
	// LeftArm turns around the left shoulder.
	LeftArm Rotation
	// RightLeg turns around the right hip.
	RightLeg Rotation
	// LeftLeg turns around the left hip.
	LeftLeg Rotation
}

// matrices returns the matrix that turns each part of the player model, in the order of Parts. The torso does not
// turn.
func (p Pose) matrices() [partCount]matrix {
	return [partCount]matrix{
		p.Head.matrix(false),
		identity,
		p.RightArm.matrix(false),
		p.LeftArm.matrix(true),
		p.RightLeg.matrix(false),
		p.LeftLeg.matrix(true),
	}
}

// rightAngled returns whether every angle of the pose is a multiple of 90 degrees, which keeps the corners of the
// player model on whole skin pixels.
func (p Pose) rightAngled() bool {
	return p.Head.rightAngled() &&
		p.RightArm.rightAngled() &&
		p.LeftArm.rightAngled() &&
		p.RightLeg.rightAngled() &&
		p.LeftLeg.rightAngled()
}
