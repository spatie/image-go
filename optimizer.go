package image

import imageoptimizer "github.com/spatie/image-optimizer-go"

// Optimize selects Image Optimizer's default chain for the next Save.
// Tool failures follow its default log-and-continue policy. For strict errors,
// configure a chain with Throws=true and pass it to OptimizeWith instead.
func (i *Image) Optimize() *Image {
	return i.OptimizeWith(imageoptimizer.New())
}
