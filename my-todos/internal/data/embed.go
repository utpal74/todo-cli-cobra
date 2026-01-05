package data

import "embed"

// FS embeds the data files.
//go:embed api/data.json
var FS embed.FS
