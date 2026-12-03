---
title: Resizing images
weight: 2
---

## Width and height

The width and height of the image can be modified by calling `Width` and `Height` with the desired dimensions in pixels. Both preserve the original aspect ratio by default:

### Example usage

```go
func resize(photo *image.Image) error {
    return photo.Width(250).Height(250).Save("")
}
```

To prevent enlargement, pass `image.PreserveAspectRatio, image.DoNotUpsize` as constraints.

## Resize

To resize both height and width at the same time, use `Resize`. Without constraints it stretches to exact dimensions:

```go
func resize(photo *image.Image) error {
    return photo.Resize(250, 200).Err()
}
```

Pass `image.PreserveAspectRatio` to retain the aspect ratio, or `image.DoNotUpsize` to prevent enlargement.

## Fit

The `Fit` method fits the image within the given width and height using a fit method:

```go
func fit(photo *image.Image) error {
    return photo.Fit(image.Contain, 450, 150).Err()
}
```

#### `image.Contain`

Resizes to fit within the width and height boundaries without cropping, distorting or altering the aspect ratio. Allows enlargement.

#### `image.Max`

Like Contain, but will not increase the size of an image smaller than the output size.

#### `image.Fill`

Like Max, centered on a canvas of the requested dimensions. The remaining space is filled with the background color.

#### `image.Stretch`

Stretches to fit the dimensions exactly, without maintaining the aspect ratio.

#### `image.Crop`

Resizes to fill the boundaries and crops excess image data from the center. The resulting image matches the requested dimensions without distortion.

#### `image.FillMax`

Like Contain, centered on a canvas of the requested dimensions. Unlike Fill, it enlarges small images. Use `Background` to select the fill color:

```go
func fill(photo *image.Image) error {
    return photo.Background("#ff5733").Fit(image.FillMax, 497, 290).Err()
}
```

A zero Fit dimension keeps the corresponding original dimension. Negative dimensions are rejected. To resize the canvas relatively, use `ResizeCanvas` separately.

## Crop

The `Crop` method crops to the given dimensions. Use a position to select which part to keep:

### Example usage

```go
func crop(photo *image.Image) error {
    return photo.Crop(250, 250, image.TopRight).Err()
}
```

Positions are `TopLeft`, `Top`, `TopRight`, `Left`, `Center`, `Right`, `BottomLeft`, `Bottom` and `BottomRight`. Requested dimensions are clamped to the original size.

## Focal crop

The `FocalCrop` method crops around an exact position. The center coordinates are in pixels:

```go
func focalCrop(photo *image.Image) error {
    return photo.FocalCrop(250, 250, 600, 400).Err()
}
```

The crop is clamped to the image bounds. `FocalCropAndResize` instead takes center coordinates in **percent**, from `0` to `100`. It crops to the target aspect ratio around that point and then resizes:

```go
func focalCropAndResize(photo *image.Image) error {
    return photo.FocalCropAndResize(400, 300, 75, 25).Err()
}
```

## Manual crop

`ManualCrop` crops a specific area with pixel offsets:

### Example usage

```go
func manualCrop(photo *image.Image) error {
    return photo.ManualCrop(600, 400, 20, 620).Err()
}
```

Rectangles outside the source image return an error instead of creating transparent or padded pixels.
