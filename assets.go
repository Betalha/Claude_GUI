package main

import "embed"

// assets contém o frontend compilado. Fica num arquivo sem build tag para que
// tanto o entrypoint desktop (Wails) quanto o servidor HTTP possam embutí-lo.
//
//go:embed all:frontend/dist
var assets embed.FS
