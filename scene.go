package skin

import (
	"math"
	"slices"
)

const (
	// sizeTolerance is how far in pixels the frame of a render may reach past a whole number of pixels without
	// growing the image by a pixel, which keeps rounding errors from adding an empty row or column
	sizeTolerance float64 = 1e-6
)

// scene is the player model posed and framed for a view: the parts drawn, how they are turned, and the camera looking
// at them.
type scene struct {
	// parts are the parts drawn, and overlay are those whose overlay is drawn
	parts   Parts
	overlay Parts
	// flat is whether the overlay lies on the base layer instead of floating above it
	flat bool
	// rotations turn the parts around their joints, in the order of Parts
	rotations [partCount]matrix
	// camera looks at the player model, drawing it at a scale of 1 with the target at (0, 0)
	camera camera
	// left, top, right and bottom bound the frame of the render on the canvas of the camera
	left   float64
	top    float64
	right  float64
	bottom float64
	// shading darkens the sides facing away from the light, see Options
	shading float64
	// aligned is whether every corner of the frame and of the sides drawn lies on a whole pixel at a scale of 1, so
	// that a render at a whole scale is the render at a scale of 1 with every pixel enlarged
	aligned bool
}

// newScene returns the scene of the view drawn with the options.
func newScene(view View, opts Options) scene {
	var (
		parts       Parts   = view.Parts & AllParts
		yaw         float64 = finite(view.Yaw)
		pitch       float64 = finite(view.Pitch)
		fieldOfView float64 = min(max(finite(view.FieldOfView), 0), maxFieldOfView)
		buffer      [partCount * 8]vector
	)

	if parts == 0 {
		parts = AllParts
	}

	sc := scene{
		parts:     parts,
		overlay:   parts &^ opts.HideOverlay,
		flat:      view.Flat,
		rotations: opts.Pose.matrices(),
		shading:   min(max(finite(opts.Shading), 0), 1),
		aligned:   view.Flat && fieldOfView == 0 && isRightAngle(yaw) && isRightAngle(pitch) && opts.Pose.rightAngled(),
	}

	corners := sc.frameCorners(buffer[:0])
	target, radius := boundingSphere(corners)

	sc.camera = newCamera(yaw, pitch, fieldOfView, target, radius)
	sc.left, sc.top, sc.right, sc.bottom = sc.camera.Bounds(corners)

	// A flat view also fits the player seen from 90 degrees around, so that the flat renders of the front, back and
	// sides of the player all have the same size
	if sc.flat {
		around := newCamera(yaw+90, pitch, fieldOfView, target, radius)
		left, top, right, bottom := around.Bounds(corners)

		sc.left, sc.top = min(sc.left, left), min(sc.top, top)
		sc.right, sc.bottom = max(sc.right, right), max(sc.bottom, bottom)
	}

	return sc
}

// Size returns the width and height in pixels of a render of the scene at the scale.
func (sc *scene) Size(scale float64) (int, int) {
	var (
		width  float64 = (sc.right - sc.left) * scale
		height float64 = (sc.bottom - sc.top) * scale
	)

	return max(int(math.Ceil(width-sizeTolerance)), 1), max(int(math.Ceil(height-sizeTolerance)), 1)
}

// Draw draws the scene onto the canvas at the scale, with the player model wearing the skin.
func (sc *scene) Draw(s *Skin, c *canvas, scale float64, buf *buffers) {
	cam := sc.camera

	cam.scale = scale
	cam.x, cam.y = -sc.left*scale, -sc.top*scale

	buf.faces = sc.appendFaces(buf.faces[:0], s, &cam)

	slices.SortFunc(buf.faces, compareFaces)

	c.texture = &s.texture
	c.perspective = cam.distance > 0

	for i := range buf.faces {
		c.Draw(&buf.faces[i])
	}
}

// frameCorners appends to the slice the corners of the cuboids a render of the scene is framed to fit: those of the
// parts drawn, posed, with the overlay floating around them unless flat. They are the cuboids of the regular player
// model, which hold those of the slim one, so that every skin is framed alike, slim or not, with its overlay or not.
func (sc *scene) frameCorners(corners []vector) []vector {
	for i, p := range model(false) {
		if sc.parts&(1<<i) == 0 {
			continue
		}

		var (
			inflation float64 = sc.inflation(p)
			low       vector  = p.low.Sub(vector{inflation, inflation, inflation})
			high      vector  = p.high.Add(vector{inflation, inflation, inflation})
		)

		for _, x := range [2]float64{low.X, high.X} {
			for _, y := range [2]float64{low.Y, high.Y} {
				for _, z := range [2]float64{low.Z, high.Z} {
					corners = append(corners, p.joint.Add(sc.rotations[i].Apply(vector{x, y, z}.Sub(p.joint))))
				}
			}
		}
	}

	return corners
}

// appendFaces appends to the slice the faces of the sides of the player model wearing the skin that the camera sees.
func (sc *scene) appendFaces(faces []face, s *Skin, cam *camera) []face {
	for i, p := range model(s.slim) {
		if sc.parts&(1<<i) == 0 {
			continue
		}

		rotation := sc.rotations[i]

		// The base layer is opaque, so its sides facing away from the camera are always hidden behind the others
		for _, base := range p.Sides(false, 0) {
			if base = base.Turned(rotation, p.joint); cam.Sees(base.corner, base.normal) {
				faces = sc.appendFace(faces, cam, base, i, baseLayer)
			}
		}

		if sc.overlay&(1<<i) == 0 {
			continue
		}

		for j, outer := range p.Sides(true, sc.inflation(p)) {
			if s.emptyOverlay&(1<<(i*6+j)) != 0 {
				continue
			}

			if outer = outer.Turned(rotation, p.joint); cam.Sees(outer.corner, outer.normal) {
				faces = sc.appendFace(faces, cam, outer, i, overlayLayer)

				continue
			}

			// The inside of the overlay shows through its transparent pixels where it floats above the base layer, and
			// is hidden by the base layer where it lies on it
			if !sc.flat {
				outer.normal = outer.normal.Scale(-1)
				faces = sc.appendFace(faces, cam, outer, i, insideLayer)
			}
		}
	}

	return faces
}

// appendFace appends to the slice the face of the side of the part with the index, in the layer, unless the camera sees
// it edge-on.
func (sc *scene) appendFace(faces []face, cam *camera, s side, part int, layer layer) []face {
	f, ok := cam.Face(s)

	if !ok {
		return faces
	}

	f.brightness = brightness(s.normal, sc.shading)
	f.part = part
	f.layer = layer

	return append(faces, f)
}

// inflation returns how far the overlay of the part floats above its base layer, which it lies on in flat views.
func (sc *scene) inflation(p part) float64 {
	if sc.flat {
		return 0
	}

	return p.inflation
}
