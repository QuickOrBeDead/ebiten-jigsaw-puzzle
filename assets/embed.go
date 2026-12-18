package assets

import "embed"

//go:embed fonts/*
//go:embed audio/*
//go:embed pictures/*
//go:embed props/*
var Assets embed.FS
