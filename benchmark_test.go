package skin_test

import (
	"image"
	"os"
	"strconv"
	"testing"

	"github.com/mineatar-io/skin-render/v3"
)

var (
	// benchmarkScale is the scale of the renders benchmarked, which RENDER_SCALE overrides
	benchmarkScale float64 = 8
)

func init() {
	if value := os.Getenv("RENDER_SCALE"); len(value) > 0 {
		scale, err := strconv.ParseFloat(value, 64)

		if err != nil {
			panic(err)
		}

		benchmarkScale = scale
	}
}

func BenchmarkNew(b *testing.B) {
	img := skin.Default(skin.SkinOptions{}).Image()

	for b.Loop() {
		if _, err := skin.New(img, skin.SkinOptions{}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRender(b *testing.B) {
	benchmarks := []struct {
		name string
		view skin.View
		opts skin.Options
	}{
		{"Face", skin.FaceView, skin.Options{}},
		{"Head", skin.HeadView, skin.Options{}},
		{"Body", skin.BodyView, skin.Options{}},
		{"FrontBody", skin.FrontBodyView, skin.Options{}},
		{"LeftBody", skin.LeftBodyView, skin.Options{}},
		{"BodyAngled", skin.View{Yaw: 30, Pitch: 20}, skin.Options{}},
		{"BodyPerspective", skin.View{Yaw: 30, Pitch: 20, FieldOfView: 60}, skin.Options{}},
		{"BodyPosed", skin.BodyView, skin.Options{Pose: skin.Pose{RightArm: skin.Rotation{Pitch: 40}, LeftLeg: skin.Rotation{Pitch: 30}}}},
		{"BodyShaded", skin.BodyView, skin.Options{Shading: 1}},
		{"BodyAntialiased", skin.BodyView, skin.Options{Antialias: 4}},
	}

	// The default skins have no overlay, which most other skins have
	skins := []struct {
		name string
		skin *skin.Skin
	}{
		{"Steve", skin.Default(skin.SkinOptions{})},
		{"Alex", skin.Default(skin.SkinOptions{Slim: true})},
		{"Overlay", mustNew(b, patternImage(), skin.SkinOptions{})},
	}

	for _, s := range skins {
		for _, benchmark := range benchmarks {
			b.Run(benchmark.name+"/"+s.name, func(b *testing.B) {
				opts := benchmark.opts
				opts.Scale = benchmarkScale

				var img *image.NRGBA

				for b.Loop() {
					img = s.skin.Render(benchmark.view, opts)
				}

				b.ReportMetric(float64(img.Rect.Dx()*img.Rect.Dy()), "pixels")
			})
		}
	}
}
