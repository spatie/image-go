---
title: Saving images
weight: 2
---

Calling `Save("")` applies all manipulations to your original image file:

```go
return photo.Sepia().Save("")
```

To save the image as a copy in a new location, pass an output path:

```go
return photo.Sepia().Save("sepia-example.jpg")
```

## Saving in a different image format

To save your image in a different format, change the extension in your output path:

```go
return photo.Save("example.png")
```

`Format("webp")` explicitly selects a format regardless of extension. See [supported formats](/docs/image-go/v1/formats). Encoding finishes before the destination is opened. A write or optimizer failure is returned, but saving is not an atomic filesystem transaction. On optimizer failure, the encoded file may already exist.

## Changing JPEG quality

By calling `Quality` you can specify encoder quality in percent. The argument is an integer from `0` to `100`, with a default of `90`:

```go
return photo.Quality(20).Save("")
```

ImageMagick also applies quality to formats such as WebP. Lossless formats may interpret quality as compression effort instead of visual quality. Unsupported formats return an error.
