package skin_test

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"strconv"
	"testing"

	"github.com/mineatar-io/skin-render/v2"
)

var (
	writeRenders                = os.Getenv("WRITE_RENDERS") == "true"
	defaultBenchmarkRenderScale = 4
)

func init() {
	if v := os.Getenv("RENDER_SCALE"); len(v) > 0 {
		value, err := strconv.ParseUint(v, 10, 32)

		if err != nil {
			panic(err)
		}

		defaultBenchmarkRenderScale = int(value)
	}
}

func TestFaceSteve(t *testing.T) {
	rawSkin := skin.GetDefaultSkin(false)

	for i := 0; i <= 6; i++ {
		scale := 1 << i

		output := skin.RenderFace(rawSkin, skin.Options{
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
			f, err := os.Create(fmt.Sprintf("face_steve_test_%d.png", scale))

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

func BenchmarkFaceSteve(b *testing.B) {
	rawSkin := skin.GetDefaultSkin(false)

	for n := 0; n < b.N; n++ {
		skin.RenderFace(rawSkin, skin.Options{
			Scale:   defaultBenchmarkRenderScale,
			Overlay: true,
			Slim:    false,
			Square:  false,
		})
	}
}

func TestFaceAlex(t *testing.T) {
	rawSkin := skin.GetDefaultSkin(true)

	for i := 0; i <= 6; i++ {
		scale := 1 << i

		output := skin.RenderFace(rawSkin, skin.Options{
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
			f, err := os.Create(fmt.Sprintf("face_alex_test_%d.png", scale))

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

func BenchmarkFaceAlex(b *testing.B) {
	rawSkin := skin.GetDefaultSkin(true)

	for n := 0; n < b.N; n++ {
		skin.RenderFace(rawSkin, skin.Options{
			Scale:   defaultBenchmarkRenderScale,
			Overlay: true,
			Slim:    true,
			Square:  false,
		})
	}
}

func TestFaceSubImage(t *testing.T) {
	// A skin whose bounds do not start at (0, 0) must render the same as the skin itself
	rawSkin := skin.GetDefaultSkin(false)
	canvas := image.NewNRGBA(image.Rect(0, 0, 128, 128))

	draw.Draw(canvas, image.Rect(32, 32, 96, 96), rawSkin, image.Point{}, draw.Src)

	expected := skin.RenderFace(rawSkin, skin.Options{Scale: 1, Overlay: true})
	output := skin.RenderFace(canvas.SubImage(image.Rect(32, 32, 96, 96)), skin.Options{Scale: 1, Overlay: true})

	if !bytes.Equal(expected.Pix, output.Pix) {
		t.Fatal("rendering a sub-image produced a different result")
	}
}

func TestIsSlimFromUUID(t *testing.T) {
	tests := []struct {
		uuid     string
		expected bool
	}{
		{"c06f89064c8a49119c29ea1dbd1aab82", false},
		{"c06f8906-4c8a-4911-9c29-ea1dbd1aab82", false},
		{"6ab4317889fd490597f60f67d9d76fd9", true},
		{"6AB4317889FD490597F60F67D9D76FD9", true},
		{"6ab43178-89fd-4905-97f6-0f67d9d76fd9", true},
		{"", false},
		{"6ab43178", false},
		{"zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz", false},
	}

	for _, test := range tests {
		if result := skin.IsSlimFromUUID(test.uuid); result != test.expected {
			t.Errorf("IsSlimFromUUID(%q) = %t, expected %t", test.uuid, result, test.expected)
		}
	}
}
