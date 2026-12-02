---
title: Colors
weight: 4
---

## Picking a color

The `PickColor` method allows you to pick the color of a pixel at a given coordinate:

```go
rgba, err := photo.PickColor(10, 20)
```

It returns `[4]byte{red, green, blue, alpha}` with all channels in `0` to `255`. This replaces PHP's multiple return formats with a single typed representation. Coordinates outside the image return an error.

You can format a hex RGB string using `fmt.Sprintf("#%02x%02x%02x", rgba[0], rgba[1], rgba[2])`. Use `color.NRGBA{R: rgba[0], G: rgba[1], B: rgba[2], A: rgba[3]}` for Go's standard image APIs.

Color arguments accept named ImageMagick colors and hexadecimal RGB(A), with or without a leading `#`. Use `"none"` for transparency where supported. Color expressions are application configuration, not arbitrary upload data.
