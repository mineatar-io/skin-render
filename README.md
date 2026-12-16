# skin-render

A fast and configurable library for rendering Minecraft skins. It renders the player model from any angle, in 3D with or without perspective, or as flat images of any of its sides, and the whole body, the head alone or any set of its parts. The overlay floats above the body as it does in the game, and the player can be posed, shaded and antialiased. This library is used in production for [mineatar.io](https://mineatar.io).

## Installation

```sh
go get github.com/mineatar-io/skin-render/v3
```

## Usage

A skin is prepared once with `skin.New`, then rendered any number of times, from any number of goroutines.

```go
img, err := png.Decode(file)

if err != nil {
	return err
}

// Slim is whether the skin is worn by the slim player model (Alex) rather than the regular one (Steve)
s, err := skin.New(img, skin.SkinOptions{Slim: slim})

if err != nil {
	return err
}

face := s.RenderFace(skin.Options{Scale: 8})
body := s.RenderBody(skin.Options{Scale: 8, Shading: 0.5, Antialias: 4})
```

Every render returns an `*image.NRGBA` sized to fit the player.

## Views

A `skin.View` is what a render shows: which parts of the player are drawn, and the angle they are seen from. The render methods use these views.

Method              | View            | Result
------------------- | --------------- | ------
`RenderFace()`      | `FaceView`      | ![Face](https://api.mineatar.io/face/c06f89064c8a49119c29ea1dbd1aab82?scale=8)
`RenderHead()`      | `HeadView`      | ![Head](https://api.mineatar.io/head/c06f89064c8a49119c29ea1dbd1aab82?scale=6)
`RenderBody()`      | `BodyView`      | ![Body](https://api.mineatar.io/body/full/c06f89064c8a49119c29ea1dbd1aab82?scale=6)
`RenderFrontBody()` | `FrontBodyView` | ![Front](https://api.mineatar.io/body/front/c06f89064c8a49119c29ea1dbd1aab82?scale=6)
`RenderBackBody()`  | `BackBodyView`  | ![Back](https://api.mineatar.io/body/back/c06f89064c8a49119c29ea1dbd1aab82?scale=6)
`RenderLeftBody()`  | `LeftBodyView`  | ![Left](https://api.mineatar.io/body/left/c06f89064c8a49119c29ea1dbd1aab82?scale=6)
`RenderRightBody()` | `RightBodyView` | ![Right](https://api.mineatar.io/body/right/c06f89064c8a49119c29ea1dbd1aab82?scale=6)

Any other view is rendered with `Render`:

```go
// The head isometrically, seen from above its front and left side
s.Render(skin.View{Parts: skin.Head, Yaw: -45, Pitch: skin.IsometricPitch}, opts)

// The head, torso and arms from behind, with perspective
s.Render(skin.View{Parts: skin.Head | skin.Torso | skin.RightArm | skin.LeftArm, Yaw: 160, Pitch: 10, FieldOfView: 60}, opts)

// A flat image of the top of the head
s.Render(skin.View{Parts: skin.Head, Pitch: 90, Flat: true}, opts)
```

Field         | Description
------------- | -----------
`Parts`       | The parts drawn, any of `Head`, `Torso`, `RightArm`, `LeftArm`, `RightLeg` and `LeftLeg`. Zero draws every part.
`Yaw`         | The horizontal angle the player is seen from, in degrees: 0 looks at their front, 90 at their right side, 180 at their back and 270 at their left side.
`Pitch`       | The vertical angle the player is seen from, in degrees: positive values look down at them, negative values up at them.
`FieldOfView` | The angle a camera close to the player sees, in degrees, which draws nearer parts larger. Zero draws an orthographic projection.
`Flat`        | Draws the overlay on the base layer instead of floating above it, and sizes the image so that the front, back and sides have the same size. Straight at a side of the player, it renders a flat image of it.

## Options

`skin.Options` are how a render draws the player, whatever the view. The zero value draws the overlay of every part at a scale of 1, without shading or antialiasing, on a transparent background.

Field         | Description
------------- | -----------
`Scale`       | The size of a skin pixel in the image, in pixels. Flat views line up with the pixels at whole scales.
`HideOverlay` | The parts whose overlay is hidden, such as `skin.Head` for the hat, or `skin.AllParts`.
`Pose`        | How the head, arms and legs are turned, see below.
`Shading`     | Darkens the sides facing away from the light, from 0 for none to 1 for the shading the game gives blocks.
`Antialias`   | Smooths edges by averaging this many samples along each axis of every pixel, up to 8.
`Background`  | The color drawn behind the player. Nil leaves it transparent.
`Padding`     | The space left around the player, in pixels.
`Square`      | Makes the image square, with the player in the middle.

### Poses

Every part of a `skin.Pose` is a `skin.Rotation` around its joint, in degrees. `Pitch` swings it forward (the head looks up), `Yaw` turns it to the player's left, and `Roll` raises an arm or leg out to its side.

```go
walking := skin.Options{
	Scale: 8,
	Pose: skin.Pose{
		Head:     skin.Rotation{Yaw: 20},
		RightArm: skin.Rotation{Pitch: 30},
		LeftArm:  skin.Rotation{Pitch: -30},
		RightLeg: skin.Rotation{Pitch: -30},
		LeftLeg:  skin.Rotation{Pitch: 30},
	},
}

s.RenderBody(walking)
```

## Skins

`skin.New` reads 64x64 skins and legacy 64x32 ones, and prepares them the way the game does: a legacy skin gets a left arm and left leg mirrored from its right ones, and its overlay is cleared if it has no transparent pixel; the base layer is made fully opaque; and the overlay's nearly transparent pixels are discarded. `Skin.Image` returns the skin as prepared.

`skin.SkinOptions` are how a skin is prepared: `Slim` is whether it is worn by the slim player model, whose arms are 3 skin pixels wide instead of 4.

`skin.Default` returns the default skin of a player model, Steve or Alex, and `skin.IsSlimFromUUID` tells which of the two a player wears by default.

## Performance

A render allocates only the image it returns, reusing its other buffers through a pool. Flat views at whole scales are drawn at a scale of 1 and enlarged, which costs little more than writing their pixels. Antialiasing multiplies both the time and the memory a render takes by the square of its samples.

On a virtual machine with an Intel Xeon E5-2697 v4 and Go 1.27, rendering a skin with an overlay at a scale of 8 takes these times, the medians of 10 runs of the benchmarks:

View                                        | Options                         | Time
------------------------------------------- | ------------------------------- | ----
`FaceView`                                  |                                 | 22 µs
`HeadView`                                  |                                 | 400 µs
`BodyView`                                  |                                 | 1.5 ms
`FrontBodyView`                             |                                 | 140 µs
`LeftBodyView`                              |                                 | 130 µs
`View{Yaw: 30, Pitch: 20}`                  |                                 | 1.6 ms
`View{Yaw: 30, Pitch: 20, FieldOfView: 60}` |                                 | 1.7 ms
`BodyView`                                  | `Pose` turning an arm and a leg | 1.5 ms
`BodyView`                                  | `Shading: 1`                    | 1.7 ms
`BodyView`                                  | `Antialias: 4`                  | 19 ms

At that scale, a render allocates 16 KiB for the face, 48 KiB for the head and 128 KiB for the body. Preparing a skin with `skin.New` takes 46 µs.

Run the benchmarks with `make bench`, and set `RENDER_SCALE` to benchmark another scale than 8.

## Command-line tool

```sh
go run ./cmd/skin-render -view head -yaw -30 -pitch 25 -scale 12 -shading 0.5 -antialias 4 -o head.png skin.png
```

Run it with `-h` to list every flag.

## Upgrading from v2

Version 3 is a rewrite. The render functions are now methods of a skin prepared once with `skin.New`, whose `SkinOptions` take the player model instead of `Options.Slim`:

```go
// v2
img := skin.RenderBody(skinImage, skin.Options{Scale: 8, Overlay: true, Slim: slim, Square: true})

// v3
s, err := skin.New(skinImage, skin.SkinOptions{Slim: slim})

if err != nil {
	return err
}

img := s.RenderBody(skin.Options{Scale: 8, Square: true})
```

- The overlay is drawn unless hidden with `HideOverlay: skin.AllParts`.
- `GetDefaultSkin(slim)` became `Default(skin.SkinOptions{Slim: slim})`, which is ready to render. Its `Image()` is the texture as prepared for rendering, whose unused areas are opaque, so it is not a copy of the original Steve or Alex PNG.
- The 3D views use a true orthographic camera, in which every axis is foreshortened, so isometric renders are about 18% smaller than in v2 at the same scale. Flat views are unchanged.
- The rectangles of the parts of a skin and their getters (`HeadTop`, `GetRightArmTop`, `PartsList` and the like) were removed, along with `IsOldSkin`, since `New` handles legacy skins.

## Credit

- [LapisBlue/Lapitar](https://github.com/LapisBlue/Lapitar), for telling which default skin a UUID wears
- `oakar258` in the [Minecraft Wiki Discord server](https://minecraft.fandom.com/wiki/Minecraft_Wiki:Discord), for help on how the game scales and draws the overlay

## License

[MIT License](https://github.com/mineatar-io/skin-render/blob/main/LICENSE)
