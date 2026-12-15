package skin_test

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"testing"

	"github.com/mineatar-io/skin-render/v2"
)

func TestFullBodySteve(t *testing.T) {
	rawSkin := skin.GetDefaultSkin(false)

	for i := 0; i <= 6; i++ {
		scale := 1 << i

		output := skin.RenderBody(rawSkin, skin.Options{
			Scale:   scale,
			Overlay: true,
			Slim:    false,
			Square:  false,
		})

		if output.Bounds().Dx() < 1 {
			t.Fatalf("result image width is %d pixels\n", output.Bounds().Dx())
		}

		if output.Bounds().Dy() < 1 {
			t.Fatalf("result image height is %d pixels\n", output.Bounds().Dy())
		}

		if writeRenders {
			f, err := os.Create(fmt.Sprintf("fullbody_steve_test_%d.png", scale))

			if err != nil {
				t.Fatal(err)
			}

			if err = png.Encode(f, output); err != nil {
				t.Fatal(err)
			}

			if err = f.Close(); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func BenchmarkFullBodySteve(b *testing.B) {
	rawSkin := skin.GetDefaultSkin(false)

	for n := 0; n < b.N; n++ {
		skin.RenderBody(rawSkin, skin.Options{
			Scale:   defaultBenchmarkRenderScale,
			Overlay: true,
			Slim:    false,
			Square:  false,
		})
	}
}

func TestFullBodyAlex(t *testing.T) {
	rawSkin := skin.GetDefaultSkin(true)

	for i := 0; i <= 6; i++ {
		scale := 1 << i

		output := skin.RenderBody(rawSkin, skin.Options{
			Scale:   scale,
			Overlay: true,
			Slim:    true,
			Square:  false,
		})

		if output.Bounds().Dx() < 1 {
			t.Fatalf("result image width is %d pixels\n", output.Bounds().Dx())
		}

		if output.Bounds().Dy() < 1 {
			t.Fatalf("result image height is %d pixels\n", output.Bounds().Dy())
		}

		if writeRenders {
			f, err := os.Create(fmt.Sprintf("fullbody_alex_test_%d.png", scale))

			if err != nil {
				t.Fatal(err)
			}

			if err = png.Encode(f, output); err != nil {
				t.Fatal(err)
			}

			if err = f.Close(); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func BenchmarkFullBodyAlex(b *testing.B) {
	rawSkin := skin.GetDefaultSkin(true)

	for n := 0; n < b.N; n++ {
		skin.RenderBody(rawSkin, skin.Options{
			Scale:   defaultBenchmarkRenderScale,
			Overlay: true,
			Slim:    true,
			Square:  false,
		})
	}
}

func TestFullBodySteveSquare(t *testing.T) {
	rawSkin := skin.GetDefaultSkin(false)

	for i := 0; i <= 6; i++ {
		scale := 1 << i

		output := skin.RenderBody(rawSkin, skin.Options{
			Scale:   scale,
			Overlay: true,
			Slim:    false,
			Square:  true,
		})

		if output.Bounds().Dx() < 1 {
			t.Fatalf("result image width is %d pixels\n", output.Bounds().Dx())
		}

		if output.Bounds().Dy() < 1 {
			t.Fatalf("result image height is %d pixels\n", output.Bounds().Dy())
		}

		if output.Bounds().Size().X != output.Bounds().Size().Y {
			t.Fatalf("result image is not square (%s)\n", output.Bounds().Size())
		}

		if writeRenders {
			f, err := os.Create(fmt.Sprintf("fullbody_steve_test_%d_square.png", scale))

			if err != nil {
				t.Fatal(err)
			}

			if err = png.Encode(f, output); err != nil {
				t.Fatal(err)
			}

			if err = f.Close(); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func BenchmarkFullBodySteveSquare(b *testing.B) {
	rawSkin := skin.GetDefaultSkin(false)

	for n := 0; n < b.N; n++ {
		skin.RenderBody(rawSkin, skin.Options{
			Scale:   defaultBenchmarkRenderScale,
			Overlay: true,
			Slim:    false,
			Square:  true,
		})
	}
}

func TestFullBodyAlexSquare(t *testing.T) {
	rawSkin := skin.GetDefaultSkin(true)

	for i := 0; i <= 6; i++ {
		scale := 1 << i

		output := skin.RenderBody(rawSkin, skin.Options{
			Scale:   scale,
			Overlay: true,
			Slim:    true,
			Square:  true,
		})

		if output.Bounds().Dx() < 1 {
			t.Fatalf("result image width is %d pixels\n", output.Bounds().Dx())
		}

		if output.Bounds().Dy() < 1 {
			t.Fatalf("result image height is %d pixels\n", output.Bounds().Dy())
		}

		if output.Bounds().Size().X != output.Bounds().Size().Y {
			t.Fatalf("result image is not square (%s)\n", output.Bounds().Size())
		}

		if writeRenders {
			f, err := os.Create(fmt.Sprintf("fullbody_alex_test_%d_square.png", scale))

			if err != nil {
				t.Fatal(err)
			}

			if err = png.Encode(f, output); err != nil {
				t.Fatal(err)
			}

			if err = f.Close(); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func BenchmarkFullBodyAlexSquare(b *testing.B) {
	rawSkin := skin.GetDefaultSkin(true)

	for n := 0; n < b.N; n++ {
		skin.RenderBody(rawSkin, skin.Options{
			Scale:   defaultBenchmarkRenderScale,
			Overlay: true,
			Slim:    true,
			Square:  true,
		})
	}
}

func TestFullBodyRendersRightSleeveTop(t *testing.T) {
	// Literal coordinates of the top of the right sleeve in the skin layout, independent of the part constants
	sleeveTops := map[bool]image.Rectangle{
		false: image.Rect(44, 32, 48, 36),
		true:  image.Rect(44, 32, 47, 36),
	}

	for slim, sleeveTop := range sleeveTops {
		rawSkin := cloneDefaultSkin(slim)

		fillRect(rawSkin, sleeveTop, testMarkerColor)

		output := skin.RenderBody(rawSkin, skin.Options{Scale: 1, Overlay: true, Slim: slim})

		if countColor(output, testMarkerColor) == 0 {
			t.Errorf("top of the right sleeve is missing from the render (slim=%t)", slim)
		}

		output = skin.RenderBody(rawSkin, skin.Options{Scale: 1, Overlay: false, Slim: slim})

		if countColor(output, testMarkerColor) != 0 {
			t.Errorf("top of the right sleeve was rendered with the overlay disabled (slim=%t)", slim)
		}
	}
}

func TestFullBodySleeveFloatsAroundArm(t *testing.T) {
	// Literal coordinates of the right side of the right sleeve in the skin layout, independent of the part constants
	sleeveRight := image.Rect(40, 36, 44, 48)

	for _, slim := range []bool{false, true} {
		rawSkin := cloneDefaultSkin(slim)

		fillRect(rawSkin, sleeveRight, testMarkerColor)

		withOverlay := skin.RenderBody(rawSkin, skin.Options{Scale: 8, Overlay: true, Slim: slim})
		withoutOverlay := skin.RenderBody(rawSkin, skin.Options{Scale: 8, Overlay: false, Slim: slim})

		if withOverlay.Bounds() != withoutOverlay.Bounds() {
			t.Fatalf("render with the overlay is %s, but %s without it (slim=%t)", withOverlay.Bounds().Size(), withoutOverlay.Bounds().Size(), slim)
		}

		if countColorOutside(withOverlay, withoutOverlay, testMarkerColor) == 0 {
			t.Errorf("right sleeve does not extend past the arm (slim=%t)", slim)
		}
	}
}

func TestFullBodyKeepsSizeForSlimSkins(t *testing.T) {
	regular := skin.RenderBody(skin.GetDefaultSkin(false), skin.Options{Scale: 8, Overlay: true, Slim: false})
	slim := skin.RenderBody(skin.GetDefaultSkin(true), skin.Options{Scale: 8, Overlay: true, Slim: true})

	if regular.Bounds() != slim.Bounds() {
		t.Errorf("render of a regular skin is %s, but %s for a slim skin", regular.Bounds().Size(), slim.Bounds().Size())
	}
}

func TestFullBodyRightArmTopOrientation(t *testing.T) {
	// Literal coordinates of the back corners of the top of the right arm in the skin layout, the left of the texture
	// being the outer (right) side of the arm
	outerCorner := image.Rect(44, 16, 45, 17)
	innerCorner := image.Rect(47, 16, 48, 17)
	rawSkin := cloneDefaultSkin(false)

	fillRect(rawSkin, outerCorner, testMarkerColor)
	fillRect(rawSkin, innerCorner, testOtherColor)

	output := skin.RenderBody(rawSkin, skin.Options{Scale: 8, Overlay: false})

	// The outer side of the right arm faces the viewer's left
	if outer, inner := colorBounds(output, testMarkerColor), colorBounds(output, testOtherColor); outer.Min.X >= inner.Min.X {
		t.Errorf("top of the right arm is mirrored (outer corner at %s, inner corner at %s)", outer, inner)
	}
}
