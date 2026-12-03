---
title: Effects
weight: 6
---

## Blur

The `Blur` method blurs the image. It accepts a value between `0` and `100`:

```go
func blur(photo *image.Image) error {
    return photo.Blur(50).Err()
}
```

## Pixelate

The `Pixelate` method pixelates the image. It accepts a block scale between `0` and `100`. Zero leaves the image unchanged:

```go
func pixelate(photo *image.Image) error {
    return photo.Pixelate(50).Err()
}
```

## Greyscale

The `Greyscale` method converts the image to greyscale:

```go
func greyscale(photo *image.Image) error {
    return photo.Greyscale().Err()
}
```

## Sepia

The `Sepia` method adds a sepia filter:

```go
func sepia(photo *image.Image) error {
    return photo.Sepia().Err()
}
```

## Sharpen

The `Sharpen` method sharpens the image. It accepts a value between `0` and `100`. Zero leaves the image unchanged:

```go
func sharpen(photo *image.Image) error {
    return photo.Sharpen(40).Err()
}
```

Effects are applied immediately in call order. The image dimensions remain unchanged.
