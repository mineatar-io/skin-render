package skin

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"testing"
)

func TestAlignedRendersMatchRasterizer(t *testing.T) {
	views := []View{
		FaceView,
		FrontBodyView,
		BackBodyView,
		LeftBodyView,
		RightBodyView,
		{Parts: Head | RightArm, Pitch: 90, Flat: true},
		{Yaw: 90, Pitch: -90, Flat: true},
	}

	for _, slim := range []bool{false, true} {
		for _, view := range views {
			for _, opts := range []Options{{Scale: 3}, {Scale: 4, Shading: 1}, {Scale: 2, Pose: Pose{LeftArm: Rotation{Pitch: 90}}}} {
				sc := newScene(view, opts)

				if !sc.aligned {
					t.Fatalf("%+v is not aligned", view)
				}

				var (
					width, height = sc.Size(opts.Scale)
					expected      = image.NewNRGBA(image.Rect(0, 0, width, height))
					buf           = new(buffers)
				)

				sc.Draw(Default(SkinOptions{Slim: slim}), buf.Canvas(expected.Pix, expected.Stride, width, height), opts.Scale, buf)

				if output := Default(SkinOptions{Slim: slim}).Render(view, opts); !bytes.Equal(output.Pix, expected.Pix) {
					t.Errorf("enlarged render of %+v with %+v (slim=%t) differs from the rasterized one", view, opts, slim)
				}
			}
		}
	}
}

func TestBlend(t *testing.T) {
	tests := []struct {
		name        string
		destination color.NRGBA
		source      color.NRGBA
		expected    color.NRGBA
	}{
		{"opaque over opaque", color.NRGBA{10, 20, 30, 255}, color.NRGBA{200, 100, 50, 255}, color.NRGBA{200, 100, 50, 255}},
		{"half over opaque", color.NRGBA{0, 0, 0, 255}, color.NRGBA{255, 255, 255, 128}, color.NRGBA{128, 128, 128, 255}},
		{"half over transparent", color.NRGBA{0, 0, 0, 0}, color.NRGBA{200, 200, 200, 128}, color.NRGBA{200, 200, 200, 128}},
		{"half over half", color.NRGBA{0, 0, 255, 128}, color.NRGBA{255, 0, 0, 128}, color.NRGBA{170, 0, 85, 192}},
	}

	for _, test := range tests {
		if result := blend(pack(test.destination), pack(test.source)); result != pack(test.expected) {
			t.Errorf("%s: expected %08x, received %08x", test.name, pack(test.expected), result)
		}
	}
}

func TestIsometricPitch(t *testing.T) {
	// The camera of an isometric view looks along the diagonal of a cube
	if expected := math.Atan(1/math.Sqrt2) * 180 / math.Pi; math.Abs(IsometricPitch-expected) > 1e-12 {
		t.Errorf("IsometricPitch is %v, expected %v", IsometricPitch, expected)
	}
}

func TestSinCosIsExactForRightAngles(t *testing.T) {
	for degrees, expected := range map[float64][2]float64{
		0:    {0, 1},
		90:   {1, 0},
		180:  {0, -1},
		270:  {-1, 0},
		-90:  {-1, 0},
		450:  {1, 0},
		-540: {0, -1},
	} {
		if sin, cos := sinCos(degrees); sin != expected[0] || cos != expected[1] {
			t.Errorf("sinCos(%v) = (%v, %v), expected (%v, %v)", degrees, sin, cos, expected[0], expected[1])
		}
	}

	if sin, _ := sinCos(30); math.Abs(sin-0.5) > 1e-15 {
		t.Errorf("sin(30) = %v", sin)
	}
}

func TestClip(t *testing.T) {
	tests := []struct {
		start    float64
		step     float64
		from, to int
	}{
		// 2 - k >= 0 for k <= 2
		{2, -1, 0, 3},
		// -2.5 + k >= 0 for k >= 3 (2.5 rounded up)
		{-2.5, 1, 3, 10},
		{1, 0, 0, 10},
		{-1, 0, 0, 0},
		{1, math.SmallestNonzeroFloat64, 0, 10},
		{-1, math.SmallestNonzeroFloat64, 10, 10},
		{-1, -math.SmallestNonzeroFloat64, 0, 0},
		{100, -1, 0, 10},
		{-100, 1, 10, 10},
	}

	for _, test := range tests {
		if from, to := clip(test.start, test.step, 0, 10); from != test.from || to != test.to {
			t.Errorf("clip(%v, %v) = [%d, %d), expected [%d, %d)", test.start, test.step, from, to, test.from, test.to)
		}
	}
}
