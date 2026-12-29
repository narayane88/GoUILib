package assets

import _ "embed"

var (
	//go:embed css/00_layers.css
	layersCSS string

	//go:embed css/base.css
	baseCSS string

	//go:embed css/components.css
	componentsCSS string

	//go:embed css/motion.css
	motionCSS string

	//go:embed css/domain.css
	domainCSS string

	//go:embed css/rtl.css
	rtlCSS string
)

// BaseCSS contains GoUILib's complete modular @layer stylesheet concatenated
// into a single string for backwards-compatible inline or bundled delivery.
var BaseCSS = layersCSS + "\n" + baseCSS + "\n" + componentsCSS + "\n" + motionCSS + "\n" + domainCSS + "\n" + rtlCSS

// BaseJS contains GoUILib's minimal zero-dependency progressive-enhancement runtime.
//
//go:embed gouilib.js
var BaseJS string
