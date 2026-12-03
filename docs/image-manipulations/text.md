---
title: Adding text
weight: 9
---

Using `Text` you can position and add text. By default, it is placed in the top left corner:

```go
func addText(photo *image.Image) error {
    return photo.Text("Hello there!", image.TextOptions{FontSize: 24}).Err()
}
```

## Text position

Use `X` and `Y` to set the text layer's top-left pixel position. `Angle` rotates that layer clockwise:

### Example usage

```go
func positionText(photo *image.Image) error {
    return photo.Text("Hello there!", image.TextOptions{FontSize: 24, X: 10, Y: 10}).Err()
}
```

Unlike PHP Imagick's baseline coordinates, this API uses the top left of the rendered text layer.

## Font size

Set `FontSize` in pixels. A positive size is required:

### Example usage

```go
func sizeText(photo *image.Image) error {
    return photo.Text("Hello there!", image.TextOptions{FontSize: 100}).Err()
}
```

## Font color

Set `Color` to a name or hexadecimal RGB(A). The default is black:

### Example usage

```go
func colorText(photo *image.Image) error {
    return photo.Text("Hello there!", image.TextOptions{FontSize: 24, Color: "007698"}).Err()
}
```

## Font family

Use `FontPath` for a portable font choice. An empty path uses ImageMagick's configured default font, which may not exist on a minimal server:

### Example usage

```go
func selectFont(photo *image.Image) error {
    return photo.Text("Hello there!", image.TextOptions{FontSize: 24, FontPath: "fonts/arial.ttf"}).Err()
}
```

Font paths are trusted application configuration. Text is treated literally, without ImageMagick property expansion or indirect file reads.

## Wrapping text

Use `Width` to define a maximum line width in pixels. Text wraps on word boundaries using measured font widths. Existing newlines remain, and individual long words are not split:

### Example usage

```go
func wrapText(photo *image.Image) error {
    options := image.TextOptions{FontSize: 24, FontPath: "fonts/arial.ttf", Width: 1000}
    return photo.Text("Hello there! This is a long piece of text that we should wrap.", options).Err()
}
```
