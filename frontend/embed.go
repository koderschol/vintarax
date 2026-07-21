package frontend

import "embed"

//go:embed all:.output/public
var Web embed.FS
