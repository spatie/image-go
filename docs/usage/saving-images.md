---
title: Saving images
weight: 2
---

Calling `Save("")` applies all manipulations to your original image file:

```go
func savePhoto(photo *image.Image) error {
    return photo.Sepia().Save("")
}
```

To save the image as a copy in a new location, pass an output path:

```go
func saveCopy(photo *image.Image) error {
    return photo.Sepia().Save("sepia-example.jpg")
}
```

## Saving in a different image format

To save your image in a different format, change the extension in your output path:

```go
func savePNG(photo *image.Image) error {
    return photo.Save("example.png")
}
```

You can find the [supported image formats here](/docs/image-go/v1/formats).

## Changing JPEG quality

By calling `Quality` you can specify encoder quality in percent. The argument is an integer from `0` to `100`, with a default of `90`:

```go
func saveLowerQuality(photo *image.Image) error {
    return photo.Quality(20).Save("")
}
```

ImageMagick also applies quality to formats such as WebP. Lossless formats may interpret quality as compression effort instead of visual quality. Unsupported formats return an error.
