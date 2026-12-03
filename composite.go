package image

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
)

// Insert composites another image without changing either its pixels or options.
// Offsets are inward padding at edges and positive translation at Center.
func (i *Image) Insert(other *Image, position Position, x, y, alpha int) *Image {
	if !i.position(position) || !i.number("alpha", float64(alpha), 0, 100) {
		return i
	}
	if other == nil {
		return i.fail(fmt.Errorf("image: nil overlay"))
	}
	if other.err != nil {
		return i.fail(other.err)
	}
	top := other.Clone()
	top.ctx, top.driver = i.ctx, i.driver
	top.apply("-alpha", "set", "-channel", "A", "-evaluate", "Multiply", decimal(float64(alpha)/100), "+channel")
	if top.err != nil {
		return i.fail(top.err)
	}
	data := bytes.Join([][]byte{i.data, top.data}, nil)
	var err error
	var output []byte
	output, err = i.driver.Execute(i.ctx, data, "miff:-", "-gravity", string(position), "-geometry", fmt.Sprintf("%+d%+d", x, y), "-compose", "Over", "-composite", "miff:-")
	if err != nil {
		return i.fail(err)
	}
	i.data = output
	return i
}

// Overlay replaces the receiver's pixels with bottom plus a centered top image.
func (i *Image) Overlay(bottom, top *Image, x, y int) *Image {
	if i.err != nil {
		return i
	}
	if bottom == nil {
		return i.fail(fmt.Errorf("image: nil bottom image"))
	}
	if bottom.err != nil {
		return i.fail(bottom.err)
	}
	i.data = bytes.Clone(bottom.data)
	return i.Insert(top, Center, x, y, 100)
}

type Unit int

const (
	Pixel Unit = iota
	Percent
)

// WatermarkOptions uses pointers only for Alpha, where zero means transparent
// and omission means fully opaque. Empty Position and Fit select defaults.
type WatermarkOptions struct {
	Position              Position
	PaddingX, PaddingY    int
	PaddingUnit           Unit
	Width, Height         int
	WidthUnit, HeightUnit Unit
	Fit                   Fit
	Alpha                 *int
}

func (i *Image) unit(value int, unit Unit, total int) int {
	switch unit {
	case Pixel:
		if value < 0 {
			i.fail(fmt.Errorf("image: negative watermark dimension or padding"))
		}
		return value
	case Percent:
		i.number("percentage", float64(value), 0, 100)
		return int(float64(total) * float64(value) / 100)
	default:
		i.fail(fmt.Errorf("image: invalid unit %d", unit))
		return 0
	}
}

// Watermark sizes and inserts an image. Percentages are relative to the base
// image. Width and height units are independent, fixing the PHP height-unit bug.
func (i *Image) Watermark(other *Image, options WatermarkOptions) *Image {
	if other == nil {
		return i.fail(fmt.Errorf("image: nil watermark"))
	}
	s, err := i.Size()
	if err != nil {
		return i.fail(err)
	}
	position, fit := options.Position, options.Fit
	if position == "" {
		position = BottomRight
	}
	if fit == "" {
		fit = Contain
	}
	alpha := 100
	if options.Alpha != nil {
		alpha = *options.Alpha
	}
	x, y := i.unit(options.PaddingX, options.PaddingUnit, s.Width), i.unit(options.PaddingY, options.PaddingUnit, s.Height)
	w, h := i.unit(options.Width, options.WidthUnit, s.Width), i.unit(options.Height, options.HeightUnit, s.Height)
	top := other.Clone()
	top.ctx, top.driver = i.ctx, i.driver
	switch {
	case w > 0 && h > 0:
		top.Fit(fit, w, h)
	case w > 0:
		top.Width(w)
	case h > 0:
		top.Height(h)
	}
	return i.Insert(top, position, x, y, alpha)
}

type TextOptions struct {
	FontSize int
	Color    string
	X, Y     int
	Angle    int
	FontPath string
	Width    int
}

// literalText disables ImageMagick property interpolation and indirect @ reads.
func literalText(text string) string {
	text = strings.ReplaceAll(text, "\\", "\\\\")
	text = strings.ReplaceAll(text, "%", "%%")
	if strings.HasPrefix(text, "@") {
		text = "\\" + text
	}
	return text
}

func fontArgs(size int, font string) []string {
	args := []string{"-pointsize", strconv.Itoa(size)}
	if font != "" {
		args = append(args, "-font", font)
	}
	return args
}

// WrapText wraps on word boundaries using the chosen font's measured width.
// Existing newlines are retained. Long words are not split.
func (i *Image) WrapText(text string, options TextOptions) (string, error) {
	if i.err != nil {
		return "", i.err
	}
	if options.Width <= 0 {
		return text, nil
	}
	if options.FontSize <= 0 {
		return "", fmt.Errorf("image: font size must be positive")
	}
	var lines []string
	for _, paragraph := range strings.Split(text, "\n") {
		line := ""
		for _, word := range strings.Fields(paragraph) {
			candidate := word
			if line != "" {
				candidate = line + " " + word
			}
			args := append(fontArgs(options.FontSize, options.FontPath), "label:"+literalText(candidate), "-format", "%w", "info:")
			data, err := i.driver.Execute(i.ctx, nil, args...)
			if err != nil {
				return "", err
			}
			width, err := strconv.Atoi(string(data))
			if err != nil {
				return "", fmt.Errorf("image: font metrics: %w", err)
			}
			if width > options.Width && line != "" {
				lines = append(lines, line)
				line = word
			} else {
				line = candidate
			}
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n"), nil
}

// Text draws text at a top-left pixel position. Pass a font path for portable
// rendering. An empty path uses ImageMagick's configured default font.
func (i *Image) Text(text string, options TextOptions) *Image {
	if !i.number("font size", float64(options.FontSize), 1, 10000) {
		return i
	}
	if options.Width < 0 {
		return i.fail(fmt.Errorf("image: negative text width"))
	}
	wrapped, err := i.WrapText(text, options)
	if err != nil {
		return i.fail(err)
	}
	if wrapped == "" {
		return i
	}
	value := options.Color
	if value == "" {
		value = "black"
	}
	args := []string{"-background", "none", "-fill", color(value)}
	args = append(args, fontArgs(options.FontSize, options.FontPath)...)
	args = append(args, "label:"+literalText(wrapped))
	if options.Angle != 0 {
		args = append(args, "-rotate", strconv.Itoa(options.Angle), "+repage")
	}
	args = append(args, "miff:-")
	data, err := i.driver.Execute(i.ctx, nil, args...)
	if err != nil {
		return i.fail(err)
	}
	top := &Image{ctx: i.ctx, driver: i.driver, data: data}
	return i.Insert(top, TopLeft, options.X, options.Y, 100)
}
