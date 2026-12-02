---
title: Upgrading
weight: 7
---

## From PHP Image

This package follows PHP Image's page structure and manipulation names, adapted to Go. PHP source is authoritative for behavior. The Rust port helped identify fit semantics, focal-coordinate differences and optimizer timing.

- Use `Load(ctx, path)`, `FromBytes(ctx, data)` or `New(ctx, width, height, background)` and check the returned error.
- Fluent methods mutate an image, retain the first error and return the image. Call `Save` or `Err` to check manipulation errors. Readers return explicit errors.
- `Save("")` overwrites the original path. `Encode` and `Base64` return in-memory data.
- `Size` returns typed width and height. `PickColor` returns an RGBA byte array instead of dynamically selected formats.
- `WithDriver` replaces the execution driver. The built-in driver requires ImageMagick 7 rather than PHP GD, Vips or Imagick extensions. Custom drivers use the ImageMagick-compatible MIFF stream protocol.
- Loading selects the first frame and automatically applies EXIF orientation, including mirror transforms. Animated output is not preserved.
- `FocalCrop` uses pixel centers, as the PHP source does. `FocalCropAndResize` uses percentage centers. There is no zoom argument.
- Watermark height uses `HeightUnit` independently from `WidthUnit`, unlike the current PHP implementation. Watermarks and overlay sources are not mutated.
- `BorderShrink` makes a uniform border by resizing the inner image to the exact remaining rectangle, which can distort its aspect ratio.
- `Text` coordinates refer to the top-left of the text layer rather than a baseline. Filtering and glyph rasterization may vary by engine version.
- Go's filesystem and byte buffers replace PHP's temporary-directory helper. This port does not copy another package's internals.

Source references at the initial port are PHP `spatie/image` commit `39909d963f56d6d2cf2ad7614e3840a3aa9350a8` and Rust `spatie/image-rust` commit `cc834f9`. Fixtures are generated through Go's standard PNG encoder, with the Go regular font from `golang.org/x/image` for portable text tests.

## Release policy

The first release is `v0.1.0`. Later releases advance only the patch version, even for documented breaking changes. Never move a published tag. The website's `v1` documentation alias is independent of the Go module version.
