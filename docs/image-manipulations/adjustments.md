---
title: Adjustments
weight: 4
---

## Brightness

The `Brightness` method adjusts the brightness of the image. It accepts a value between `-100` and `100`:

```go
func adjustBrightness(photo *image.Image) error {
    return photo.Brightness(-20).Err()
}
```

## Contrast

The `Contrast` method adjusts the contrast of the image. It accepts a value between `-100` and `100`:

```go
func adjustContrast(photo *image.Image) error {
    return photo.Contrast(20).Err()
}
```

## Gamma

The `Gamma` method accepts a value between `0.1` and `9.99`. Values greater than one brighten the image:

```go
func adjustGamma(photo *image.Image) error {
    return photo.Gamma(4.1).Err()
}
```

## Colorize

The `Colorize` method adds signed RGB channel offsets as percentages. Each value must be between `-100` and `100`. Alpha is preserved:

```go
func colorize(photo *image.Image) error {
    return photo.Colorize(100, 0, 0).Err()
}
```

Filtering results follow ImageMagick and may differ from PHP's GD or Vips drivers.
