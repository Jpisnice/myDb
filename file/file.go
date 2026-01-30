package file

import (
	"errors"
)

type Page struct {
	bytes []byte
}

func NewPage(size int) *Page {
	return &Page{
		bytes: make([]byte, size),
	}
}

func (p *Page) Write(offset int, data []byte) (int, error) {
	if offset+len(data) > p.Size() {
		return 0, errors.New("Data exceeds page bounds")
	}

	n := copy(p.bytes[offset:], data)

	return n, nil
}

func (p *Page) Read(offset int, dst []byte) int {
	return copy(dst, p.bytes[offset:])
}

func (p *Page) Size() int {
	return len(p.bytes)
}

func (p *Page) Bytes() []byte {
	return p.bytes
}