package arena
type Arena struct { buf []byte; off int }
func New(size int) *Arena { return &Arena{buf: make([]byte, size)} }
func (a *Arena) Alloc(n int) []byte {
	b := a.buf[a.off : a.off+n]
	a.off += n
	return b
}
func (a *Arena) Reset() { a.buf = make([]byte, cap(a.buf)); a.off = 0 }
