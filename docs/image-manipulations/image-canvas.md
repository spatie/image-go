---
title: Image canvas
weight: 5
---

## Background

The `Background` method sets the background for transparent images and future canvas growth. It flattens existing transparency against the chosen color:

```go
photo.Background("darkgray")
```

The color can be a name or hexadecimal RGB(A). New images can use `"none"` for a transparent canvas. The default canvas fill and JPEG flattening color is white.

## Border

The `Border` method adds a border with a width, type and color:

```go
photo.Border(15, image.BorderShrink, "007698")
```

### Border types

#### `image.BorderOverlay`

Paints over the image edges without changing dimensions.

#### `image.BorderShrink`

Shrinks the image to fit a uniform border around it. The canvas size stays the same. This may alter the inner image's aspect ratio, unlike PHP's aspect-preserving shrink implementation. A border leaving no image pixels returns an error.

#### `image.BorderExpand`

Adds the border outside the image, expanding each dimension by twice the border width.

## Orientation

The `Orientation` method rotates clockwise by `0`, `90`, `180`, `270` or `-90` degrees:

```go
photo.Orientation(180)
```

Passing no angle applies EXIF orientation. `Load` and `FromBytes` already normalize all eight EXIF transforms, so calling this again does not rotate the image twice.

## Flip

Flip or mirror an image horizontally, vertically or both:

```go
photo.Flip(image.Horizontal)
photo.Flip(image.Vertical)
photo.Flip(image.Both)
```

## Resizing the canvas

Change the canvas without scaling the image. The position anchors the existing content:

```go
photo.ResizeCanvas(500, 300, image.Center, false)
photo.ResizeCanvas(-20, 40, image.TopLeft, true)
```

Relative dimensions add to the current size and may be negative. Absolute zero dimensions keep the original dimension. The resulting dimensions must be positive.
