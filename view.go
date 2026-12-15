package skin

const (
	// IsometricPitch is the pitch of an isometric view in degrees, which foreshortens the width, height and depth of
	// the player model equally.
	IsometricPitch float64 = 35.264389682754654
	// maxFieldOfView is the widest field of view of a camera, in degrees
	maxFieldOfView float64 = 150
)

var (
	// FaceView is the face of the player, flat.
	FaceView View = View{Parts: Head, Flat: true}
	// HeadView is the head of the player, seen isometrically from above, in front of and to the right of them.
	HeadView View = View{Parts: Head, Yaw: 45, Pitch: IsometricPitch}
	// BodyView is the whole player, seen isometrically from above, in front of and to the right of them.
	BodyView View = View{Yaw: 45, Pitch: IsometricPitch}
	// FrontBodyView is the front of the whole player, flat.
	FrontBodyView View = View{Flat: true}
	// BackBodyView is the back of the whole player, flat.
	BackBodyView View = View{Yaw: 180, Flat: true}
	// LeftBodyView is the left side of the whole player, flat.
	LeftBodyView View = View{Yaw: 270, Flat: true}
	// RightBodyView is the right side of the whole player, flat.
	RightBodyView View = View{Yaw: 90, Flat: true}
)

// View is which parts of the player model a render shows, and how they are seen. The image is sized to fit them.
type View struct {
	// Parts are the parts of the player model drawn. Zero draws every part.
	Parts Parts
	// Yaw is the horizontal angle the player is seen from in degrees: 0 looks at their front, 90 at their right side,
	// 180 at their back and 270 at their left side.
	Yaw float64
	// Pitch is the vertical angle the player is seen from in degrees: positive values look down at them, up to 90
	// looking straight down, and negative values look up at them.
	Pitch float64
	// FieldOfView is the angle a camera close to the player sees in degrees, which draws the parts nearer to it larger
	// than those farther away. The camera is placed as close as the parts drawn still fit in that angle, and the scale
	// of the render is the size of a skin pixel at the middle of the player. Zero draws an orthographic projection,
	// in which every part keeps its size wherever it is, as if seen from far away. Angles above 150 are treated as
	// 150.
	FieldOfView float64
	// Flat draws the overlay on the base layer instead of floating above it, and sizes the image to fit the player
	// seen from any side, so that renders of the front, back and sides have the same size. Seen without perspective
	// and with a Yaw and Pitch that are multiples of 90, the render is a flat image of a side of the player.
	Flat bool
}
