---
title: Basic usage
weight: 1
---

## Loading the image

Load an image by calling `Load` and passing in the local path:

```go
photo, err := image.Load(ctx, "example.jpg")
if err != nil {
    return err
}
```

Use `FromBytes(ctx, data)` to decode bytes. Both apply EXIF orientation automatically. Use `New(ctx, width, height, "none")` to create a transparent canvas, or pass a background color.

## Selecting a driver

By default, the ImageMagick 7 driver will be used:

```go
photo, err := image.Load(ctx, "example.jpg",
    image.WithDriver(image.MagickDriver{Binary: "/usr/local/bin/magick"}),
)
```

Implement `Driver.Execute(context.Context, []byte, ...string) ([]byte, error)` to replace execution. Input is provided on stdin, output is returned as bytes, and arguments follow ImageMagick syntax. You can embed `MagickDriver` to add logging, limits or sandbox execution. The same driver handles loading, manipulation, text, pixel reads and encoding. No global driver registry is used.

The default driver bounds output-pipe waits to one second after process exit or context cancellation. If a delegate keeps an inherited pipe open, execution returns an error wrapping `exec.ErrWaitDelay` rather than waiting indefinitely. Cancellation stops the direct ImageMagick process, not every descendant it may start. Keep ImageMagick's delegate policy and resource limits appropriate for your inputs.

## Applying manipulations

Any of the [image manipulations](/docs/image-go/v1/image-manipulations/overview) can be applied to the loaded `Image`. All manipulation methods can be chained:

```go
return photo.Sepia().Blur(50).Save("")
```

Every manipulation runs in call order. Calling a manipulation more than once applies it more than once:

```go
return photo.Brightness(-40).Brightness(-20).Save("")
```

The first error stops subsequent processing and is returned by `Err()`, `Save` or readers such as `Size`. Instances are mutable and not safe for concurrent access. Use `Clone()` for an independently editable copy. Overlays and watermarks are not mutated. The driver and optimizer configuration are shared by clones, so custom implementations must follow your application's concurrency requirements.

Use `Transform` for additional trusted ImageMagick operations, for example `photo.Transform("-negate")`.

## Saving the image

Calling `Save` saves the modifications to the specified file:

```go
return photo.Width(50).Save("modified-example.jpg")
```

Pass an empty path to overwrite the original file. A new canvas or byte-loaded image needs an explicit path.

## Retrieve a base64 string

Calling `Base64` returns a base64 string in the requested format:

```go
encoded, err := photo.Base64("jpeg", true)
```

The second argument controls whether the string includes a data URI prefix. `Encode("png")` returns raw encoded bytes. Neither runs the file optimizer.
