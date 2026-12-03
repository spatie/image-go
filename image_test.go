package image_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	stdimage "image"
	"image/color"
	"image/jpeg"
	"image/png"
	"log/slog"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	image "github.com/spatie/image-go"
	imageoptimizer "github.com/spatie/image-optimizer-go"
	"golang.org/x/image/font/gofont/goregular"
)

func TestMagickDriverBoundsInheritedPipes(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("IMAGE_DRIVER_HELPER", "parent")
	start := time.Now()
	_, err = (image.MagickDriver{Binary: executable}).Execute(t.Context(), nil, "-test.run=^TestMagickDriverProcess$")
	if !errors.Is(err, exec.ErrWaitDelay) || time.Since(start) > 4*time.Second {
		t.Fatalf("inherited pipes: error %v after %v", err, time.Since(start))
	}
}

func TestMagickDriverProcess(t *testing.T) {
	switch os.Getenv("IMAGE_DRIVER_HELPER") {
	case "parent":
		child := exec.Command(os.Args[0], "-test.run=^TestMagickDriverProcess$")
		child.Env = append(os.Environ(), "IMAGE_DRIVER_HELPER=child", "GORACE=atexit_sleep_ms=0")
		child.Stdout, child.Stderr = os.Stdout, os.Stderr
		if err := child.Start(); err != nil {
			os.Exit(1)
		}
		child.Process.Release()
		os.Exit(0)
	case "child":
		time.Sleep(5 * time.Second)
		os.Exit(0)
	}
}

func canvas(t *testing.T, w, h int, c string) *image.Image {
	t.Helper()
	i, err := image.New(context.Background(), w, h, c)
	if err != nil {
		t.Fatal(err)
	}
	return i
}
func size(t *testing.T, i *image.Image, w, h int) {
	t.Helper()
	s, err := i.Size()
	if err != nil || s != (image.Size{Width: w, Height: h}) {
		t.Fatalf("size = %+v, %v, want %dx%d", s, err, w, h)
	}
}
func pixel(t *testing.T, i *image.Image, x, y int, want [4]byte) {
	t.Helper()
	got, err := i.PickColor(x, y)
	if err != nil || got != want {
		t.Fatalf("pixel(%d,%d) = %v, %v, want %v", x, y, got, err, want)
	}
}
func pattern(t *testing.T) *image.Image {
	t.Helper()
	p := stdimage.NewNRGBA(stdimage.Rect(0, 0, 12, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 12; x++ {
			p.SetNRGBA(x, y, color.NRGBA{R: uint8(x * 20), G: uint8(y * 30), B: 40, A: 255})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, p); err != nil {
		t.Fatal(err)
	}
	i, err := image.FromBytes(context.Background(), b.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	return i
}

func TestFitAndConstraints(t *testing.T) {
	for _, tt := range []struct {
		mode image.Fit
		w, h int
	}{
		{image.Contain, 40, 20}, {image.Max, 12, 6}, {image.Fill, 40, 40}, {image.FillMax, 40, 40}, {image.Stretch, 40, 40}, {image.Crop, 40, 40},
	} {
		t.Run(string(tt.mode), func(t *testing.T) { size(t, canvas(t, 12, 6, "red").Fit(tt.mode, 40, 40), tt.w, tt.h) })
	}
	size(t, canvas(t, 12, 6, "red").Resize(3, 5), 3, 5)
	size(t, canvas(t, 12, 6, "red").Resize(3, 5, image.PreserveAspectRatio), 3, 2)
	size(t, canvas(t, 12, 6, "red").Resize(24, 3, image.PreserveAspectRatio, image.DoNotUpsize), 6, 3)
	size(t, canvas(t, 12, 6, "red").Width(24), 24, 12)
	size(t, canvas(t, 12, 6, "red").Height(3), 6, 3)
	filled := canvas(t, 12, 6, "red").Fit(image.Fill, 40, 40)
	pixel(t, filled, 0, 0, [4]byte{255, 255, 255, 255})
	pixel(t, filled, 14, 17, [4]byte{255, 0, 0, 255})
	pixel(t, filled, 13, 17, [4]byte{255, 255, 255, 255})
	upscaled := canvas(t, 12, 6, "red").Fit(image.FillMax, 40, 40)
	pixel(t, upscaled, 0, 10, [4]byte{255, 0, 0, 255})
}

func TestCropFlipRotationAndClone(t *testing.T) {
	original := pattern(t)
	pixel(t, original.Clone().ManualCrop(3, 2, 7, 5), 0, 0, [4]byte{140, 150, 40, 255})
	pixel(t, original.Clone().Crop(3, 2, image.BottomRight), 0, 0, [4]byte{180, 180, 40, 255})
	pixel(t, original.Clone().FocalCrop(3, 2, 11, 7), 0, 0, [4]byte{180, 180, 40, 255})
	pixel(t, original.Clone().FocalCropAndResize(4, 8, 100, 50), 0, 0, [4]byte{160, 0, 40, 255})
	pixel(t, original.Clone().Flip(image.Horizontal), 0, 0, [4]byte{220, 0, 40, 255})
	pixel(t, original.Clone().Flip(image.Vertical), 0, 0, [4]byte{0, 210, 40, 255})
	pixel(t, original.Clone().Orientation(90), 0, 0, [4]byte{0, 210, 40, 255})
	pixel(t, original, 0, 0, [4]byte{0, 0, 40, 255})
	size(t, original.Clone().Crop(99, 99, image.Center), 12, 8)
	size(t, original.Clone().ResizeCanvas(-2, 4, image.TopLeft, true), 10, 12)
}

func TestBordersAndTransparency(t *testing.T) {
	for _, tt := range []struct {
		mode image.BorderType
		w, h int
	}{{image.BorderExpand, 16, 12}, {image.BorderOverlay, 12, 8}, {image.BorderShrink, 12, 8}} {
		i := canvas(t, 12, 8, "red").Border(2, tt.mode, "00ff00")
		size(t, i, tt.w, tt.h)
		pixel(t, i, 0, 0, [4]byte{0, 255, 0, 255})
		pixel(t, i, tt.w/2, tt.h/2, [4]byte{255, 0, 0, 255})
	}
	i := canvas(t, 4, 3, "none")
	pixel(t, i, 0, 0, [4]byte{0, 0, 0, 0})
	pixel(t, i.Background("007698"), 0, 0, [4]byte{0, 118, 152, 255})
}

func TestInsertWatermarkAndOverlay(t *testing.T) {
	top := canvas(t, 4, 2, "red")
	i := canvas(t, 20, 10, "blue").Insert(top, image.BottomRight, 2, 1, 100)
	pixel(t, i, 14, 7, [4]byte{255, 0, 0, 255})
	pixel(t, i, 18, 7, [4]byte{0, 0, 255, 255})
	pixel(t, i, 14, 9, [4]byte{0, 0, 255, 255})
	pixel(t, top, 0, 0, [4]byte{255, 0, 0, 255})
	alpha := 0
	pixel(t, canvas(t, 20, 10, "blue").Watermark(top, image.WatermarkOptions{Alpha: &alpha}), 19, 9, [4]byte{0, 0, 255, 255})
	alpha = 50
	blended := canvas(t, 20, 10, "blue").Watermark(top, image.WatermarkOptions{Alpha: &alpha})
	p, err := blended.PickColor(19, 9)
	if err != nil || p[0] < 127 || p[0] > 128 || p[2] < 127 || p[2] > 128 || p[3] != 255 {
		t.Fatalf("50%% alpha = %v, %v", p, err)
	}
	mixed := canvas(t, 20, 10, "blue").Watermark(top, image.WatermarkOptions{Width: 6, Height: 50, HeightUnit: image.Percent, Fit: image.Stretch, Position: image.TopLeft})
	pixel(t, mixed, 5, 4, [4]byte{255, 0, 0, 255})
	pixel(t, mixed, 6, 4, [4]byte{0, 0, 255, 255})
	pixel(t, mixed, 5, 5, [4]byte{0, 0, 255, 255})
	size(t, top, 4, 2)
	bottom := canvas(t, 20, 10, "blue")
	overlay := canvas(t, 1, 1, "white").Overlay(bottom, top, 1, 0)
	pixel(t, overlay, 9, 4, [4]byte{255, 0, 0, 255})
	pixel(t, bottom, 9, 4, [4]byte{0, 0, 255, 255})
}

func TestEffects(t *testing.T) {
	i := canvas(t, 4, 3, "#806040")
	pixel(t, i.Clone().Brightness(-100), 1, 1, [4]byte{0, 0, 0, 255})
	pixel(t, i.Clone().Colorize(10, 0, -10), 1, 1, [4]byte{154, 96, 39, 255})
	grey := i.Clone().Greyscale()
	p, err := grey.PickColor(1, 1)
	if err != nil || p[0] != p[1] || p[1] != p[2] || p[3] != 255 {
		t.Fatalf("greyscale = %v, %v", p, err)
	}
	gamma, err := i.Clone().Gamma(2).PickColor(1, 1)
	if err != nil || gamma[0] <= 128 || gamma[1] <= 96 || gamma[2] <= 64 {
		t.Fatalf("gamma = %v, %v", gamma, err)
	}
	for name, operation := range map[string]func(*image.Image) *image.Image{
		"contrast": func(i *image.Image) *image.Image { return i.Contrast(30) },
		"blur":     func(i *image.Image) *image.Image { return i.Blur(20) },
		"sepia":    func(i *image.Image) *image.Image { return i.Sepia() },
		"sharpen":  func(i *image.Image) *image.Image { return i.Sharpen(30) },
		"pixelate": func(i *image.Image) *image.Image { return i.Pixelate(4) },
	} {
		t.Run(name, func(t *testing.T) {
			source := pattern(t)
			before, err := source.Encode("png")
			if err != nil {
				t.Fatal(err)
			}
			changed := operation(source)
			size(t, changed, 12, 8)
			after, err := changed.Encode("png")
			if err != nil {
				t.Fatal(err)
			}
			b, err := png.Decode(bytes.NewReader(before))
			if err != nil {
				t.Fatal(err)
			}
			a, err := png.Decode(bytes.NewReader(after))
			if err != nil {
				t.Fatal(err)
			}
			equal := true
			for y := 0; y < 8; y++ {
				for x := 0; x < 12; x++ {
					if color.NRGBAModel.Convert(a.At(x, y)) != color.NRGBAModel.Convert(b.At(x, y)) {
						equal = false
					}
				}
			}
			if equal {
				t.Fatal("operation did not change pixels")
			}
		})
	}
}

func TestTextAndWrapping(t *testing.T) {
	font := filepath.Join(t.TempDir(), "go.ttf")
	if err := os.WriteFile(font, goregular.TTF, 0600); err != nil {
		t.Fatal(err)
	}
	i := canvas(t, 200, 120, "white")
	options := image.TextOptions{FontSize: 20, FontPath: font, Width: 65, X: 7, Y: 5}
	wrapped, err := i.WrapText("Hello there friend", options)
	if err != nil || wrapped != "Hello\nthere\nfriend" {
		t.Fatalf("wrapped = %q, %v", wrapped, err)
	}
	i.Text("Hello there friend", options)
	data, err := i.Encode("png")
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	dark := 0
	for y := 5; y < 100; y++ {
		for x := 7; x < 80; x++ {
			r, g, b, _ := decoded.At(x, y).RGBA()
			if r < 30000 && g < 30000 && b < 30000 {
				dark++
			}
		}
	}
	if dark < 100 {
		t.Fatalf("rendered only %d dark text pixels", dark)
	}
	pixel(t, i, 0, 0, [4]byte{255, 255, 255, 255})
	// A leading @ is literal text, not an instruction to read a file.
	if err := i.Clone().Text("@missing-file %[filename]", image.TextOptions{FontSize: 14, FontPath: font}).Err(); err != nil {
		t.Fatal(err)
	}
}

func TestSaveEncodeAndErrors(t *testing.T) {
	i := pattern(t)
	for _, format := range []string{"png", "jpeg", "gif", "bmp", "tiff", "webp"} {
		t.Run(format, func(t *testing.T) {
			data, err := i.Encode(format)
			if err != nil {
				t.Fatal(err)
			}
			loaded, err := image.FromBytes(context.Background(), data)
			if err != nil {
				t.Fatal(err)
			}
			size(t, loaded, 12, 8)
		})
	}
	encoded, err := i.Base64("png", true)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(encoded, "data:image/png;base64,"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = png.Decode(bytes.NewReader(raw)); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "image.png")
	if err = i.Save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := image.Load(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	if err = loaded.Width(6).Save(""); err != nil {
		t.Fatal(err)
	}
	loaded, err = image.Load(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	size(t, loaded, 6, 4)
	if _, err := i.Exif(); err != nil {
		t.Fatal(err)
	}
	for name, invalid := range map[string]*image.Image{
		"quality": i.Clone().Quality(101), "gamma": i.Clone().Gamma(math.NaN()), "crop": i.Clone().ManualCrop(4, 3, 10, 7), "dimensions": i.Clone().Resize(0, 4), "opacity": i.Clone().Insert(i, image.Center, 0, 0, -1), "format": i.Clone().Format("pdf"), "border": i.Clone().Border(8, image.BorderShrink, "black"),
	} {
		t.Run(name, func(t *testing.T) {
			if invalid.Err() == nil {
				t.Fatal("expected error")
			}
			if err := invalid.Save(path); err == nil {
				t.Fatal("save ignored error")
			}
		})
	}
	if _, err := image.Load(context.Background(), path+"missing"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing file = %v", err)
	}
	if _, err := image.FromBytes(context.Background(), []byte("not an image")); err == nil {
		t.Fatal("invalid image accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := image.New(ctx, 2, 3, "red"); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled = %v", err)
	}
}

func TestExifOrientation(t *testing.T) {
	source := stdimage.NewNRGBA(stdimage.Rect(0, 0, 40, 24))
	for y := 0; y < 24; y++ {
		for x := 0; x < 40; x++ {
			c := color.NRGBA{R: 240, A: 255}
			if x >= 20 {
				c = color.NRGBA{G: 240, A: 255}
			}
			if y >= 12 {
				c.B = 240
			}
			source.SetNRGBA(x, y, c)
		}
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, source, &jpeg.Options{Quality: 100}); err != nil {
		t.Fatal(err)
	}
	// A minimal little-endian EXIF IFD containing only the Orientation tag.
	profile := []byte{'E', 'x', 'i', 'f', 0, 0, 'I', 'I', 42, 0, 8, 0, 0, 0, 1, 0, 0x12, 1, 3, 0, 1, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0}
	for _, tt := range []struct {
		orientation byte
		w, h        int
		want        [4]byte
	}{
		{1, 40, 24, [4]byte{240, 0, 0, 255}},
		{2, 40, 24, [4]byte{0, 240, 0, 255}},
		{3, 40, 24, [4]byte{0, 240, 240, 255}},
		{4, 40, 24, [4]byte{240, 0, 240, 255}},
		{5, 24, 40, [4]byte{240, 0, 0, 255}},
		{6, 24, 40, [4]byte{240, 0, 240, 255}},
		{7, 24, 40, [4]byte{0, 240, 240, 255}},
		{8, 24, 40, [4]byte{0, 240, 0, 255}},
	} {
		t.Run(fmt.Sprint(tt.orientation), func(t *testing.T) {
			profile[24] = tt.orientation
			header := []byte{0xff, 0xd8, 0xff, 0xe1, 0, 0}
			binary.BigEndian.PutUint16(header[4:], uint16(len(profile)+2))
			data := append(header, profile...)
			data = append(data, b.Bytes()[2:]...)
			i, err := image.FromBytes(context.Background(), data)
			if err != nil {
				t.Fatal(err)
			}
			size(t, i, tt.w, tt.h)
			got, err := i.PickColor(2, 2)
			if err != nil {
				t.Fatal(err)
			}
			for ch := 0; ch < 4; ch++ {
				if math.Abs(float64(got[ch])-float64(tt.want[ch])) > 3 {
					t.Fatalf("orientation %d top-left = %v, want %v", tt.orientation, got, tt.want)
				}
			}
			i.Orientation()
			size(t, i, tt.w, tt.h)
			if again, err := i.PickColor(2, 2); err != nil || again != got {
				t.Fatalf("orientation applied twice: %v, %v", again, err)
			}
		})
	}
}

type blueDriver struct{ image.MagickDriver }

func (d blueDriver) Execute(ctx context.Context, input []byte, args ...string) ([]byte, error) {
	args = append([]string(nil), args...)
	for n, arg := range args {
		if arg == "xc:red" {
			args[n] = "xc:blue"
		}
	}
	return d.MagickDriver.Execute(ctx, input, args...)
}

type saveOptimizer struct {
	calls int
	width int
	err   error
}

func (o *saveOptimizer) Optimize(ctx context.Context, path string) error {
	i, err := image.Load(ctx, path)
	if err != nil {
		return err
	}
	s, err := i.Size()
	if err != nil {
		return err
	}
	o.calls++
	o.width = s.Width
	return o.err
}
func TestCustomDriverAndOptimizer(t *testing.T) {
	i, err := image.New(context.Background(), 8, 4, "red", image.WithDriver(blueDriver{}))
	if err != nil {
		t.Fatal(err)
	}
	pixel(t, i, 0, 0, [4]byte{0, 0, 255, 255})
	first, last := &saveOptimizer{}, &saveOptimizer{}
	i.OptimizeWith(first).Width(4).OptimizeWith(last)
	if _, err = i.Encode("png"); err != nil {
		t.Fatal(err)
	}
	if err = i.Save(filepath.Join(t.TempDir(), "out.png")); err != nil {
		t.Fatal(err)
	}
	if first.calls != 0 || last.calls != 1 || last.width != 4 {
		t.Fatalf("optimizers = %+v %+v", first, last)
	}
	sentinel := errors.New("optimizer failure")
	last.err = sentinel
	if err = i.Save(filepath.Join(t.TempDir(), "out.png")); !errors.Is(err, sentinel) {
		t.Fatalf("optimizer error = %v", err)
	}
}

type greenBorderOptimizer struct{}

func (greenBorderOptimizer) Name() string                          { return "green-border" }
func (greenBorderOptimizer) CanHandle(i imageoptimizer.Image) bool { return i.Extension() == "png" }
func (greenBorderOptimizer) Optimize(ctx context.Context, file imageoptimizer.Image, _ *slog.Logger) error {
	i, err := image.Load(ctx, file.Path())
	if err != nil {
		return err
	}
	return i.Border(1, image.BorderExpand, "00ff00").Save("")
}

func TestReleasedOptimizerChain(t *testing.T) {
	chain := imageoptimizer.NewChain(greenBorderOptimizer{})
	chain.Throws = true
	i := pattern(t).Optimize().Width(6).OptimizeWith(chain)
	path := filepath.Join(t.TempDir(), "optimized.png")
	if err := i.Save(path); err != nil {
		t.Fatal(err)
	}
	output, err := image.Load(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	size(t, output, 8, 6)
	pixel(t, output, 0, 0, [4]byte{0, 255, 0, 255})
	// The optimizer changes the encoded destination, not the working image.
	size(t, i, 6, 4)
}

func Example() {
	i, err := image.New(context.Background(), 800, 400, "#007698")
	if err != nil {
		panic(err)
	}
	s, err := i.Fit(image.Crop, 200, 200).Size()
	if err != nil {
		panic(err)
	}
	fmt.Println(s.Width, s.Height)
	// Output: 200 200
}
