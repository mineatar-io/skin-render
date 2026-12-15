package skin_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"math"
	"sync"
	"testing"

	"github.com/mineatar-io/skin-render/v3"
)

// placement is a region of a skin drawn at a point of a flat render, with a region of the overlay drawn over it.
type placement struct {
	at      image.Point
	base    image.Rectangle
	overlay image.Rectangle
}

// flatLayout is where a flat view draws the regions of a skin, at a scale of 1.
type flatLayout struct {
	view       skin.View
	size       image.Point
	placements []placement
}

// flatLayouts returns the layouts of the flat views, with the literal coordinates of the skin layout.
func flatLayouts(slim bool) map[string]flatLayout {
	w := 4

	if slim {
		w = 3
	}

	return map[string]flatLayout{
		"face": {skin.FaceView, image.Pt(8, 8), []placement{
			{image.Pt(0, 0), image.Rect(8, 8, 16, 16), image.Rect(40, 8, 48, 16)},
		}},
		"front": {skin.FrontBodyView, image.Pt(16, 32), []placement{
			{image.Pt(4, 0), image.Rect(8, 8, 16, 16), image.Rect(40, 8, 48, 16)},
			{image.Pt(4, 8), image.Rect(20, 20, 28, 32), image.Rect(20, 36, 28, 48)},
			{image.Pt(4-w, 8), image.Rect(44, 20, 44+w, 32), image.Rect(44, 36, 44+w, 48)},
			{image.Pt(12, 8), image.Rect(36, 52, 36+w, 64), image.Rect(52, 52, 52+w, 64)},
			{image.Pt(4, 20), image.Rect(4, 20, 8, 32), image.Rect(4, 36, 8, 48)},
			{image.Pt(8, 20), image.Rect(20, 52, 24, 64), image.Rect(4, 52, 8, 64)},
		}},
		"back": {skin.BackBodyView, image.Pt(16, 32), []placement{
			{image.Pt(4, 0), image.Rect(24, 8, 32, 16), image.Rect(56, 8, 64, 16)},
			{image.Pt(4, 8), image.Rect(32, 20, 40, 32), image.Rect(32, 36, 40, 48)},
			{image.Pt(4-w, 8), image.Rect(40+w, 52, 40+2*w, 64), image.Rect(56+w, 52, 56+2*w, 64)},
			{image.Pt(12, 8), image.Rect(48+w, 20, 48+2*w, 32), image.Rect(48+w, 36, 48+2*w, 48)},
			{image.Pt(4, 20), image.Rect(28, 52, 32, 64), image.Rect(12, 52, 16, 64)},
			{image.Pt(8, 20), image.Rect(12, 20, 16, 32), image.Rect(12, 36, 16, 48)},
		}},
		"left": {skin.LeftBodyView, image.Pt(16, 32), []placement{
			{image.Pt(4, 0), image.Rect(16, 8, 24, 16), image.Rect(48, 8, 56, 16)},
			{image.Pt(6, 8), image.Rect(36+w, 52, 40+w, 64), image.Rect(52+w, 52, 56+w, 64)},
			{image.Pt(6, 20), image.Rect(24, 52, 28, 64), image.Rect(8, 52, 12, 64)},
		}},
		"right": {skin.RightBodyView, image.Pt(16, 32), []placement{
			{image.Pt(4, 0), image.Rect(0, 8, 8, 16), image.Rect(32, 8, 40, 16)},
			{image.Pt(6, 8), image.Rect(40, 20, 44, 32), image.Rect(40, 36, 44, 48)},
			{image.Pt(6, 20), image.Rect(0, 20, 4, 32), image.Rect(0, 36, 4, 48)},
		}},
	}
}

// compose returns the flat render the layout gives the texture of a skin, whose overlay must have no translucent
// pixels.
func compose(texture *image.NRGBA, layout flatLayout, overlay bool) *image.NRGBA {
	output := image.NewNRGBA(image.Rectangle{Max: layout.size})

	for _, p := range layout.placements {
		for y := 0; y < p.base.Dy(); y++ {
			for x := 0; x < p.base.Dx(); x++ {
				c := texture.NRGBAAt(p.base.Min.X+x, p.base.Min.Y+y)

				if top := texture.NRGBAAt(p.overlay.Min.X+x, p.overlay.Min.Y+y); overlay && top.A != 0 {
					c = top
				}

				output.SetNRGBA(p.at.X+x, p.at.Y+y, c)
			}
		}
	}

	return output
}

// enlarge returns the image with every pixel enlarged to a factor x factor square.
func enlarge(img *image.NRGBA, factor int) *image.NRGBA {
	output := image.NewNRGBA(image.Rect(0, 0, img.Rect.Dx()*factor, img.Rect.Dy()*factor))

	for y := 0; y < output.Rect.Dy(); y++ {
		for x := 0; x < output.Rect.Dx(); x++ {
			output.SetNRGBA(x, y, img.NRGBAAt(x/factor, y/factor))
		}
	}

	return output
}

func TestFlatViewsMatchSkin(t *testing.T) {
	legacy := image.NewNRGBA(image.Rect(0, 0, 64, 32))

	copy(legacy.Pix, patternImage().Pix)

	for name, img := range map[string]*image.NRGBA{"modern": patternImage(), "legacy": legacy} {
		for _, slim := range []bool{false, true} {
			s := mustNew(t, img, skin.SkinOptions{Slim: slim})

			for view, layout := range flatLayouts(slim) {
				for _, overlay := range []bool{true, false} {
					opts := skin.Options{}

					if !overlay {
						opts.HideOverlay = skin.AllParts
					}

					var (
						expected *image.NRGBA = compose(s.Image(), layout, overlay)
						output   *image.NRGBA = s.Render(layout.view, opts)
					)

					if !bytes.Equal(output.Pix, expected.Pix) || output.Rect != expected.Rect {
						t.Errorf("%s %s skin (slim=%t, overlay=%t) does not match the skin layout", name, view, slim, overlay)
					}

					for _, scale := range []int{2, 5} {
						opts.Scale = float64(scale)

						if output := s.Render(layout.view, opts); !bytes.Equal(output.Pix, enlarge(expected, scale).Pix) {
							t.Errorf("%s %s skin (slim=%t, overlay=%t) at a scale of %d is not the render at a scale of 1 enlarged", name, view, slim, overlay, scale)
						}
					}
				}
			}
		}
	}
}

func TestSizes(t *testing.T) {
	for _, scale := range []int{1, 2, 5} {
		for name, layout := range flatLayouts(false) {
			if size := skin.Default(skin.SkinOptions{}).Render(layout.view, skin.Options{Scale: float64(scale)}).Rect.Size(); size != layout.size.Mul(scale) {
				t.Errorf("%s render at a scale of %d is %s, expected %s", name, scale, size, layout.size.Mul(scale))
			}
		}
	}

	// The overlay of the head floats half a skin pixel above it, making a cube 9 skin pixels wide
	if size := skin.Default(skin.SkinOptions{}).RenderHead(skin.Options{Scale: 8}).Rect.Size(); size != image.Pt(102, 118) {
		t.Errorf("head render at a scale of 8 is %s, expected (102,118)", size)
	}

	views := []skin.View{
		skin.HeadView,
		skin.BodyView,
		{Yaw: 30, Pitch: -20},
		{Yaw: 10, FieldOfView: 50},
		{Parts: skin.Head | skin.Torso | skin.RightArm, Yaw: 200, Pitch: 60},
	}

	for _, view := range views {
		var (
			opts     skin.Options = skin.Options{Scale: 3, Pose: skin.Pose{RightArm: skin.Rotation{Pitch: 30}}}
			expected image.Point  = skin.Default(skin.SkinOptions{}).Render(view, opts).Rect.Size()
		)

		for _, slim := range []bool{false, true} {
			for _, hidden := range []skin.Parts{0, skin.AllParts} {
				opts.HideOverlay = hidden

				if size := skin.Default(skin.SkinOptions{Slim: slim}).Render(view, opts).Rect.Size(); size != expected {
					t.Errorf("render of %+v (slim=%t, hidden=%d) is %s, expected %s", view, slim, hidden, size, expected)
				}
			}
		}
	}

	if size := skin.Default(skin.SkinOptions{}).RenderBody(skin.Options{Scale: 4, Square: true}).Rect.Size(); size.X != size.Y {
		t.Errorf("square render is %s", size)
	}

	padded := skin.Default(skin.SkinOptions{}).RenderFrontBody(skin.Options{Scale: 2, Padding: 5})

	if size := padded.Rect.Size(); size != image.Pt(42, 74) {
		t.Errorf("padded render is %s, expected (42,74)", size)
	}

	if bounds := opaqueBounds(padded); bounds != image.Rect(5, 5, 37, 69) {
		t.Errorf("player is drawn within %s of the padded render, expected (5,5)-(37,69)", bounds)
	}
}

func TestCameraSeesSides(t *testing.T) {
	var (
		img    *image.NRGBA = skin.Default(skin.SkinOptions{}).Image()
		colors              = map[string]struct {
			region image.Rectangle
			color  color.NRGBA
		}{
			"top":    {image.Rect(8, 0, 16, 8), color.NRGBA{R: 255, A: 255}},
			"bottom": {image.Rect(16, 0, 24, 8), color.NRGBA{G: 255, A: 255}},
			"right":  {image.Rect(0, 8, 8, 16), color.NRGBA{B: 255, A: 255}},
			"front":  {image.Rect(8, 8, 16, 16), color.NRGBA{R: 255, G: 255, A: 255}},
			"left":   {image.Rect(16, 8, 24, 16), color.NRGBA{G: 255, B: 255, A: 255}},
			"back":   {image.Rect(24, 8, 32, 16), color.NRGBA{R: 255, B: 255, A: 255}},
		}
		tests = []struct {
			view    skin.View
			visible []string
		}{
			{skin.View{}, []string{"front"}},
			{skin.View{Yaw: 90}, []string{"right"}},
			{skin.View{Yaw: 180}, []string{"back"}},
			{skin.View{Yaw: 270}, []string{"left"}},
			{skin.View{Yaw: -90}, []string{"left"}},
			{skin.View{Pitch: 90}, []string{"top"}},
			{skin.View{Pitch: -90}, []string{"bottom"}},
			{skin.View{Yaw: 45, Pitch: skin.IsometricPitch}, []string{"front", "right", "top"}},
			{skin.View{Yaw: -135, Pitch: -30}, []string{"back", "left", "bottom"}},
			{skin.View{Yaw: 30, Pitch: 20, FieldOfView: 60}, []string{"front", "right", "top"}},
			{skin.View{FieldOfView: 90}, []string{"front"}},
		}
	)

	for _, side := range colors {
		fillRect(img, side.region, side.color)
	}

	s := mustNew(t, img, skin.SkinOptions{})

	for _, test := range tests {
		for _, flat := range []bool{false, true} {
			view := test.view
			view.Parts = skin.Head
			view.Flat = flat

			output := s.Render(view, skin.Options{Scale: 4, HideOverlay: skin.Head})

			for name, side := range colors {
				expected := false

				for _, visible := range test.visible {
					expected = expected || visible == name
				}

				if visible := countColor(output, side.color) > 0; visible != expected {
					t.Errorf("%s side is visible=%t from %+v, expected %t", name, visible, view, expected)
				}
			}
		}
	}

	// Seen isometrically, the front is on the right, the right side on the left and the top above both
	var (
		output = s.Render(skin.HeadView, skin.Options{Scale: 4, HideOverlay: skin.Head})
		front  = colorBounds(output, colors["front"].color)
		right  = colorBounds(output, colors["right"].color)
		top    = colorBounds(output, colors["top"].color)
	)

	if front.Min.X <= right.Min.X || top.Min.Y >= front.Min.Y || top.Min.Y >= right.Min.Y {
		t.Errorf("isometric head has its front at %s, right side at %s and top at %s", front, right, top)
	}
}

func TestTextureOrientation(t *testing.T) {
	tests := []struct {
		name string
		view skin.View
		// marker and other are painted with markerColor and otherColor, and marker must be drawn above or to the left
		// of other, as horizontal says
		marker     image.Rectangle
		other      image.Rectangle
		horizontal bool
	}{
		// The left of the texture of the top of the right arm is its outer side, which is on the left when seen from
		// in front
		{"top of the right arm", skin.BodyView, image.Rect(44, 16, 45, 17), image.Rect(47, 16, 48, 17), true},
		// The tops of the textures of the top and bottom are the back of the player
		{"top of the head", skin.View{Parts: skin.Head, Pitch: 90}, image.Rect(8, 0, 16, 1), image.Rect(8, 7, 16, 8), false},
		{"bottom of the head", skin.View{Parts: skin.Head, Pitch: -90}, image.Rect(16, 7, 24, 8), image.Rect(16, 0, 24, 1), false},
		// The left of the textures of the top and bottom is the player's right
		{"columns of the top of the head", skin.View{Parts: skin.Head, Pitch: 90}, image.Rect(8, 0, 9, 8), image.Rect(15, 0, 16, 8), true},
		{"columns of the bottom of the head", skin.View{Parts: skin.Head, Pitch: -90}, image.Rect(16, 0, 17, 8), image.Rect(23, 0, 24, 8), true},
		// The left of the texture of the back is the player's left, which is on the left when seen from behind
		{"back of the head", skin.View{Parts: skin.Head, Yaw: 180}, image.Rect(24, 8, 25, 16), image.Rect(31, 8, 32, 16), true},
		// The left of the textures of the sides is toward the back for the right side and the front for the left side
		{"right of the head", skin.View{Parts: skin.Head, Yaw: 90}, image.Rect(0, 8, 1, 16), image.Rect(7, 8, 8, 16), true},
		{"left of the head", skin.View{Parts: skin.Head, Yaw: 270}, image.Rect(16, 8, 17, 16), image.Rect(23, 8, 24, 16), true},
	}

	for _, test := range tests {
		img := skin.Default(skin.SkinOptions{}).Image()

		fillRect(img, test.marker, markerColor)
		fillRect(img, test.other, otherColor)

		var (
			output = mustNew(t, img, skin.SkinOptions{}).Render(test.view, skin.Options{Scale: 8, HideOverlay: skin.AllParts})
			marker = colorBounds(output, markerColor)
			other  = colorBounds(output, otherColor)
		)

		if marker.Empty() || other.Empty() {
			t.Errorf("%s is not drawn", test.name)
		} else if test.horizontal && marker.Max.X > other.Min.X {
			t.Errorf("%s is mirrored horizontally (marker at %s, other at %s)", test.name, marker, other)
		} else if !test.horizontal && marker.Max.Y > other.Min.Y {
			t.Errorf("%s is mirrored vertically (marker at %s, other at %s)", test.name, marker, other)
		}
	}
}

func TestOverlayFloats(t *testing.T) {
	img := skin.Default(skin.SkinOptions{}).Image()

	// The right side of the right sleeve
	fillRect(img, image.Rect(40, 36, 44, 48), markerColor)

	var (
		s       *skin.Skin   = mustNew(t, img, skin.SkinOptions{})
		with    *image.NRGBA = s.RenderBody(skin.Options{Scale: 8})
		without *image.NRGBA = s.RenderBody(skin.Options{Scale: 8, HideOverlay: skin.AllParts})
		outside int          = 0
	)

	for y := 0; y < with.Rect.Dy(); y++ {
		for x := 0; x < with.Rect.Dx(); x++ {
			if with.NRGBAAt(x, y) == markerColor && without.NRGBAAt(x, y).A == 0 {
				outside++
			}
		}
	}

	if outside == 0 {
		t.Error("right sleeve does not float above the arm")
	}
}

func TestHideOverlay(t *testing.T) {
	img := skin.Default(skin.SkinOptions{}).Image()

	// The front of the jacket
	fillRect(img, image.Rect(20, 36, 28, 48), markerColor)

	s := mustNew(t, img, skin.SkinOptions{})

	for hidden, expected := range map[skin.Parts]int{0: 96, skin.Head: 96, skin.Torso: 0, skin.AllParts: 0} {
		if count := countColor(s.RenderFrontBody(skin.Options{HideOverlay: hidden}), markerColor); count != expected {
			t.Errorf("%d pixels of the jacket are drawn with the overlay of %d hidden, expected %d", count, hidden, expected)
		}
	}
}

func TestPose(t *testing.T) {
	img := skin.Default(skin.SkinOptions{}).Image()

	// The bottom of the right arm and the right side of the head
	fillRect(img, image.Rect(48, 16, 52, 20), markerColor)
	fillRect(img, image.Rect(0, 8, 8, 16), otherColor)

	s := mustNew(t, img, skin.SkinOptions{})
	hide := skin.Options{HideOverlay: skin.AllParts}

	if count := countColor(s.RenderFrontBody(hide), markerColor); count != 0 {
		t.Errorf("bottom of the right arm is seen from the front without a pose (%d pixels)", count)
	}

	raised := hide
	raised.Pose.RightArm.Pitch = 90

	// Swinging the arm forward points its bottom at the camera, and reaches out in front of the player
	if count := countColor(s.RenderFrontBody(raised), markerColor); count != 16 {
		t.Errorf("%d pixels of the bottom of the raised right arm are seen from the front, expected 16", count)
	}

	if posed, standing := opaqueBounds(s.RenderRightBody(raised)).Dx(), opaqueBounds(s.RenderRightBody(hide)).Dx(); posed != 14 || standing != 8 {
		t.Errorf("side of the player is %d pixels deep with a raised arm and %d without, expected 14 and 8", posed, standing)
	}

	// Turning the head to the player's left shows its right side from the front
	turned := hide
	turned.Pose.Head.Yaw = 90

	if count := countColor(s.RenderFace(turned), otherColor); count != 64 {
		t.Errorf("%d pixels of the right side of the turned head are seen from the front, expected 64", count)
	}

	// Rolling both arms raises them out to the sides
	fillRect(img, image.Rect(44, 20, 48, 32), markerColor)
	fillRect(img, image.Rect(36, 52, 40, 64), otherColor)

	spread := hide
	spread.Pose.RightArm.Roll = 90
	spread.Pose.LeftArm.Roll = 90

	var (
		output = mustNew(t, img, skin.SkinOptions{}).RenderFrontBody(spread)
		right  = colorBounds(output, markerColor)
		left   = colorBounds(output, otherColor)
	)

	if right.Dy() != 4 || left.Dy() != 4 || right.Dx() < 11 || left.Dx() < 11 || right.Max.X > 15 || left.Min.X < 17 {
		t.Errorf("arms raised to the sides have their fronts at %s and %s", right, left)
	}
}

func TestPerspective(t *testing.T) {
	img := skin.Default(skin.SkinOptions{}).Image()

	// The bottom of the head, which a camera at the middle of the player sees only with perspective
	fillRect(img, image.Rect(16, 0, 24, 8), markerColor)

	s := mustNew(t, img, skin.SkinOptions{})

	if count := countColor(s.RenderBody(skin.Options{Scale: 4, HideOverlay: skin.AllParts}), markerColor); count != 0 {
		t.Errorf("bottom of the head is seen isometrically (%d pixels)", count)
	}

	if count := countColor(s.Render(skin.View{FieldOfView: 60}, skin.Options{Scale: 4, HideOverlay: skin.AllParts}), markerColor); count == 0 {
		t.Error("bottom of the head is not seen with perspective")
	}

	// The face is nearer to the camera than the middle of the head, so perspective draws it larger
	var (
		hide         skin.Options = skin.Options{Scale: 8, HideOverlay: skin.Head}
		orthographic int          = opaqueBounds(s.Render(skin.View{Parts: skin.Head}, hide)).Dx()
		perspective  int          = opaqueBounds(s.Render(skin.View{Parts: skin.Head, FieldOfView: 90}, hide)).Dx()
	)

	if perspective <= orthographic {
		t.Errorf("face is %d pixels wide with perspective, and %d without", perspective, orthographic)
	}
}

func TestTranslucentOverlay(t *testing.T) {
	img := skin.Default(skin.SkinOptions{}).Image()

	img.SetNRGBA(8, 8, color.NRGBA{B: 255, A: 255})
	img.SetNRGBA(40, 8, color.NRGBA{R: 255, A: 128})

	// Half of the red overlay over the blue face
	if c := mustNew(t, img, skin.SkinOptions{}).RenderFace(skin.Options{}).NRGBAAt(0, 0); c != (color.NRGBA{R: 128, B: 127, A: 255}) {
		t.Errorf("translucent overlay over the face is %v, expected {128 0 127 255}", c)
	}
}

func TestShading(t *testing.T) {
	var (
		s         *skin.Skin   = skin.Default(skin.SkinOptions{})
		top       skin.View    = skin.View{Parts: skin.Head, Pitch: 90, Flat: true}
		bottom    skin.View    = skin.View{Parts: skin.Head, Pitch: -90, Flat: true}
		unshaded  *image.NRGBA = s.RenderFace(skin.Options{})
		unshadedT *image.NRGBA = s.Render(top, skin.Options{})
		unshadedB *image.NRGBA = s.Render(bottom, skin.Options{})
		tests                  = []struct {
			name       string
			original   *image.NRGBA
			shaded     *image.NRGBA
			brightness float64
		}{
			{"front", unshaded, s.RenderFace(skin.Options{Shading: 1}), 0.8},
			{"half shaded front", unshaded, s.RenderFace(skin.Options{Shading: 0.5}), 0.9},
			{"top", unshadedT, s.Render(top, skin.Options{Shading: 1}), 1},
			{"bottom", unshadedB, s.Render(bottom, skin.Options{Shading: 1}), 0.5},
		}
	)

	for _, test := range tests {
		for y := 0; y < test.original.Rect.Dy(); y++ {
			for x := 0; x < test.original.Rect.Dx(); x++ {
				var (
					original color.NRGBA = test.original.NRGBAAt(x, y)
					shaded   color.NRGBA = test.shaded.NRGBAAt(x, y)
				)

				for i, channel := range []uint8{shaded.R, shaded.G, shaded.B} {
					expected := float64([]uint8{original.R, original.G, original.B}[i]) * test.brightness

					if math.Abs(float64(channel)-expected) > 1 {
						t.Fatalf("%s pixel (%d, %d) shaded from %v is %v, expected %.0f%% of it", test.name, x, y, original, shaded, test.brightness*100)
					}
				}
			}
		}
	}
}

func TestAntialias(t *testing.T) {
	var (
		s           *skin.Skin   = skin.Default(skin.SkinOptions{})
		plain       *image.NRGBA = s.RenderBody(skin.Options{Scale: 4})
		antialiased *image.NRGBA = s.RenderBody(skin.Options{Scale: 4, Antialias: 4})
		translucent int          = 0
	)

	if plain.Rect != antialiased.Rect {
		t.Fatalf("antialiased render is %s, and %s without antialiasing", antialiased.Rect.Size(), plain.Rect.Size())
	}

	for y := 0; y < antialiased.Rect.Dy(); y++ {
		for x := 0; x < antialiased.Rect.Dx(); x++ {
			if a := antialiased.NRGBAAt(x, y).A; a != 0 && a != 255 {
				translucent++
			}
		}
	}

	if translucent == 0 {
		t.Error("antialiased render has no smoothed edges")
	}

	// A flat render lines up with the pixels, so it has no edges to smooth
	if flat := s.RenderFrontBody(skin.Options{Scale: 4, Antialias: 4}); !bytes.Equal(flat.Pix, s.RenderFrontBody(skin.Options{Scale: 4}).Pix) {
		t.Error("antialiasing changed a flat render")
	}
}

func TestBackground(t *testing.T) {
	for _, opts := range []skin.Options{
		{Scale: 2, Background: color.White, Padding: 3},
		{Scale: 2, Background: color.White, Antialias: 3, Square: true},
		{Scale: 2, Background: color.White, Square: true},
	} {
		for _, view := range []skin.View{skin.BodyView, skin.FrontBodyView} {
			output := skin.Default(skin.SkinOptions{}).Render(view, opts)

			for y := 0; y < output.Rect.Dy(); y++ {
				for x := 0; x < output.Rect.Dx(); x++ {
					if c := output.NRGBAAt(x, y); c.A != 255 {
						t.Fatalf("pixel (%d, %d) of a render of %+v on a white background is %v", x, y, view, c)
					}
				}
			}

			if c := output.NRGBAAt(0, 0); c != (color.NRGBA{R: 255, G: 255, B: 255, A: 255}) {
				t.Errorf("corner of a render of %+v on a white background is %v", view, c)
			}
		}
	}
}

func TestInvalidValues(t *testing.T) {
	var (
		nan   float64 = math.NaN()
		inf   float64 = math.Inf(1)
		tests         = []struct {
			view     skin.View
			opts     skin.Options
			expected skin.View
			options  skin.Options
		}{
			{skin.View{}, skin.Options{Scale: nan}, skin.View{}, skin.Options{Scale: 1}},
			{skin.View{}, skin.Options{Scale: inf}, skin.View{}, skin.Options{Scale: 1}},
			{skin.View{}, skin.Options{Scale: -3}, skin.View{}, skin.Options{Scale: 1}},
			{skin.View{Yaw: nan, Pitch: inf, FieldOfView: nan}, skin.Options{}, skin.View{}, skin.Options{}},
			{skin.View{FieldOfView: -10}, skin.Options{}, skin.View{}, skin.Options{}},
			{skin.View{FieldOfView: 1000}, skin.Options{}, skin.View{FieldOfView: 150}, skin.Options{}},
			{skin.View{Parts: 1 << 7}, skin.Options{}, skin.View{}, skin.Options{}},
			{skin.View{}, skin.Options{Shading: nan}, skin.View{}, skin.Options{}},
			{skin.View{}, skin.Options{Shading: -1}, skin.View{}, skin.Options{}},
			{skin.View{}, skin.Options{Shading: 5}, skin.View{}, skin.Options{Shading: 1}},
			{skin.View{}, skin.Options{Antialias: -5}, skin.View{}, skin.Options{}},
			{skin.View{}, skin.Options{Antialias: 100}, skin.View{}, skin.Options{Antialias: 8}},
			{skin.View{}, skin.Options{Padding: -4}, skin.View{}, skin.Options{}},
			{
				skin.View{},
				skin.Options{Pose: skin.Pose{Head: skin.Rotation{Pitch: nan, Yaw: inf, Roll: -inf}}},
				skin.View{},
				skin.Options{},
			},
		}
	)

	for i, test := range tests {
		for _, flat := range []bool{false, true} {
			var (
				view     skin.View = test.view
				expected skin.View = test.expected
			)

			view.Flat, expected.Flat = flat, flat

			var (
				output    *image.NRGBA = skin.Default(skin.SkinOptions{}).Render(view, test.opts)
				reference *image.NRGBA = skin.Default(skin.SkinOptions{}).Render(expected, test.options)
			)

			if output.Rect != reference.Rect || !bytes.Equal(output.Pix, reference.Pix) {
				t.Errorf("test %d (flat=%t) renders differently from its valid values", i, flat)
			}
		}
	}
}

func TestConcurrentRenders(t *testing.T) {
	var (
		s     *skin.Skin = skin.Default(skin.SkinOptions{Slim: true})
		views            = []skin.View{skin.FaceView, skin.HeadView, skin.BodyView, skin.LeftBodyView, {Yaw: 70, FieldOfView: 40}}
		opts             = []skin.Options{{Scale: 3}, {Scale: 5, Antialias: 2}, {Scale: 2, Shading: 1}}
		group sync.WaitGroup
	)

	for i := range 8 {
		group.Add(1)

		go func() {
			defer group.Done()

			for j := range 20 {
				var (
					view   skin.View    = views[(i+j)%len(views)]
					option skin.Options = opts[(i+j)%len(opts)]
				)

				if !bytes.Equal(s.Render(view, option).Pix, s.Render(view, option).Pix) {
					t.Errorf("renders of %+v differ", view)
				}
			}
		}()
	}

	group.Wait()
}

func TestPresetMethods(t *testing.T) {
	var (
		s       *skin.Skin   = skin.Default(skin.SkinOptions{Slim: true})
		opts    skin.Options = skin.Options{Scale: 3, Shading: 0.5}
		methods              = map[string]struct {
			render func(*skin.Skin, skin.Options) *image.NRGBA
			view   skin.View
		}{
			"RenderFace":      {(*skin.Skin).RenderFace, skin.FaceView},
			"RenderHead":      {(*skin.Skin).RenderHead, skin.HeadView},
			"RenderBody":      {(*skin.Skin).RenderBody, skin.BodyView},
			"RenderFrontBody": {(*skin.Skin).RenderFrontBody, skin.FrontBodyView},
			"RenderBackBody":  {(*skin.Skin).RenderBackBody, skin.BackBodyView},
			"RenderLeftBody":  {(*skin.Skin).RenderLeftBody, skin.LeftBodyView},
			"RenderRightBody": {(*skin.Skin).RenderRightBody, skin.RightBodyView},
		}
	)

	for name, method := range methods {
		if output := method.render(s, opts); !bytes.Equal(output.Pix, s.Render(method.view, opts).Pix) {
			t.Errorf("%s does not render its view", name)
		}
	}
}

func TestRenderAllocations(t *testing.T) {
	if raceEnabled {
		t.Skip("the race detector makes sync.Pool drop pooled buffers at random")
	}

	s := skin.Default(skin.SkinOptions{})

	for _, view := range []skin.View{skin.BodyView, skin.FrontBodyView, {Yaw: 20, FieldOfView: 60}} {
		for _, opts := range []skin.Options{{Scale: 4}, {Scale: 4, Antialias: 2}} {
			// The only allocations are the image returned and its pixels
			if allocations := testing.AllocsPerRun(100, func() { s.Render(view, opts) }); allocations > 2 {
				t.Errorf("render of %+v with %+v allocates %.0f times", view, opts, allocations)
			}
		}
	}
}

func TestWriteRenders(t *testing.T) {
	if !writeRenders {
		t.Skip("WRITE_RENDERS is not true")
	}

	renders := map[string]skin.View{
		"face":  skin.FaceView,
		"head":  skin.HeadView,
		"body":  skin.BodyView,
		"front": skin.FrontBodyView,
		"back":  skin.BackBodyView,
		"left":  skin.LeftBodyView,
		"right": skin.RightBodyView,
	}

	for name, view := range renders {
		for _, slim := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s_%s", name, modelName(slim)), func(t *testing.T) {
				writeRender(t, skin.Default(skin.SkinOptions{Slim: slim}).Render(view, skin.Options{Scale: 8}))
			})
		}
	}
}
