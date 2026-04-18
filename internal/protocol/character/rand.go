package character

import (
	"crypto/rand"
	"encoding/binary"
)

// randInt31 產 0..2^31-1 非負亂數，對齊 Java CRand 的 dummy connectData / buff magic。
func randInt31() int32 {
	var b [4]byte
	_, _ = rand.Read(b[:])
	v := binary.LittleEndian.Uint32(b[:])
	return int32(v & 0x7fffffff)
}
