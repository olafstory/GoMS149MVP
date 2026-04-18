package character

import (
	"fmt"
	"sort"
	"time"

	"olafgo/internal/codec"
	"olafgo/internal/protocol"
)

// Parse 解析 CharacterCreationHandler.CreateChar 讀取順序。
func Parse(payload []byte) (*Data, error) {
	r := codec.NewReader(payload)
	if _, err := r.ReadU16(); err != nil {
		return nil, err
	}
	name, err := r.ReadMapleAsciiString()
	if err != nil {
		return nil, err
	}
	jt, err := r.ReadI32()
	if err != nil {
		return nil, err
	}
	meta, ok := jobTypeMeta(jt)
	if !ok {
		return nil, fmt.Errorf("create_char: 不支援的 job_type %d", jt)
	}
	sub, err := r.ReadI16()
	if err != nil {
		return nil, err
	}
	gender, err := r.ReadU8()
	if err != nil {
		return nil, err
	}
	skin, err := r.ReadU8()
	if err != nil {
		return nil, err
	}
	if _, err = r.ReadU8(); err != nil { // unk
		return nil, err
	}
	face, err := r.ReadI32()
	if err != nil {
		return nil, err
	}
	hair, err := r.ReadI32()
	if err != nil {
		return nil, err
	}
	var demonMark int32
	if meta.Demon {
		demonMark, err = r.ReadI32()
		if err != nil {
			return nil, err
		}
	}
	top, err := r.ReadI32()
	if err != nil {
		return nil, err
	}
	var bottom int32
	if !(meta.Resistance || meta.Mercedes || meta.Demon || meta.Phantom) {
		bottom, err = r.ReadI32()
		if err != nil {
			return nil, err
		}
	}
	var cape int32
	if meta.Phantom {
		cape, err = r.ReadI32()
		if err != nil {
			return nil, err
		}
	}
	shoes, err := r.ReadI32()
	if err != nil {
		return nil, err
	}
	weapon, err := r.ReadI32()
	if err != nil {
		return nil, err
	}
	var shield int32
	if meta.Demon {
		shield, err = r.ReadI32()
		if err != nil {
			return nil, err
		}
	} else if meta.Mercedes {
		shield = 1352000
	}
	return &Data{
		Name: name, JobType: jt, Subcategory: sub, Gender: gender, SkinColor: skin,
		Face: face, Hair: hair, DemonMark: demonMark, Top: top, Bottom: bottom,
		Cape: cape, Shoes: shoes, Weapon: weapon, Shield: shield,
		Resistance: meta.Resistance, Mercedes: meta.Mercedes, Demon: meta.Demon, Phantom: meta.Phantom,
		JobID: meta.JobID, MapID: meta.MapID,
	}, nil
}

// writePartTimeDefault 寫入 addCharStats 中「打工時間」區塊的預設值（-2 reversed long）。
func writePartTimeDefault(w *codec.Writer) {
	w.WriteU8(0)
	w.WriteReversedLong(-2)
	w.WriteI32(0)
	w.WriteU8(0)
}

func writeCharStats(w *codec.Writer, charID int32, d *Data) {
	job := d.JobID
	w.WriteI32(charID)
	w.WriteFixedASCII15(d.Name)
	w.WriteU8(d.Gender)
	w.WriteU8(d.SkinColor)
	w.WriteI32(d.Face)
	w.WriteI32(d.Hair)
	w.WriteU8(1) // level
	w.WriteU16(uint16(job))
	// connectData: str dex int luk, hp maxhp mp maxmp
	w.WriteU16(12)
	w.WriteU16(5)
	w.WriteU16(4)
	w.WriteU16(4)
	w.WriteI32(50)
	w.WriteI32(50)
	w.WriteI32(50)
	w.WriteI32(50)
	w.WriteU16(0) // remaining AP
	if isSeparatedSP(job) {
		w.WriteU8(0) // remaining SP blocks count 0
	} else {
		w.WriteU16(0)
	}
	w.WriteI32(0) // exp
	w.WriteI32(0) // fame
	w.WriteI32(0) // gach exp
	w.WriteI64(codec.ZeroTime)
	w.WriteI32(d.MapID)
	w.WriteU8(0) // spawnpoint
	w.WriteU16(uint16(d.Subcategory))
	if isDemonJob(job) {
		w.WriteI32(d.DemonMark)
	}
	w.WriteU8(0) // fatigue
	w.WriteI32(codec.GameCurrentDate(time.Now()))
	for i := 0; i < 6; i++ {
		w.WriteI32(0)
	}
	for i := 0; i < 6; i++ {
		w.WriteU16(0)
	}
	w.WriteU8(0)
	w.WriteI64(codec.ZeroTime)
	w.WriteI32(0) // pvp exp
	w.WriteU8(0)  // pvp rank
	w.WriteI32(0) // battle points
	w.WriteU8(6)
	w.WriteI32(0)
	writePartTimeDefault(w)
	for i := 0; i < 54; i++ {
		w.WriteU8(0)
	}
	w.WriteU32(0x95FB64D5)
	w.WriteU32(0x137)
	for i := 0; i < 25; i++ {
		w.WriteU8(0)
	}
	w.WriteU8(0)
	w.WriteU8(0)
	w.WriteU8(0)
	w.WriteU8(0)
	w.WriteU8(0)
}

func writeCharLook(w *codec.Writer, d *Data) {
	job := int32(d.JobID)
	w.WriteU8(d.Gender)
	w.WriteU8(d.SkinColor)
	w.WriteI32(d.Face)
	w.WriteI32(job)
	w.WriteU8(0) // mega==true -> 0
	w.WriteI32(d.Hair)

	equip := map[byte]int32{}
	if d.Top > 0 {
		equip[5] = d.Top
	}
	if d.Bottom > 0 {
		equip[6] = d.Bottom
	}
	if d.Shoes > 0 {
		equip[7] = d.Shoes
	}
	if d.Weapon > 0 {
		equip[11] = d.Weapon
	}
	if d.Cape > 0 {
		equip[9] = d.Cape
	}
	if d.Shield > 0 {
		equip[10] = d.Shield
	}
	var keys []int
	for k := range equip {
		keys = append(keys, int(k))
	}
	sort.Ints(keys)
	for _, k := range keys {
		w.WriteU8(byte(k))
		w.WriteI32(equip[byte(k)])
	}
	w.WriteU8(0xff)
	w.WriteU8(0xff)
	w.WriteU8(0xff)
	w.WriteI32(0)
	if isMercedesJob(d.JobID) {
		w.WriteU8(1)
	} else {
		w.WriteU8(0)
	}
	for i := 0; i < 12; i++ {
		w.WriteU8(0)
	}
	if isDemonJob(d.JobID) {
		w.WriteI32(d.DemonMark)
	}
}

// AddNewCharEntrySuccess 對應 LoginPacket.addNewCharEntry(chr, true)。
func AddNewCharEntrySuccess(charID int32, d *Data) ([]byte, error) {
	var w codec.Writer
	w.WriteU16(protocol.SendAddNewCharEntry)
	w.WriteU8(0) // worked
	writeCharStats(&w, charID, d)
	writeCharLook(&w, d)
	w.WriteU8(0) // !viewAll
	w.WriteU8(0) // ranking
	return w.Bytes(), nil
}
