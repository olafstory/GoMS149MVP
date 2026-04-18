package protocol

import (
	"fmt"
	"sort"
	"time"
)

// CreateCharData 由客戶端 CREATE_CHAR（0x1D）解析，供組 ADD_NEW_CHAR_ENTRY。
type CreateCharData struct {
	Name         string
	JobType      int32
	Subcategory  int16
	Gender       byte
	SkinColor    byte
	Face, Hair   int32
	DemonMark    int32
	Top, Bottom  int32
	Cape, Shoes  int32
	Weapon       int32
	Shield       int32
	Resistance   bool
	Mercedes     bool
	Demon        bool
	Phantom      bool
	JobID        int16
	MapID        int32
}

func jobTypeMeta(t int32) (jobID int16, mapID int32, res, mer, dem, pha bool, ok bool) {
	switch t {
	case 0:
		return 3000, 931000000, true, false, false, false, true
	case 1:
		return 0, 100000000, false, false, false, false, true
	case 2:
		return 1000, 130030000, false, false, false, false, true
	case 3:
		return 2000, 914000000, false, false, false, false, true
	case 4:
		return 2001, 900010000, false, false, false, false, true
	case 5:
		return 2002, 910150000, false, true, false, false, true
	case 6:
		return 3001, 931050310, false, false, true, false, true
	case 7:
		return 2003, 915000000, false, false, false, true, true
	case 8:
		return 0, 103050900, false, false, false, false, true
	case 9:
		return 5000, 913070000, false, false, false, false, true
	case 10:
		return 0, 743020100, false, false, false, false, true
	case 13:
		return 0, 3000600, false, false, false, false, true
	default:
		return 0, 0, false, false, false, false, false
	}
}

func isSeparatedSP(job int16) bool {
	j := int32(job)
	return j/1000 == 3 || (j/100 == 22 || j == 2001) || (j/100 == 23 || j == 2002) ||
		(j/100 == 24 || j == 2003) || (j/100 == 51 || j == 5000)
}

func isDemonJob(job int16) bool {
	j := int(job)
	return j == 3001 || (j >= 3100 && j <= 3112)
}

func isMercedesJob(job int16) bool {
	j := int(job)
	return j == 2002 || (j >= 2300 && j <= 2312)
}

// ParseCreateChar 解析 CharacterCreationHandler.CreateChar 讀取順序。
func ParseCreateChar(payload []byte) (*CreateCharData, error) {
	r := NewReader(payload)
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
	jobID, mapID, res, mer, dem, pha, ok := jobTypeMeta(jt)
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
	if dem {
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
	if !(res || mer || dem || pha) {
		bottom, err = r.ReadI32()
		if err != nil {
			return nil, err
		}
	}
	var cape int32
	if pha {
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
	if dem {
		shield, err = r.ReadI32()
		if err != nil {
			return nil, err
		}
	} else if mer {
		shield = 1352000
	}
	return &CreateCharData{
		Name: name, JobType: jt, Subcategory: sub, Gender: gender, SkinColor: skin,
		Face: face, Hair: hair, DemonMark: demonMark, Top: top, Bottom: bottom,
		Cape: cape, Shoes: shoes, Weapon: weapon, Shield: shield,
		Resistance: res, Mercedes: mer, Demon: dem, Phantom: pha,
		JobID: jobID, MapID: mapID,
	}, nil
}


// writeReversedLongRaw 對應 MaplePacketLittleEndianWriter.writeReversedLong(long)。
func (w *Writer) writeReversedLongRaw(v int64) {
	u := uint64(v)
	w.b.WriteByte(byte((u >> 32) & 0xff))
	w.b.WriteByte(byte((u >> 40) & 0xff))
	w.b.WriteByte(byte((u >> 48) & 0xff))
	w.b.WriteByte(byte((u >> 56) & 0xff))
	w.b.WriteByte(byte(u & 0xff))
	w.b.WriteByte(byte((u >> 8) & 0xff))
	w.b.WriteByte(byte((u >> 16) & 0xff))
	w.b.WriteByte(byte((u >> 24) & 0xff))
}

func (w *Writer) writePartTimeDefault() {
	w.WriteU8(0)
	w.writeReversedLongRaw(-2)
	w.WriteI32(0)
	w.WriteU8(0)
}

func (w *Writer) addCharStats(charID int32, d *CreateCharData) error {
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
	w.WriteI64(packetHelperZeroTime)
	w.WriteI32(d.MapID)
	w.WriteU8(0) // spawnpoint
	w.WriteU16(uint16(d.Subcategory))
	if isDemonJob(job) {
		w.WriteI32(d.DemonMark)
	}
	w.WriteU8(0) // fatigue
	w.WriteI32(GameCurrentDate(time.Now()))
	for i := 0; i < 6; i++ {
		w.WriteI32(0)
	}
	for i := 0; i < 6; i++ {
		w.WriteU16(0)
	}
	w.WriteU8(0)
	w.WriteI64(packetHelperZeroTime)
	w.WriteI32(0) // pvp exp
	w.WriteU8(0)  // pvp rank
	w.WriteI32(0) // battle points
	w.WriteU8(6)
	w.WriteI32(0)
	w.writePartTimeDefault()
	for i := 0; i < 54; i++ {
		w.b.WriteByte(0)
	}
	w.WriteU32(0x95FB64D5)
	w.WriteU32(0x137)
	for i := 0; i < 25; i++ {
		w.b.WriteByte(0)
	}
	w.WriteU8(0)
	w.WriteU8(0)
	w.WriteU8(0)
	w.WriteU8(0)
	w.WriteU8(0)
	return nil
}

func (w *Writer) addCharLook(d *CreateCharData) {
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
		w.b.WriteByte(0)
	}
	if isDemonJob(d.JobID) {
		w.WriteI32(d.DemonMark)
	}
}

// AddNewCharEntrySuccess 對應 LoginPacket.addNewCharEntry(chr, true)。
func AddNewCharEntrySuccess(charID int32, d *CreateCharData) ([]byte, error) {
	var w Writer
	w.WriteU16(SendAddNewCharEntry)
	w.WriteU8(0)     // worked
	if err := w.addCharStats(charID, d); err != nil {
		return nil, err
	}
	w.addCharLook(d)
	w.WriteU8(0) // !viewAll
	w.WriteU8(0) // ranking
	return w.Bytes(), nil
}
