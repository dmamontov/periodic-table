package models

import "errors"

var ErrNotFound = errors.New("catalog record not found")

type MediaObject struct {
	Sha256      string
	Bytes       int32
	ContentType string
}
