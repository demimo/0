package models

import "io"

type Upload struct {
	Reader io.Reader
	Name   string
	Type   string
	Size   int64
}

func (u *Upload) Close() error {
	if u == nil {
		return nil
	}
	if closer, ok := u.Reader.(io.Closer); ok {
		return closer.Close()
	}
	return nil
}
