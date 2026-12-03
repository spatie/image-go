---
title: Supported formats
weight: 4
---

# Supported formats

The following image formats can be encoded by the package when your ImageMagick installation supports them:

| Format | Notes |
| --- | --- |
| JPEG | Transparency is flattened against the configured background, white by default |
| PNG | Lossless encoding with alpha |
| GIF | First frame only |
| WebP | Requires WebP delegates |
| AVIF | Requires AVIF/HEIC delegates |
| HEIC | Requires HEIC delegates |
| TIFF | Requires TIFF delegates |
| BMP | Bitmap output |

Run `magick -list format` to check your installation.

Loading uses the first frame of an animated or multipage image. Unlike PHP's Imagick driver, Go does not preserve animations. EXIF orientation is applied automatically.
