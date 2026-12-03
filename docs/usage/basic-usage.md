---
title: Basic usage
weight: 1
---

## Loading the image

Load an image by calling `Load` and passing in the local path:

```go
func loadPhoto(ctx context.Context) (*image.Image, error) {
    return image.Load(ctx, "example.jpg")
}
```

Use `FromBytes(ctx, data)` to decode bytes. Both apply EXIF orientation automatically. Use `New(ctx, width, height, "none")` to create a transparent canvas, or pass a background color.

## Selecting a driver

By default, the ImageMagick 7 driver will be used:

```go
func loadPhoto(ctx context.Context) (*image.Image, error) {
    return image.Load(ctx, "example.jpg",
        image.WithDriver(image.MagickDriver{Binary: "/usr/local/bin/magick"}),
    )
}
```

It's also possible to pass an implementation of `Driver` directly. Build your own driver or embed `MagickDriver`. Implement `Execute(context.Context, []byte, ...string) ([]byte, error)` using ImageMagick-compatible arguments and image bytes as input and output.

## Applying manipulations

Any of the [image manipulations](/docs/image-go/v1/image-manipulations/overview) can be applied to the loaded `Image`. All manipulation methods can be chained:

```go
func addEffects(photo *image.Image) error {
    return photo.Sepia().Blur(50).Save("")
}
```

Every manipulation runs in call order. Calling a manipulation more than once applies it more than once:

```go
func lowerBrightness(photo *image.Image) error {
    return photo.Brightness(-40).Brightness(-20).Save("")
}
```

The first error is returned by `Err()`, `Save` or readers such as `Size`. Use `Clone()` when you need an independently editable copy.

## Saving the image

Calling `Save` saves the modifications to the specified file:

```go
func saveThumbnail(photo *image.Image) error {
    return photo.Width(50).Save("modified-example.jpg")
}
```

Pass an empty path to overwrite the original file. A new canvas or byte-loaded image needs an explicit path.

## Retrieve a base64 string

Calling `Base64` returns a base64 string in the requested format:

```go
func encodePhoto(photo *image.Image) (string, error) {
    return photo.Base64("jpeg", true)
}
```

The second argument controls whether the string includes a data URI prefix. Pass `false` to omit it.
