package image

import "io"

type ImageModel struct {
	Stream        io.ReadCloser
	Type          *string
	ContentLength *int64
}
