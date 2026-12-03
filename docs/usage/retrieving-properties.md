---
title: Retrieving properties
weight: 3
---

You can retrieve the width and height of an image:

```go
size, err := photo.Size()
if err != nil {
    return err
}
fmt.Println(size.Width, size.Height, size.AspectRatio())
```

`Exif()` returns a map of ImageMagick's EXIF property names and values. An image without EXIF data returns an empty map. Orientation metadata is normalized when loading the pixels.
