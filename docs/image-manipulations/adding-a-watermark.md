---
title: Adding a watermark
weight: 8
---

Using `Watermark` you can position and add a watermark. By default, it is placed in the bottom right corner:

```go
mark, err := image.Load(ctx, "watermark.png")
if err != nil {
    return err
}
photo.Watermark(mark, image.WatermarkOptions{})
```

The watermark source is not mutated. Its optimizer is not run.

## Watermark position

Pass the desired position to change placement:

```go
photo.Watermark(mark, image.WatermarkOptions{Position: image.Center})
```

## Watermark padding

Use `PaddingX` and `PaddingY` for the distance from the watermark to the image edges. Values are pixels by default, or percentages of the base width and height:

```go
photo.Watermark(mark, image.WatermarkOptions{
    PaddingX: 10,
    PaddingY: 10,
    PaddingUnit: image.Percent,
})
```

At center positions offsets translate the watermark. At edges they move it inward.

## Watermark size

Set width and height with independent pixel or percentage units:

```go
photo.Watermark(mark, image.WatermarkOptions{
    Position: image.Top,
    Width: 100, WidthUnit: image.Percent,
    Height: 50, HeightUnit: image.Percent,
})
```

The watermark keeps its aspect ratio by default. An omitted dimension is derived from the other. Omit both to keep its original size. Percentage values must be between `0` and `100`.

### Watermark fit resize

Set `Fit` to any [fit method](/docs/image-go/v1/image-manipulations/resizing-images):

```go
photo.Watermark(mark, image.WatermarkOptions{
    Position: image.Top,
    Width: 100, WidthUnit: image.Percent,
    Height: 50, HeightUnit: image.Percent,
    Fit: image.Stretch,
})
```

## Watermark opacity

Set `Alpha` to a pointer to an opacity percentage between `0` and `100`. An omitted value is fully opaque. A pointer allows zero to mean fully transparent:

```go
alpha := 50
photo.Watermark(mark, image.WatermarkOptions{Alpha: &alpha})
```

`Insert(mark, image.Center, 0, 0, 100)` places an image without resizing. `Overlay(bottom, top, x, y)` replaces the receiver's pixels with the bottom image and a centered top image. Neither modifies the source images.
