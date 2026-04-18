package codec

import (
	"encoding/binary"
	"fmt"
	"io"

	"golang.org/x/text/encoding/traditionalchinese"
	"golang.org/x/text/transform"
)

// Reader 小端讀取（字串 Big5）。
type Reader struct {
	b []byte
	i int
}

func NewReader(p []byte) *Reader { return &Reader{b: p} }

func (r *Reader) ErrEOF(n string) error {
	return fmt.Errorf("read: EOF while reading %s", n)
}

func (r *Reader) Remaining() int { return len(r.b) - r.i }

// Skip 跳過 n 位元組；範圍不足時回 ErrEOF。
func (r *Reader) Skip(n int) error {
	if n < 0 || r.i+n > len(r.b) {
		return r.ErrEOF(fmt.Sprintf("skip %d", n))
	}
	r.i += n
	return nil
}

func (r *Reader) ReadU8() (byte, error) {
	if r.i >= len(r.b) {
		return 0, r.ErrEOF("u8")
	}
	v := r.b[r.i]
	r.i++
	return v, nil
}

func (r *Reader) ReadU16() (uint16, error) {
	if r.i+2 > len(r.b) {
		return 0, r.ErrEOF("u16")
	}
	v := binary.LittleEndian.Uint16(r.b[r.i:])
	r.i += 2
	return v, nil
}

func (r *Reader) ReadI16() (int16, error) {
	u, err := r.ReadU16()
	if err != nil {
		return 0, err
	}
	return int16(u), nil
}

func (r *Reader) ReadI32() (int32, error) {
	if r.i+4 > len(r.b) {
		return 0, r.ErrEOF("i32")
	}
	v := int32(binary.LittleEndian.Uint32(r.b[r.i:]))
	r.i += 4
	return v, nil
}

// ReadN 讀取 n 位元組（小緩衝用，如 MAC）。
func (r *Reader) ReadN(n int) ([]byte, error) {
	if n < 0 || r.i+n > len(r.b) {
		return nil, r.ErrEOF(fmt.Sprintf("%d raw bytes", n))
	}
	out := append([]byte(nil), r.b[r.i:r.i+n]...)
	r.i += n
	return out, nil
}

func (r *Reader) ReadMapleAsciiString() (string, error) {
	n, err := r.ReadU16()
	if err != nil {
		return "", err
	}
	if r.i+int(n) > len(r.b) {
		return "", r.ErrEOF("maple string")
	}
	raw := r.b[r.i : r.i+int(n)]
	r.i += int(n)
	dec, err := io.ReadAll(transform.NewReader(
		&sliceReader{raw}, traditionalchinese.Big5.NewDecoder()))
	if err != nil {
		return "", err
	}
	return string(dec), nil
}

type sliceReader struct{ b []byte }

func (s *sliceReader) Read(p []byte) (int, error) {
	if len(s.b) == 0 {
		return 0, io.EOF
	}
	n := copy(p, s.b)
	s.b = s.b[n:]
	return n, nil
}
