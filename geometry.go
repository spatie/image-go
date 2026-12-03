package image

import (
	"fmt"
	"math"
	"strconv"
)

type Fit string

const (
	Contain Fit = "contain"
	Max     Fit = "max"
	Fill    Fit = "fill"
	FillMax Fit = "fill-max"
	Stretch Fit = "stretch"
	Crop    Fit = "crop"
)

type Position string

const (
	Center      Position = "Center"
	TopLeft     Position = "NorthWest"
	Top         Position = "North"
	TopRight    Position = "NorthEast"
	Left        Position = "West"
	Right       Position = "East"
	BottomLeft  Position = "SouthWest"
	Bottom      Position = "South"
	BottomRight Position = "SouthEast"
)

func (i *Image) position(p Position) bool {
	switch p {
	case Center, TopLeft, Top, TopRight, Left, Right, BottomLeft, Bottom, BottomRight:
	default:
		i.fail(fmt.Errorf("image: invalid position %q", p))
	}
	return i.err == nil
}

type Constraint int

const (
	PreserveAspectRatio Constraint = iota
	DoNotUpsize
)

func (i *Image) Resize(width, height int, constraints ...Constraint) *Image {
	if !i.dimensions(width, height) {
		return i
	}
	preserve, noUpsize := false, false
	for _, constraint := range constraints {
		switch constraint {
		case PreserveAspectRatio:
			preserve = true
		case DoNotUpsize:
			noUpsize = true
		default:
			return i.fail(fmt.Errorf("image: invalid resize constraint %d", constraint))
		}
	}
	if noUpsize {
		s, err := i.Size()
		if err != nil {
			return i.fail(err)
		}
		width, height = min(width, s.Width), min(height, s.Height)
	}
	g := geometry(width, height)
	if !preserve {
		g += "!"
	}
	return i.apply("-resize", g)
}

func (i *Image) Width(width int, constraints ...Constraint) *Image {
	s, err := i.Size()
	if err != nil {
		return i.fail(err)
	}
	if len(constraints) == 0 {
		constraints = []Constraint{PreserveAspectRatio}
	}
	height := s.Height
	for _, c := range constraints {
		if c == PreserveAspectRatio {
			height = max(1, int(math.Round(float64(width)*float64(s.Height)/float64(s.Width))))
		}
	}
	return i.Resize(width, height, constraints...)
}
func (i *Image) Height(height int, constraints ...Constraint) *Image {
	s, err := i.Size()
	if err != nil {
		return i.fail(err)
	}
	if len(constraints) == 0 {
		constraints = []Constraint{PreserveAspectRatio}
	}
	width := s.Width
	for _, c := range constraints {
		if c == PreserveAspectRatio {
			width = max(1, int(math.Round(float64(height)*float64(s.Width)/float64(s.Height))))
		}
	}
	return i.Resize(width, height, constraints...)
}

// Fit resizes within bounds. A zero dimension keeps the corresponding original
// dimension. Fill never upscales pixels. FillMax does, matching PHP's documented intent.
func (i *Image) Fit(mode Fit, width, height int) *Image {
	s, err := i.Size()
	if err != nil {
		return i.fail(err)
	}
	if width == 0 {
		width = s.Width
	}
	if height == 0 {
		height = s.Height
	}
	if !i.dimensions(width, height) {
		return i
	}
	g := geometry(width, height)
	switch mode {
	case Contain:
		return i.apply("-resize", g)
	case Max:
		return i.apply("-resize", g+">")
	case Stretch:
		return i.apply("-resize", g+"!")
	case Crop:
		return i.apply("-resize", g+"^", "-gravity", "Center", "-extent", g, "+repage")
	case Fill, FillMax:
		if mode == Fill {
			i.apply("-resize", g+">")
		} else {
			i.apply("-resize", g)
		}
		return i.ResizeCanvas(width, height, Center, false)
	default:
		return i.fail(fmt.Errorf("image: invalid fit %q", mode))
	}
}

// Background flattens transparency and sets the color for future canvas growth.
func (i *Image) Background(value string) *Image {
	i.background = color(value)
	return i.apply("-background", i.background, "-alpha", "remove", "-alpha", "off")
}

// ResizeCanvas changes only the canvas. Relative dimensions can be negative.
func (i *Image) ResizeCanvas(width, height int, position Position, relative bool) *Image {
	if !i.position(position) {
		return i
	}
	s, err := i.Size()
	if err != nil {
		return i.fail(err)
	}
	if relative {
		width += s.Width
		height += s.Height
	} else {
		if width == 0 {
			width = s.Width
		}
		if height == 0 {
			height = s.Height
		}
	}
	if !i.dimensions(width, height) {
		return i
	}
	return i.apply("-background", i.background, "-gravity", string(position), "-extent", geometry(width, height), "+repage")
}

// ManualCrop uses pixel offsets and rejects rectangles outside the image.
func (i *Image) ManualCrop(width, height, x, y int) *Image {
	if !i.dimensions(width, height) {
		return i
	}
	s, err := i.Size()
	if err != nil {
		return i.fail(err)
	}
	if x < 0 || y < 0 || width > s.Width || height > s.Height || x > s.Width-width || y > s.Height-height {
		return i.fail(fmt.Errorf("image: crop rectangle is outside the image"))
	}
	return i.apply("-gravity", "NorthWest", "-crop", fmt.Sprintf("%dx%d+%d+%d", width, height, x, y), "+repage")
}
func (i *Image) Crop(width, height int, position Position) *Image {
	if !i.position(position) || !i.dimensions(width, height) {
		return i
	}
	s, err := i.Size()
	if err != nil {
		return i.fail(err)
	}
	width, height = min(width, s.Width), min(height, s.Height)
	return i.apply("-gravity", string(position), "-crop", geometry(width, height)+"+0+0", "+repage")
}

// FocalCrop uses pixel coordinates for the focal center, as the PHP source does.
func (i *Image) FocalCrop(width, height, centerX, centerY int) *Image {
	s, err := i.Size()
	if err != nil {
		return i.fail(err)
	}
	width, height = min(width, s.Width), min(height, s.Height)
	x, y := max(0, min(s.Width-width, centerX-width/2)), max(0, min(s.Height-height, centerY-height/2))
	return i.ManualCrop(width, height, x, y)
}

// FocalCropAndResize uses percentages in 0–100, unlike FocalCrop.
func (i *Image) FocalCropAndResize(width, height int, centerX, centerY float64) *Image {
	if !i.dimensions(width, height) || !i.number("focal x", centerX, 0, 100) || !i.number("focal y", centerY, 0, 100) {
		return i
	}
	s, err := i.Size()
	if err != nil {
		return i.fail(err)
	}
	w, h := s.Width, s.Height
	if float64(w)/float64(h) > float64(width)/float64(height) {
		w = max(1, int(math.Round(float64(h)*float64(width)/float64(height))))
	} else {
		h = max(1, int(math.Round(float64(w)*float64(height)/float64(width))))
	}
	i.FocalCrop(w, h, int(float64(s.Width)*centerX/100), int(float64(s.Height)*centerY/100))
	return i.Resize(width, height)
}

type BorderType int

const (
	BorderExpand BorderType = iota
	BorderOverlay
	BorderShrink
)

func (i *Image) Border(width int, mode BorderType, value string) *Image {
	if width < 0 {
		return i.fail(fmt.Errorf("image: negative border width"))
	}
	if width == 0 {
		return i
	}
	s, err := i.Size()
	if err != nil {
		return i.fail(err)
	}
	switch mode {
	case BorderExpand:
		return i.apply("-bordercolor", color(value), "-border", strconv.Itoa(width))
	case BorderShrink:
		if width >= (s.Width+1)/2 || width >= (s.Height+1)/2 {
			return i.fail(fmt.Errorf("image: border leaves no image pixels"))
		}
		return i.Resize(s.Width-2*width, s.Height-2*width).apply("-bordercolor", color(value), "-border", strconv.Itoa(width))
	case BorderOverlay:
		// Four filled rectangles avoid stroke centering differences between versions.
		draw := fmt.Sprintf("rectangle 0,0 %d,%d rectangle 0,%d %d,%d rectangle 0,0 %d,%d rectangle %d,0 %d,%d", s.Width-1, width-1, s.Height-width, s.Width-1, s.Height-1, width-1, s.Height-1, s.Width-width, s.Width-1, s.Height-1)
		return i.apply("-fill", color(value), "-stroke", "none", "-draw", draw)
	default:
		return i.fail(fmt.Errorf("image: invalid border type %d", mode))
	}
}

type FlipDirection int

const (
	Horizontal FlipDirection = iota
	Vertical
	Both
)

func (i *Image) Flip(direction FlipDirection) *Image {
	switch direction {
	case Horizontal:
		return i.apply("-flop")
	case Vertical:
		return i.apply("-flip")
	case Both:
		return i.apply("-flip", "-flop")
	default:
		return i.fail(fmt.Errorf("image: invalid flip direction %d", direction))
	}
}

// Orientation rotates clockwise, matching the PHP Imagick driver.
// No value applies the EXIF orientation, which Load already normalizes.
func (i *Image) Orientation(degrees ...int) *Image {
	if len(degrees) == 0 {
		return i.apply("-auto-orient")
	}
	if len(degrees) != 1 {
		return i.fail(fmt.Errorf("image: orientation expects one angle"))
	}
	switch degrees[0] {
	case 0, 90, 180, 270, -90:
		return i.apply("-background", i.background, "-rotate", strconv.Itoa(degrees[0]), "+repage")
	default:
		return i.fail(fmt.Errorf("image: unsupported orientation %d", degrees[0]))
	}
}
