package app

// Buffer a simple buffer by simple boy
type Buffer struct {
	data []byte
}

func (b *Buffer) WriteBytes(d []byte) {
	b.data = append(b.data, d...)
}

func (b *Buffer) WriteByte(d byte) {
	b.data = append(b.data, d)
}

func (b *Buffer) Fresh() {
	b.data = []byte{}
}

func (b *Buffer) GetBytes() []byte {
	return b.data
}
