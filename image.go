// Package image manipulates images with a fluent API backed by ImageMagick.
package image

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Driver executes ImageMagick-compatible arguments without a shell. Input is
// supplied on stdin. Drivers must return stdout or an error, never partial data.
// Embed MagickDriver to customize execution, resource limits or logging.
type Driver interface {
	Execute(context.Context, []byte, ...string) ([]byte, error)
}

// MagickDriver runs ImageMagick 7. Binary can be an absolute executable path.
type MagickDriver struct{ Binary string }

func (d MagickDriver) Execute(ctx context.Context, input []byte, args ...string) ([]byte, error) {
	binary := d.Binary
	if binary == "" {
		binary = "magick"
	}
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.WaitDelay = time.Second
	cmd.Stdin = bytes.NewReader(input)
	var output, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &output, &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("image: ImageMagick: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return output.Bytes(), nil
}

// Optimizer is run once after each successful Save, never on intermediate pixels.
type Optimizer interface {
	Optimize(context.Context, string) error
}

// Image owns its pixels and configuration. It is mutable and not safe for
// concurrent use. Use Clone for an independently editable copy.
// Fluent methods retain the first error. Err, Save and readers return it.
type Image struct {
	ctx        context.Context
	driver     Driver
	data       []byte
	path       string
	err        error
	quality    int
	format     string
	background string
	optimizer  Optimizer
}

// Option configures a newly loaded or created image.
type Option func(*Image)

func WithDriver(driver Driver) Option { return func(i *Image) { i.driver = driver } }

func create(ctx context.Context, options []Option) *Image {
	i := &Image{ctx: ctx, driver: MagickDriver{}, quality: 90, background: "white"}
	for _, option := range options {
		option(i)
	}
	if i.driver == nil {
		i.err = errors.New("image: nil driver")
	}
	return i
}

// Load decodes a local file and applies all EXIF orientation transforms.
func Load(ctx context.Context, path string, options ...Option) (*Image, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("image: load: %w", err)
	}
	i, err := FromBytes(ctx, data, options...)
	if err != nil {
		return nil, err
	}
	i.path = path
	return i, nil
}

func FromBytes(ctx context.Context, data []byte, options ...Option) (*Image, error) {
	i := create(ctx, options)
	if i.err == nil {
		i.data, i.err = i.driver.Execute(ctx, data, "-[0]", "-auto-orient", "+repage", "miff:-")
	}
	if i.err != nil {
		return nil, i.err
	}
	return i, nil
}

// New creates a canvas. Use "none" for a transparent background.
func New(ctx context.Context, width, height int, background string, options ...Option) (*Image, error) {
	i := create(ctx, options)
	i.dimensions(width, height)
	if i.err == nil {
		i.data, i.err = i.driver.Execute(ctx, nil, "-size", geometry(width, height), "xc:"+color(background), "miff:-")
	}
	if i.err != nil {
		return nil, i.err
	}
	return i, nil
}

func (i *Image) Clone() *Image { copy := *i; copy.data = bytes.Clone(i.data); return &copy }
func (i *Image) Err() error    { return i.err }

func (i *Image) fail(err error) *Image {
	if i.err == nil {
		i.err = err
	}
	return i
}
func (i *Image) apply(args ...string) *Image {
	if i.err == nil {
		all := append([]string{"miff:-"}, args...)
		all = append(all, "miff:-")
		var data []byte
		data, i.err = i.driver.Execute(i.ctx, i.data, all...)
		if i.err == nil {
			i.data = data
		}
	}
	return i
}

// Transform applies additional ImageMagick operations through the selected driver.
// Arguments are trusted application configuration, not untrusted user input.
func (i *Image) Transform(args ...string) *Image { return i.apply(args...) }

func (i *Image) dimensions(w, h int) bool {
	if w <= 0 || h <= 0 {
		i.fail(fmt.Errorf("image: dimensions must be positive, got %dx%d", w, h))
	}
	return i.err == nil
}
func (i *Image) number(name string, value, low, high float64) bool {
	if math.IsNaN(value) || math.IsInf(value, 0) || value < low || value > high {
		i.fail(fmt.Errorf("image: %s must be between %g and %g", name, low, high))
	}
	return i.err == nil
}
func geometry(w, h int) string { return fmt.Sprintf("%dx%d", w, h) }
func decimal(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
func color(v string) string {
	if len(v) == 3 || len(v) == 4 || len(v) == 6 || len(v) == 8 {
		if _, err := strconv.ParseUint(v, 16, 32); err == nil {
			return "#" + v
		}
	}
	return v
}

type Size struct{ Width, Height int }

func (s Size) AspectRatio() float64 { return float64(s.Width) / float64(s.Height) }
func (i *Image) Size() (Size, error) {
	if i.err != nil {
		return Size{}, i.err
	}
	data, err := i.driver.Execute(i.ctx, i.data, "miff:-", "-format", "%w %h", "info:")
	if err != nil {
		return Size{}, err
	}
	var s Size
	if _, err = fmt.Sscanf(string(data), "%d %d", &s.Width, &s.Height); err != nil {
		return Size{}, fmt.Errorf("image: read dimensions: %w", err)
	}
	return s, nil
}

// Quality sets encoder quality in the PHP package's range of 0–100.
func (i *Image) Quality(value int) *Image {
	if i.number("quality", float64(value), 0, 100) {
		i.quality = value
	}
	return i
}
func (i *Image) Format(format string) *Image {
	format = strings.ToLower(strings.TrimPrefix(format, "."))
	switch format {
	case "jpg":
		format = "jpeg"
	case "tif":
		format = "tiff"
	}
	switch format {
	case "jpeg", "png", "webp", "gif", "tiff", "bmp", "avif", "heic":
		i.format = format
	default:
		i.fail(fmt.Errorf("image: unsupported format %q", format))
	}
	return i
}

// Encode returns encoded pixels. The file optimizer is not run here.
func (i *Image) Encode(format string) ([]byte, error) {
	if i.err != nil {
		return nil, i.err
	}
	copy := *i
	copy.Format(format)
	if copy.err != nil {
		return nil, copy.err
	}
	args := []string{"miff:-"}
	if copy.format == "jpeg" {
		args = append(args, "-background", copy.background, "-alpha", "remove", "-alpha", "off")
	}
	args = append(args, "-quality", strconv.Itoa(i.quality), copy.format+":-")
	return i.driver.Execute(i.ctx, i.data, args...)
}

// Save overwrites the original when path is empty. A newly created image needs
// an explicit path. Format overrides the destination extension when configured.
func (i *Image) Save(path string) error {
	if i.err != nil {
		return i.err
	}
	if path == "" {
		path = i.path
	}
	if path == "" {
		return errors.New("image: save requires a destination")
	}
	format := i.format
	if format == "" {
		format = strings.TrimPrefix(filepath.Ext(path), ".")
	}
	data, err := i.Encode(format)
	if err != nil {
		return err
	}
	if err = os.WriteFile(path, data, 0666); err != nil {
		return fmt.Errorf("image: save: %w", err)
	}
	if i.optimizer != nil {
		return i.optimizer.Optimize(i.ctx, path)
	}
	return nil
}
func (i *Image) Base64(format string, prefix bool) (string, error) {
	copy := *i
	copy.Format(format)
	data, err := copy.Encode(copy.format)
	if err != nil {
		return "", err
	}
	result := base64.StdEncoding.EncodeToString(data)
	if prefix {
		result = "data:image/" + copy.format + ";base64," + result
	}
	return result, nil
}

// OptimizeWith replaces the save-time optimizer. Repeated calls do not stack.
func (i *Image) OptimizeWith(optimizer Optimizer) *Image { i.optimizer = optimizer; return i }

// Exif returns ImageMagick's EXIF property names and values. Missing metadata
// yields an empty map. Load normalizes the Orientation tag with the pixels.
func (i *Image) Exif() (map[string]string, error) {
	if i.err != nil {
		return nil, i.err
	}
	data, err := i.driver.Execute(i.ctx, i.data, "miff:-", "-format", "%[EXIF:*]", "info:")
	if err != nil {
		return nil, err
	}
	result := map[string]string{}
	for _, line := range strings.Split(string(data), "\n") {
		if key, value, ok := strings.Cut(line, "="); ok {
			result[key] = value
		}
	}
	return result, nil
}

// PickColor returns an 8-bit RGBA pixel, including alpha in 0–255.
func (i *Image) PickColor(x, y int) ([4]byte, error) {
	var result [4]byte
	s, err := i.Size()
	if err != nil {
		return result, err
	}
	if x < 0 || y < 0 || x >= s.Width || y >= s.Height {
		return result, errors.New("image: pixel is outside the image")
	}
	data, err := i.driver.Execute(i.ctx, i.data, "miff:-", "-gravity", "NorthWest", "-crop", fmt.Sprintf("1x1+%d+%d", x, y), "+repage", "-depth", "8", "rgba:-")
	if err != nil {
		return result, err
	}
	if len(data) != 4 {
		return result, errors.New("image: invalid pixel response")
	}
	copy(result[:], data)
	return result, nil
}
