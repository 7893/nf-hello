package web

import "embed"

//go:embed index.html base.css app.js themes/skins.css
var Assets embed.FS
