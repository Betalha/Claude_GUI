package main

import "embed"

// assets contém o frontend compilado, embutido no binário — é isso que torna o
// executável autocontido (não precisa de Node nem de arquivos soltos ao lado).
//
//go:embed all:frontend/dist
var assets embed.FS
