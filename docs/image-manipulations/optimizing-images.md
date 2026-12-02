---
title: Optimizing images
weight: 3
---

## Requirements

Optimization is performed by the released [spatie/image-optimizer-go](https://github.com/spatie/image-optimizer-go) package. It assumes optimization tools such as Jpegoptim and Pngquant are present on your system. See that package's requirements for the tools relevant to your formats.

## How to use

To shave off some kilobytes, call `Optimize` before saving:

```go
return photo.Optimize().Save("example-optimized.jpg")
```

No matter where or how many times you call `Optimize` in the chain, it runs once after the final encoding on each `Save`. In-memory `Encode` and `Base64` do not run file optimizers.

## Customizing the optimization

Use `OptimizeWith` to supply an optimizer implementing `Optimize(context.Context, string) error`. This boundary accepts an adapter around a configured Image Optimizer Go chain, or your own implementation. The path is the final encoded destination file. The image's context carries cancellation.

Repeated `OptimizeWith` calls replace the previous optimizer. Optimizer failures are returned from `Save`, but the encoded destination may already exist. Set the optimizer to `nil` to disable it.
