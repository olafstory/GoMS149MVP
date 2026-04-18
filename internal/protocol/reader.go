package protocol

import (
	"encoding/binary"
	"fmt"
	"io"
	"strconv"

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
	return fmt.Errorf("login: EOF while reading %s", n)
}

func (r *Reader) Remaining() int { return len(r.b) - r.i }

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

// ParseLoginPassword 對應 LoginHandler.login 前段（略過 DB）。
func ParseLoginPassword(payload []byte) (login, password string, err error) {
	r := NewReader(payload)
	if _, err = r.ReadU16(); err != nil { // opcode
		return "", "", err
	}
	// MAC 6 bytes
	for j := 0; j < 6; j++ {
		if _, err = r.ReadU8(); err != nil {
			return "", "", err
		}
	}
	if r.Remaining() < 17 {
		return "", "", r.ErrEOF("skip17")
	}
	r.i += 17
	login, err = r.ReadMapleAsciiString()
	if err != nil {
		return "", "", err
	}
	password, err = r.ReadMapleAsciiString()
	if err != nil {
		return "", "", err
	}
	return login, password, nil
}

// ParseClientHello 對應 CLIENT_HELLO 註冊邏輯。
func ParseClientHello(payload []byte) error {
	r := NewReader(payload)
	op, err := r.ReadU16()
	if err != nil {
		return err
	}
	if op != RecvClientHello {
		return fmt.Errorf("expected CLIENT_HELLO opcode")
	}
	locale, err := r.ReadU8()
	if err != nil {
		return err
	}
	if locale != LocaleTW {
		return fmt.Errorf("locale want %d got %d", LocaleTW, locale)
	}
	ver, err := r.ReadU16()
	if err != nil {
		return err
	}
	if int16(ver) != MapleVersion {
		return fmt.Errorf("version want %d got %d", MapleVersion, ver)
	}
	patchShort, err := r.ReadU16()
	if err != nil {
		return err
	}
	want, err := strconv.Atoi(MaplePatch)
	if err != nil {
		return err
	}
	if int(patchShort) != want {
		return fmt.Errorf("patch want %d got %d", want, patchShort)
	}
	return nil
}

// ParseCheckCharName 讀取創角前檢查名稱封包（opcode 後為 MapleAsciiString）。
func ParseCheckCharName(payload []byte) (name string, err error) {
	r := NewReader(payload)
	if _, err = r.ReadU16(); err != nil {
		return "", err
	}
	return r.ReadMapleAsciiString()
}
