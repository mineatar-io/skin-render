package skin

import (
	"image"
	"image/color"
	"testing"
)

func TestCompositeColors(t *testing.T) {
	tests := []struct {
		name     string
		output   color.NRGBA
		source   color.NRGBA
		expected color.NRGBA
	}{
		{"opaque over opaque", color.NRGBA{10, 20, 30, 255}, color.NRGBA{200, 100, 50, 255}, color.NRGBA{200, 100, 50, 255}},
		{"transparent over opaque", color.NRGBA{10, 20, 30, 255}, color.NRGBA{200, 100, 50, 0}, color.NRGBA{10, 20, 30, 255}},
		{"half over opaque", color.NRGBA{0, 0, 0, 255}, color.NRGBA{255, 255, 255, 128}, color.NRGBA{128, 128, 128, 255}},
		{"half over transparent", color.NRGBA{0, 0, 0, 0}, color.NRGBA{200, 200, 200, 128}, color.NRGBA{200, 200, 200, 128}},
		{"half over half", color.NRGBA{0, 0, 255, 128}, color.NRGBA{255, 0, 0, 128}, color.NRGBA{170, 0, 85, 192}},
	}

	for _, test := range tests {
		output := []uint8{test.output.R, test.output.G, test.output.B, test.output.A}

		compositeColors(output, []uint8{test.source.R, test.source.G, test.source.B, test.source.A})

		if result := (color.NRGBA{output[0], output[1], output[2], output[3]}); result != test.expected {
			t.Errorf("%s: expected %v, received %v", test.name, test.expected, result)
		}
	}
}

func TestFixTransparencyLegacyOpaqueOverlay(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 64, 32))

	for i := range img.Pix {
		img.Pix[i] = 255
	}

	output := fixTransparency(img)

	for y := 0; y < 32; y++ {
		for x := 0; x < 64; x++ {
			expected := uint8(255)

			if image.Pt(x, y).In(legacyOverlayArea) {
				expected = 0
			}

			if alpha := output.NRGBAAt(x, y).A; alpha != expected {
				t.Fatalf("pixel (%d, %d) has alpha %d, expected %d", x, y, alpha, expected)
			}
		}
	}

	if img.NRGBAAt(40, 8).A != 255 {
		t.Fatal("input image was modified")
	}
}

func TestFixTransparencyLegacyTransparentOverlay(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 64, 32))

	for i := range img.Pix {
		img.Pix[i] = 255
	}

	img.SetNRGBA(40, 8, color.NRGBA{})

	if output := fixTransparency(img); output.NRGBAAt(41, 8).A != 255 {
		t.Fatal("overlay of a legacy skin with transparency was changed")
	}
}

func TestFixTransparencyModernSkin(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 64, 64))

	for i := range img.Pix {
		img.Pix[i] = 255
	}

	if output := fixTransparency(img); output.NRGBAAt(40, 8).A != 255 {
		t.Fatal("overlay of a 64x64 skin was changed")
	}
}

func TestIsEven(t *testing.T) {
	for _, c := range []uint8("0123456789abcdef") {
		value, ok := isEven(c)

		if !ok {
			t.Fatalf("character %c was rejected", c)
		}

		var digit int

		if c <= '9' {
			digit = int(c - '0')
		} else {
			digit = int(c-'a') + 10
		}

		if value != (digit%2 == 0) {
			t.Fatalf("character %c returned %t", c, value)
		}
	}

	for _, c := range []uint8("gzA-") {
		if _, ok := isEven(c); ok {
			t.Fatalf("character %c was accepted", c)
		}
	}
}
