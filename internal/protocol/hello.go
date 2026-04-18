package protocol

import (
	"unicode/utf8"

	"olafgo/internal/codec"
)

// BuildHello 產生 LoginPacket.getHello 內層封包（不含 Netty encoder 可能加上的 AES 外殼）。
// 149 channelActive 先 writeAndFlush 再設 CLIENT_KEY，Hello 通常以「明文內層」送出。
func BuildHello(version int16, patch string, ivRecv, ivSend [4]byte) ([]byte, error) {
	// Java: writeShort(13 + ServerConstants.MAPLE_PATCH.length()) — String.length()（字元數）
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

// DefaultHello 使用與 149 相同的版本與 patch 字串。
func DefaultHello(ivRecv, ivSend [4]byte) ([]byte, error) {
	return BuildHello(MapleVersion, MaplePatch, ivRecv, ivSend)
}
