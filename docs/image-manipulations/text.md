---
title: Adding text
weight: 9
---

Using `Text` you can position and add text. By default, it is placed in the top left corner:

```go
photo.Text("Hello there!", image.TextOptions{FontSize: 24})
```

## Text position

Use `X` and `Y` to set the text layer's top-left pixel position. `Angle` rotates that layer clockwise:

```go
photo.Text("Hello there!", image.TextOptions{FontSize: 24, X: 10, Y: 10})
```

Unlike PHP Imagick's baseline coordinates, this API uses the top left of the rendered text layer.

## Font size

Set `FontSize` in pixels. A positive size is required:

```go
photo.Text("Hello there!", image.TextOptions{FontSize: 100})
```

## Font color

Set `Color` to a name or hexadecimal RGB(A). The default is black:

```go
photo.Text("Hello there!", image.TextOptions{FontSize: 24, Color: "007698"})
```

## Font family

Use `FontPath` for a portable font choice. An empty path uses ImageMagick's configured default font, which may not exist on a minimal server:

```go
photo.Text("Hello there!", image.TextOptions{FontSize: 24, FontPath: "fonts/arial.ttf"})
```

Font paths are trusted application configuration. Text is treated literally, without ImageMagick property expansion or indirect file reads.

## Wrapping text

Use `Width` to define a maximum line width in pixels. Text wraps on word boundaries using measured font widths. Existing newlines remain, and individual long words are not split:

```go
options := image.TextOptions{FontSize: 24, FontPath: "fonts/arial.ttf", Width: 500}
photo.Text("Hello there! This is a long piece of text that we should wrap.", options)
wrapped, err := photo.WrapText("Hello there! This is another line.", options)
```
