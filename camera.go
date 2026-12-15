package skin

import "math"

const (
	// minFaceArea is the area in pixels under which a side seen almost edge-on is not drawn
	minFaceArea float64 = 1e-9
)

// camera projects the player model onto a canvas, looking at it from an angle as if circling around the player.
type camera struct {
	// right and up are the directions of the canvas to the right and up in the space of the player model, and toward
	// is the direction from the target to the camera
	right  vector
	up     vector
	toward vector
	// target is the point the camera looks at, which is drawn at (x, y) on the canvas
	target vector
	x      float64
	y      float64
	// scale is the size of a skin pixel on the canvas at the distance of the target, in pixels
	scale float64
	// distance is how far the camera is from the target, or 0 for an orthographic projection
	distance float64
	// radius is how far the farthest corner of the player model is from the target
	radius float64
}

// newCamera returns a camera looking at the target from the yaw and pitch in degrees, see View, which draws a skin
// pixel at the target as a pixel of the canvas and the target at (0, 0). With a field of view above 0, it is placed
// as close as a sphere of the radius around the target fits in that angle. Otherwise, it has an orthographic
// projection.
func newCamera(yaw, pitch, fieldOfView float64, target vector, radius float64) camera {
	var (
		sinYaw, cosYaw     float64 = sinCos(yaw)
		sinPitch, cosPitch float64 = sinCos(pitch)
		distance           float64 = 0
	)

	if fieldOfView > 0 {
		sinHalf, _ := sinCos(fieldOfView / 2)
		distance = radius / sinHalf
	}

	return camera{
		right:    vector{cosYaw, 0, sinYaw},
		up:       vector{sinYaw * sinPitch, cosPitch, -cosYaw * sinPitch},
		toward:   vector{-sinYaw * cosPitch, sinPitch, cosYaw * cosPitch},
		target:   target,
		scale:    1,
		distance: distance,
		radius:   radius,
	}
}

// Project returns where the point is drawn on the canvas.
func (c *camera) Project(p vector) (float64, float64) {
	var (
		offset vector  = p.Sub(c.target)
		x      float64 = c.right.Dot(offset)
		y      float64 = c.up.Dot(offset)
	)

	if c.distance > 0 {
		factor := c.distance / (c.distance - c.toward.Dot(offset))
		x, y = x*factor, y*factor
	}

	return c.x + x*c.scale, c.y - y*c.scale
}

// Nearness returns how near the point is to the camera, larger values being nearer. It is positive for every point
// of the player model, and changes by about a skin pixel for every skin pixel nearer the point is.
func (c *camera) Nearness(p vector) float64 {
	z := c.toward.Dot(p.Sub(c.target))

	if c.distance > 0 {
		return c.distance * c.distance / (c.distance - z)
	}

	return z + c.radius + 1
}

// Sees returns whether the camera is on the side of the plane through the point that the normal points to.
func (c *camera) Sees(point, normal vector) bool {
	if c.distance > 0 {
		return normal.Dot(c.eye().Sub(point)) > 0
	}

	return normal.Dot(c.toward) > 0
}

// Bounds returns the smallest rectangle of the canvas holding every point.
func (c *camera) Bounds(points []vector) (float64, float64, float64, float64) {
	var (
		left   float64 = math.Inf(1)
		top    float64 = math.Inf(1)
		right  float64 = math.Inf(-1)
		bottom float64 = math.Inf(-1)
	)

	for _, p := range points {
		x, y := c.Project(p)

		left, top = min(left, x), min(top, y)
		right, bottom = max(right, x), max(bottom, y)
	}

	return left, top, right, bottom
}

// Face sets the side up to be drawn onto the canvas, returning false if it is seen edge-on and covers no pixel.
func (c *camera) Face(s side) (face, bool) {
	var (
		corners [4]vector = [4]vector{
			s.corner,
			s.corner.Add(s.across),
			s.corner.Add(s.across).Add(s.down),
			s.corner.Add(s.down),
		}
		points [4][2]float64
		area   float64 = 0
		left   float64 = math.Inf(1)
		top    float64 = math.Inf(1)
		right  float64 = math.Inf(-1)
		bottom float64 = math.Inf(-1)
		f      face    = face{
			texture:  s.texture.Min.Y*textureSize + s.texture.Min.X,
			width:    s.texture.Dx(),
			height:   s.texture.Dy(),
			nearness: c.Nearness(s.corner.Add(s.across.Scale(0.5)).Add(s.down.Scale(0.5))),
		}
	)

	for i, corner := range corners {
		x, y := c.Project(corner)

		points[i] = [2]float64{x, y}
		left, top = min(left, x), min(top, y)
		right, bottom = max(right, x), max(bottom, y)
	}

	// The shoelace formula gives the area the side covers on the canvas
	for i, p := range points {
		next := points[(i+1)%len(points)]
		area += p[0]*next[1] - next[0]*p[1]
	}

	if math.Abs(area)/2 < minFaceArea {
		return f, false
	}

	f.minX, f.minY = int(math.Floor(left)), int(math.Floor(top))
	f.maxX, f.maxY = int(math.Ceil(right)), int(math.Ceil(bottom))

	if c.distance > 0 {
		return f, c.mapPerspective(&f, s)
	}

	c.mapOrthographic(&f, s)

	return f, true
}

// mapOrthographic sets the texture coordinates and depth of the face of the side, projected orthographically.
func (c *camera) mapOrthographic(f *face, s side) {
	var (
		cornerX, cornerY float64 = c.Project(s.corner)
		acrossX          float64 = c.right.Dot(s.across) * c.scale
		acrossY          float64 = -c.up.Dot(s.across) * c.scale
		downX            float64 = c.right.Dot(s.down) * c.scale
		downY            float64 = -c.up.Dot(s.down) * c.scale
		determinant      float64 = acrossX*downY - downX*acrossY
		// along and below are how far a pixel is along the edges across and down, from 0 at the corner to 1 at their
		// other end, found by inverting the projection of the edges
		along plane = plane{X: downY / determinant, Y: -downX / determinant}
		below plane = plane{X: -acrossY / determinant, Y: acrossX / determinant}
		// acrossZ and downZ are how much nearer to the camera the edges end than they start
		acrossZ float64 = c.toward.Dot(s.across)
		downZ   float64 = c.toward.Dot(s.down)
	)

	along.C = -along.X*cornerX - along.Y*cornerY
	below.C = -below.X*cornerX - below.Y*cornerY

	f.u = along.Scale(float64(f.width))
	f.v = below.Scale(float64(f.height))
	f.w = plane{C: 1}
	f.depth = plane{
		X: along.X*acrossZ + below.X*downZ,
		Y: along.Y*acrossZ + below.Y*downZ,
		C: c.Nearness(s.corner) + along.C*acrossZ + below.C*downZ,
	}
}

// mapPerspective sets the texture coordinates and depth of the face of the side, projected with perspective, and
// returns false if the side is seen edge-on.
func (c *camera) mapPerspective(f *face, s side) bool {
	var (
		// corner, across and down are in the coordinates of the camera: along right, up and toward, from the eye
		corner vector  = c.view(s.corner.Sub(c.eye()))
		across vector  = c.view(s.across)
		down   vector  = c.view(s.down)
		normal vector  = across.Cross(down)
		facing float64 = normal.Dot(corner)
		focal  float64 = c.scale * c.distance
		// The ray from the eye through a pixel, scaled to go one skin pixel away from the camera, meets the side where
		// it is along and below the edges by the ratios of these planes to w, by Cramer's rule
		along plane = c.ray(corner.Cross(down), focal).Scale(-1)
		below plane = c.ray(across.Cross(corner), focal).Scale(-1)
		w     plane = c.ray(normal, focal)
	)

	if facing == 0 {
		return false
	}

	// The ray meets the side after facing/w of its length, and the nearness is inversely proportional to it
	f.depth = w.Scale(c.distance * c.distance / facing)

	// Scaling the planes by w at the middle of the side keeps their ratios, and makes w positive and about 1 over it
	middle := w.At(c.Project(s.corner.Add(s.across.Scale(0.5)).Add(s.down.Scale(0.5))))

	if middle == 0 {
		return false
	}

	f.u = along.Scale(float64(f.width) / middle)
	f.v = below.Scale(float64(f.height) / middle)
	f.w = w.Scale(1 / middle)

	return true
}

// eye returns where the camera is, if it has perspective.
func (c *camera) eye() vector {
	return c.target.Add(c.toward.Scale(c.distance))
}

// view returns the vector in the coordinates of the camera, along right, up and toward.
func (c *camera) view(v vector) vector {
	return vector{c.right.Dot(v), c.up.Dot(v), c.toward.Dot(v)}
}

// ray returns the plane of the dot product of the vector, in the coordinates of the camera, with the direction from
// the eye through a pixel, scaled to go one skin pixel away from the camera.
func (c *camera) ray(v vector, focal float64) plane {
	return plane{
		X: v.X / focal,
		Y: -v.Y / focal,
		C: (v.Y*c.y-v.X*c.x)/focal - v.Z,
	}
}
