package joaoporta

import (
	"embed"
)

//go:embed data/*
var dataFS embed.FS

func GetFS() embed.FS {
	return dataFS
}

