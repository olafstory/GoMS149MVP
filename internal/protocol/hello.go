package protocol

import (
	"unicode/utf8"

	"olafgo/internal/codec"
)

// BuildHello 
func BuildHello(version int16, patch string, ivRecv, ivSend [4]byte) ([]byte, error) {
	first := int16(13 + utf8.RuneCountInString(patch))
	var w codec.Writer
	w.WriteI16(first)
	w.WriteI16(version)
	if err := w.WriteMapleAsciiString(patch); err != nil {
		return nil, err
	}
	w.WriteBytes(ivRecv[:])
	w.WriteBytes(ivSend[:])
	w.WriteU8(LocaleTW)
	return w.Bytes(), nil
}

// DefaultHello
func DefaultHello(ivRecv, ivSend [4]byte) ([]byte, error) {
	return BuildHello(MapleVersion, MaplePatch, ivRecv, ivSend)
}
