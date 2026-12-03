# Manipulate images with an expressive API

[![Latest version](https://img.shields.io/github/v/release/spatie/image-go?style=flat-square)](https://github.com/spatie/image-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/image-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/image-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/image-go.svg)](https://pkg.go.dev/github.com/spatie/image-go)

Image manipulation doesn't have to be hard. Resize, crop, add effects, draw text and place watermarks using a fluent Go API.

## Support us

[<img src="https://spatie.be/github-ad-image/image-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/image-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

Requires Go 1.27 or newer and [ImageMagick 7](https://imagemagick.org/script/download.php), with `magick` on your PATH.

```sh
go get github.com/spatie/image-go@v0.1.1
```

Optional optimization uses [spatie/image-optimizer-go](https://github.com/spatie/image-optimizer-go) and its external optimization tools.

## Usage

```go
import (
    "context"
    "github.com/spatie/image-go"
)

func thumbnail(ctx context.Context) error {
    photo, err := image.Load(ctx, "example.jpg")
    if err != nil {
        return err
    }
    return photo.Fit(image.Crop, 400, 400).Quality(85).Save("thumbnail.jpg")
}
```

Manipulations run in call order. The first error is returned by `Err`, `Save` or a reader. Use `WithDriver` to replace command execution and `OptimizeWith` for a custom optimizer. Instances are mutable, so use `Clone` before editing a shared source.

See the [documentation](https://spatie.be/docs/image-go/v1/introduction).

## Testing

```sh
go vet ./...
staticcheck ./...
go test -race ./...
```

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details. Coding agents should read [AGENTS.md](AGENTS.md) and load the relevant skills in `.agents/skills/`.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

Keep ImageMagick updated and configure its [security policy](https://imagemagick.org/script/security-policy.php) for untrusted uploads. Set resource limits and disable unused coders and delegates. File loads are local and commands do not use a shell. `Transform` arguments, fonts and color expressions are trusted application configuration.

## Credits

- [Freek Van der Herten](https://github.com/freekmurze)
- [All Contributors](https://github.com/spatie/image-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
