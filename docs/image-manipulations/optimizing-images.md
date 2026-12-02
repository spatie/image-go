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

Use `OptimizeWith` to supply an optimizer implementing `Optimize(context.Context, string) error`. A configured Image Optimizer Go chain satisfies this interface directly:

```go
import (
    "time"
    imageoptimizer "github.com/spatie/image-optimizer-go"
)

chain := imageoptimizer.NewChain(
    imageoptimizer.Jpegoptim.WithOptions("--strip-all", "--all-progressive", "-m85"),
)
chain.Timeout = 90 * time.Second
chain.Throws = true
return photo.OptimizeWith(chain).Save("")
```

The path is the final encoded destination file. The image's context carries cancellation. The default chain uses a 60-second timeout per tool and logs tool failures while continuing. Set `Throws = true` to return those failures, or use `OnError` for custom handling. Parent context cancellation always returns an error.

Repeated `OptimizeWith` calls replace the previous optimizer. Optimizer failures are returned from `Save`, but the encoded destination may already exist. Set the optimizer to `nil` to disable it.
