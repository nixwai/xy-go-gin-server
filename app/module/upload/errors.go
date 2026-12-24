package upload

import "errors"

// ErrLibvipsUnavailable indicates that image processing requires the libvips build.
var ErrLibvipsUnavailable = errors.New("image processing is unavailable: build with libvips and cgo")
