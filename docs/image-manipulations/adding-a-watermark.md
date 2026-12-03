---
title: Adding a watermark
weight: 8
---

Using `Watermark` you can position and add a watermark. By default, it is placed in the bottom right corner:

```go
func watermark(ctx context.Context, photo *image.Image) error {
    mark, err := image.Load(ctx, "watermark.png")
    if err != nil {
        return err
    }
    return photo.Watermark(mark, image.WatermarkOptions{}).Err()
}
```

The watermark source is not mutated. Its optimizer is not run.

## Watermark position

Pass the desired position to change placement:

### Example usage

```go
func positionWatermark(photo, mark *image.Image) error {
    return photo.Watermark(mark, image.WatermarkOptions{Position: image.Center}).Err()
}
```

## Watermark padding

Use `PaddingX` and `PaddingY` for the distance from the watermark to the image edges. Values are pixels by default, or percentages of the base width and height:

### Example usage

```go
func padWatermark(photo, mark *image.Image) error {
    return photo.Watermark(mark, image.WatermarkOptions{
        PaddingX: 10,
        PaddingY: 10,
        PaddingUnit: image.Percent,
    }).Err()
}
```

At center positions offsets translate the watermark. At edges they move it inward.

## Watermark size

Set width and height with independent pixel or percentage units:

```go
func resizeWatermark(photo, mark *image.Image) error {
    return photo.Watermark(mark, image.WatermarkOptions{
        Position: image.Top,
        Width: 100, WidthUnit: image.Percent,
        Height: 50, HeightUnit: image.Percent,
    }).Err()
}
```

The watermark keeps its aspect ratio by default. An omitted dimension is derived from the other. Omit both to keep its original size. Percentage values must be between `0` and `100`.

### Watermark fit resize

Set `Fit` to any [fit method](/docs/image-go/v1/image-manipulations/resizing-images):

```go
func stretchWatermark(photo, mark *image.Image) error {
    return photo.Watermark(mark, image.WatermarkOptions{
        Position: image.Top,
        Width: 100, WidthUnit: image.Percent,
        Height: 50, HeightUnit: image.Percent,
        Fit: image.Stretch,
    }).Err()
}
```

## Watermark opacity

Set `Alpha` to a pointer to an opacity percentage between `0` and `100`. An omitted value is fully opaque. A pointer allows zero to mean fully transparent:

```go
func fadeWatermark(photo, mark *image.Image) error {
    alpha := 50
    return photo.Watermark(mark, image.WatermarkOptions{Alpha: &alpha}).Err()
}
```
