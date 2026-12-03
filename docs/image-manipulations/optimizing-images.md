---
title: Optimizing images
weight: 3
---

## Requirements

Optimization is performed by the released [spatie/image-optimizer-go](https://github.com/spatie/image-optimizer-go) package. It assumes optimization tools such as Jpegoptim and Pngquant are present on your system. See that package's requirements for the tools relevant to your formats.

## How to use

To shave off some kilobytes, call `Optimize` before saving:

```go
func optimize(photo *image.Image) error {
    return photo.Optimize().Save("example-optimized.jpg")
}
```

No matter where or how many times you call `Optimize` in the chain, it runs once after the final encoding on each `Save`. In-memory `Encode` and `Base64` do not run file optimizers.

## Customizing the optimization

Use `OptimizeWith` to supply an optimizer implementing `Optimize(context.Context, string) error`. A configured Image Optimizer Go chain satisfies this interface directly:

```go
import (
    "time"
    imageoptimizer "github.com/spatie/image-optimizer-go"
)

func optimize(photo *image.Image) error {
    chain := imageoptimizer.NewChain(
        imageoptimizer.Jpegoptim.WithOptions("--strip-all", "--all-progressive", "-m85"),
    )
    chain.Timeout = 90 * time.Second
    chain.Throws = true
    return photo.OptimizeWith(chain).Save("")
}
```

The default timeout is 60 seconds per optimizer. Adjusting this may be necessary when working with large images. Set `Throws = true` to return optimizer failures instead of logging and continuing.
