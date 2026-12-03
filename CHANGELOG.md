# Changelog

## v0.1.1

- Bound inherited output-pipe waits when an ImageMagick delegate outlives its parent process, including after context cancellation.
- Add regression coverage and document process lifetime limits.

## v0.1.0

- Initial Go port of Spatie Image with ImageMagick 7 execution.
- Fluent resizing, fit modes, anchored and focal crops, canvas changes, borders, rotation, flips, adjustments and effects.
- Watermarks with independent percentage units, alpha and source preservation, plus font-aware text wrapping.
- File and byte loading, automatic EXIF orientation, pixel and metadata reads, encoding and base64 output.
- Replaceable drivers and save-time optimizers, with the released Image Optimizer Go dependency.
- PHP-structured documentation and cross-platform CI with patch-only release checks.
