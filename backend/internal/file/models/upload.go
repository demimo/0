package models

import "io"

// Upload — входящий файл. Поток закрывает тот, кто его открыл.
type Upload struct {
	Reader io.Reader
	Name   string
	Type   string
	Size   int64
}

// Close освобождает открытый файл формы. Для сообщения без вложения или
// потока в памяти закрывать нечего.
func (u *Upload) Close() error {
	if u == nil {
		return nil
	}
	if closer, ok := u.Reader.(io.Closer); ok {
		return closer.Close()
	}
	return nil
}
