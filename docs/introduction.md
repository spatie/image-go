---
title: Introduction
weight: 1
---

Image manipulation doesn't have to be hard. This Go package makes it easy to apply common manipulations to images like resizing, cropping and adding effects.

For all available manipulations, please see the [overview](/docs/image-go/v1/image-manipulations/overview).

## Quick examples

For all the examples in this documentation we'll use this photo of New York:

![Example image](../images/example.jpg)

Load an image, apply manipulations and return the save error to your caller:

```go
func thumbnail(ctx context.Context) error {
    photo, err := image.Load(ctx, "example.jpg")
    if err != nil {
        return err
    }
    return photo.Fit(image.Crop, 400, 400).Save("thumbnail.jpg")
}
```

Import `context` and `github.com/spatie/image-go`. Pass the caller's context to propagate cancellation to image processing and optimization. The examples below start with a loaded `photo` and belong inside a function returning `error`.

### Sepia and blur

By chaining multiple manipulation methods together we can quickly add an effect to our image:

```go
return photo.Sepia().Blur(50).Save("")
```

### Cropping the Starbucks storefront

The `ManualCrop` method allows you to crop specific parts of an image:

```go
return photo.ManualCrop(600, 400, 20, 620).Save("")
```

### Converting a transparent PNG to JPG

The image is converted to JPG by saving it with the correct file extension:

```go
return photo.Background("lightblue").
    Fit(image.Fill, 500, 300).
    Border(15, image.BorderExpand, "007698").
    Save("example.jpg")
```

The sample photo and reference illustrations are from the PHP documentation. Exact filtering and text rendering can vary with ImageMagick's version and delegates.
