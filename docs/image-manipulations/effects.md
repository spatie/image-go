---
title: Effects
weight: 6
---

## Blur

The `Blur` method blurs the image. It accepts a value between `0` and `100`:

```go
photo.Blur(50)
```

## Pixelate

The `Pixelate` method pixelates the image. It accepts a block scale between `0` and `100`. Zero leaves the image unchanged:

```go
photo.Pixelate(50)
```

## Greyscale

The `Greyscale` method converts the image to greyscale:

```go
photo.Greyscale()
```

## Sepia

The `Sepia` method adds a sepia filter:

```go
photo.Sepia()
```

## Sharpen

The `Sharpen` method sharpens the image. It accepts a value between `0` and `100`. Zero leaves the image unchanged:

```go
photo.Sharpen(40)
```

Effects are applied immediately in call order. The image dimensions remain unchanged.
