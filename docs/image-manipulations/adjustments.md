---
title: Adjustments
weight: 4
---

## Brightness

The `Brightness` method adjusts the brightness of the image. It accepts a value between `-100` and `100`:

```go
photo.Brightness(-20)
```

## Contrast

The `Contrast` method adjusts the contrast of the image. It accepts a value between `-100` and `100`:

```go
photo.Contrast(20)
```

## Gamma

The `Gamma` method accepts a value between `0.1` and `9.99`. Values greater than one brighten the image:

```go
photo.Gamma(4.1)
```

## Colorize

The `Colorize` method adds signed RGB channel offsets as percentages. Each value must be between `-100` and `100`. Alpha is preserved:

```go
photo.Colorize(100, 0, 0)
```

Filtering results follow ImageMagick and may differ from PHP's GD or Vips drivers. All numeric values must be finite.
