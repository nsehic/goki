package iohelper

import (
	"io"
)

type closeableComparable interface {
	io.Closer
	comparable
}

func HandleClose[T closeableComparable](closer T, errorFn func(error)) {
	var zero T
	if closer == zero {
		return
	}
	if err := closer.Close(); err != nil {
		errorFn(err)
	}
}
