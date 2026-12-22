package assets

import _ "embed"

// BaseCSS contains GoUILib's complete token-driven component stylesheet.
//
//go:embed gouilib.css
var BaseCSS string

// BaseJS contains GoUILib's minimal zero-dependency progressive-enhancement runtime.
//
//go:embed gouilib.js
var BaseJS string
