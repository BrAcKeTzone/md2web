package templates

import "embed"

//go:embed layout.html style.css
var Assets embed.FS
