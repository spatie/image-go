---
title: Installation and setup
weight: 3
---

## Basic installation

Requires Go 1.27 or newer. You can install this package using:

```sh
go get github.com/spatie/image-go@v0.1.1
```

## Installing ImageMagick

Install [ImageMagick 7](https://imagemagick.org/script/download.php) for your platform and make sure `magick -version` succeeds. On macOS you can use `brew install imagemagick`. On Windows use the official installer and add its directory to PATH. On Linux use an ImageMagick 7 distribution or build. Some distributions ship only ImageMagick 6, which is not the default driver.

This port uses the command-line image engine rather than PHP's Imagick, GD or Vips bindings. It requires no CGo. Use `image.WithDriver(image.MagickDriver{Binary: "/path/to/magick"})` to select a binary. Applications can implement `image.Driver` for custom execution, logging or sandboxing. The driver protocol uses MIFF pixel streams and ImageMagick-compatible arguments.

Supported formats depend on your installed delegates. Optimization is optional and uses the released [Image Optimizer Go package](https://github.com/spatie/image-optimizer-go), with its own external tools.

For untrusted uploads, configure ImageMagick's [security policy](https://imagemagick.org/script/security-policy.php), including resource limits and allowed coders. Keep fonts, color expressions and `Transform` arguments under application control. Do not enable remote delegates just to process uploaded images.
