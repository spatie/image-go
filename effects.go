package image

import "fmt"

func (i *Image) Brightness(value int) *Image {
	if !i.number("brightness", float64(value), -100, 100) {
		return i
	}
	return i.apply("-modulate", fmt.Sprintf("%d,100,100", 100+value))
}
func (i *Image) Contrast(value float64) *Image {
	if !i.number("contrast", value, -100, 100) {
		return i
	}
	return i.apply("-brightness-contrast", "0x"+decimal(value))
}
func (i *Image) Gamma(value float64) *Image {
	if !i.number("gamma", value, 0.1, 9.99) {
		return i
	}
	return i.apply("-gamma", decimal(value))
}
func (i *Image) Blur(value int) *Image {
	if !i.number("blur", float64(value), 0, 100) || value == 0 {
		return i
	}
	return i.apply("-blur", decimal(float64(value)/2)+"x"+decimal(float64(value)/10))
}
func (i *Image) Sharpen(value float64) *Image {
	if !i.number("sharpen", value, 0, 100) || value == 0 {
		return i
	}
	return i.apply("-unsharp", "0x1+"+decimal(value/10)+"+0")
}
func (i *Image) Greyscale() *Image { return i.apply("-colorspace", "Gray", "-colorspace", "sRGB") }
func (i *Image) Sepia() *Image     { return i.apply("-sepia-tone", "80%") }
func (i *Image) Colorize(red, green, blue int) *Image {
	for _, value := range []int{red, green, blue} {
		if !i.number("color channel", float64(value), -100, 100) {
			return i
		}
	}
	for index, value := range []int{red, green, blue} {
		i.apply("-channel", []string{"R", "G", "B"}[index], "-evaluate", "Add", decimal(float64(value))+"%", "+channel")
	}
	return i
}
func (i *Image) Pixelate(value int) *Image {
	if !i.number("pixelate", float64(value), 0, 100) || value == 0 {
		return i
	}
	s, err := i.Size()
	if err != nil {
		return i.fail(err)
	}
	w, h := max(1, s.Width/value), max(1, s.Height/value)
	return i.apply("-scale", geometry(w, h)+"!", "-scale", geometry(s.Width, s.Height)+"!")
}
