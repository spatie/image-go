---
title: Retrieving properties
weight: 3
---

You can retrieve the width and height of an image:

```go
func printSize(photo *image.Image) error {
    size, err := photo.Size()
    if err != nil {
        return err
    }
    fmt.Println(size.Width, size.Height)
    return nil
}
```

Import `fmt` and `github.com/spatie/image-go`.
