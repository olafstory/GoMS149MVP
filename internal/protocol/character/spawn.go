package character

import (
	"olafgo/internal/codec"
	"olafgo/internal/protocol"
)

// BuildSpawnPlayerSelf 對齊 CField.spawnPlayerMapobject（無 buff、無公會、無寵／戒指；足以上線站立）。
func BuildSpawnPlayerSelf(charID int32, d *Data, posX, posY, foothold int16) ([]byte, error) {
	magic := randInt31()
	var w codec.Writer
	w.WriteU16(protocol.SendSpawnPlayer)
	w.WriteI32(charID)
	w.WriteU8(1) // level
	if err := w.WriteMapleAsciiString(d.Name); err != nil {
		return nil, err
	}
	if err := w.WriteMapleAsciiString(""); err != nil { // ultimate explorer
		return nil, err
	}
	w.WriteI32(0)
	w.WriteI32(0) // guild

	const mask0 = int32(-16777216) // 0xFF000000
	const mask1 = int32(0x00028000)
	w.WriteI32(mask0)
	for i := 1; i < 8; i++ {
		if i == 1 {
			w.WriteI32(mask1)
		} else {
			w.WriteI32(0)
		}
	}
	// buff value list empty
	w.WriteI32(-1)

	// dummy buff blocks（對齊 149 CField.java:2550-2595）
	w.WriteI32(0)
	w.WriteI64(0)
	w.WriteU8(1)
	w.WriteI32(magic)
	w.WriteU16(0)
	w.WriteI64(0)
	w.WriteU8(1)
	w.WriteI32(magic)
	w.WriteU16(0)
	w.WriteI64(0)
	w.WriteU8(1)
	w.WriteI32(magic)
	w.WriteU16(0)
	w.WriteI64(0) // no mount
	w.WriteU8(1)
	w.WriteI32(magic)
	w.WriteI64(0)
	w.WriteU8(1)
	w.WriteI32(magic)
	w.WriteI32(0)
	w.WriteI64(0)
	w.WriteU8(0)
	w.WriteU16(0)
	w.WriteU8(1)
	w.WriteI32(magic)
	for i := 0; i < 16; i++ {
		w.WriteU8(0)
	}
	w.WriteU8(1)
	w.WriteI32(magic)
	w.WriteU16(0)
	w.WriteI64(0)
	w.WriteU8(1)
	w.WriteI32(magic)

	w.WriteI16(d.JobID)
	w.WriteI16(d.Subcategory)
	writeCharLook(&w, d)

	w.WriteI32(0)
	w.WriteI32(0)
	w.WriteI32(0)
	w.WriteI32(0)
	w.WriteI32(0)
	w.WriteI32(0) // cash count 5110000
	w.WriteI32(0) // item effect
	w.WriteI32(0)
	w.WriteI32(0) // title
	w.WriteI32(0)
	w.WriteI32(0)
	w.WriteI32(0)
	w.WriteI32(-1)
	w.WriteU8(0)
	w.WriteI32(0) // chair
	w.WriteI32(0)
	w.WriteI16(posX)
	w.WriteI16(posY)
	w.WriteU8(0) // stance
	w.WriteI16(foothold)
	w.WriteU8(0) // pets end
	w.WriteI32(0)
	w.WriteI32(0)
	w.WriteI32(0) // mount
	w.WriteU8(0) // announce box
	w.WriteU8(0) // chalkboard
	w.WriteU8(0) // friend rings
	w.WriteU8(0) // crush rings
	w.WriteU8(0) // marriage rings
	w.WriteU8(0)
	w.WriteU8(0) // berserk
	w.WriteI32(0)
	return w.Bytes(), nil
}
