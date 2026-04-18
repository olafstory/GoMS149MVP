package protocol

import (
	"time"
)

func writeItemPositionEquipped(w *Writer, equipSlotNeg int8) {
	pos := int16(-int16(equipSlotNeg))
	if pos > 100 && pos < 1000 {
		pos -= 100
	}
	w.WriteI16(pos)
}

// addItemInfoEquipMVP 對齊 PacketHelper.addItemInfo（Equip、無 uniqueId、過期用 MAX_TIME）。
func addItemInfoEquipMVP(w *Writer, itemID int32) error {
	w.WriteU8(1) // equip type
	w.WriteI32(itemID)
	w.WriteU8(0) // hasUniqueId
	w.WriteI64(PacketHelperGetTime(-1))
	w.WriteI32(-1) // extended slot index
	// Equip stats（全預設，與新裝一致）
	w.WriteU8(0)  // upgrade slots
	w.WriteU8(0)  // level
	w.WriteU16(0) // str
	w.WriteU16(0) // dex
	w.WriteU16(0) // int
	w.WriteU16(0) // luk
	w.WriteU16(0) // hp
	w.WriteU16(0) // mp
	w.WriteU16(0) // watk
	w.WriteU16(0) // matk
	w.WriteU16(0) // wdef
	w.WriteU16(0) // mdef
	w.WriteU16(0) // acc
	w.WriteU16(0) // avoid
	w.WriteU16(0) // hands
	w.WriteU16(0) // speed
	w.WriteU16(0) // jump
	w.WriteMapleAsciiStringASCII("")
	w.WriteI32(0) // flag
	w.WriteU8(0)  // incSkill
	w.WriteU8(0)  // item level
	w.WriteI32(0) // item exp %
	w.WriteI32(-1)
	w.WriteI32(0) // vicious
	w.WriteU16(0) // pvp damage
	w.WriteU8(0)  // state
	w.WriteU8(0)  // enhance
	w.WriteU16(0) // pot 1-5
	w.WriteU16(0)
	w.WriteU16(0)
	w.WriteU16(0)
	w.WriteU16(0)
	w.WriteU16(0) // socket state
	// v149：writeShort(socket % 10000)；socket=-1 時 Java 為 -1，wire 為 0xFFFF（非 0）
	w.WriteI16(-1)
	w.WriteI16(-1)
	w.WriteI16(-1)
	w.WriteI64(-1) // inventory id
	w.WriteI64(packetHelperZeroTime)
	w.WriteI32(-1)
	w.WriteU16(0)
	return nil
}

func addInventoryInfoMVP(w *Writer, charID int32, d *CreateCharData) error {
	w.WriteI32(0) // meso
	w.WriteI32(charID)
	w.WriteI32(0)
	w.WriteI32(0)
	w.WriteI32(0)
	w.WriteU8(24) // equip slots
	w.WriteU8(24) // use
	w.WriteU8(24) // setup
	w.WriteU8(24) // etc
	w.WriteU8(96) // cash
	w.WriteI64(packetHelperZeroTime)

	type slotItem struct {
		slot int8
		id   int32
	}
	var items []slotItem
	add := func(slot int8, id int32) {
		if id > 0 {
			items = append(items, slotItem{slot, id})
		}
	}
	add(-5, d.Top)
	add(-6, d.Bottom)
	add(-7, d.Shoes)
	add(-9, d.Cape)
	add(-10, d.Shield)
	add(-11, d.Weapon)
	for _, it := range items {
		writeItemPositionEquipped(w, it.slot)
		if err := addItemInfoEquipMVP(w, it.id); err != nil {
			return err
		}
	}
	w.WriteU16(0) // nx equipped (-100..-999)
	w.WriteU16(0) // equip bag
	w.WriteU16(0) // evan
	w.WriteU16(0) // mech
	w.WriteU16(0) // android
	w.WriteU16(0) // totem
	w.WriteU16(0) // use inventory
	w.WriteU8(0)  // setup inventory
	w.WriteU8(0)  // etc inventory
	w.WriteU8(0)  // cash inventory
	w.WriteU8(0)  // extended slots（無擴充欄）
	w.WriteI32(-1)
	w.WriteI32(0)
	w.WriteI32(0)
	w.WriteU8(0)
	return nil
}

func addSkillInfoEmpty(w *Writer) {
	// 對齊 PacketHelper.addSkillInfo(mplew, chr, false)：空技能為
	// write(0) + writeShort(0)×3 區塊（每區塊 count + writeShort(0) 結尾）共 6 個 short，勿多寫。
	w.WriteU8(0) // not useOld
	w.WriteU16(0)
	w.WriteU16(0)
	w.WriteU16(0)
	w.WriteU16(0)
	w.WriteU16(0)
	w.WriteU16(0)
}

func addCoolDownEmpty(w *Writer) { w.WriteU16(0) }

func addQuestInfoEmpty(w *Writer) {
	w.WriteU8(1)
	w.WriteU16(0)
	w.WriteU8(1)
	w.WriteU16(0)
}

func addRingInfoCharInfoEmpty(w *Writer) {
	w.WriteU16(0)
	w.WriteU16(0)
	w.WriteU16(0)
	w.WriteU16(0)
}

func addRocksInfoEmpty(w *Writer) {
	for i := 0; i < 5+10+13; i++ {
		w.WriteI32(0)
	}
}

func writeQuestInfoPacketEmpty(w *Writer) { w.WriteU16(0) }

func addStealSkillsEmpty(w *Writer) {
	padInts := func(n int) {
		for i := 0; i < n; i++ {
			w.WriteI32(0)
		}
	}
	padInts(4) // job 1
	padInts(4) // job 2
	padInts(3) // job 3
	padInts(2) // job 4
	for i := 0; i < 4; i++ {
		w.WriteI32(0)
	}
}

func addAbilityEmpty(w *Writer) { w.WriteU16(0) }

func addHonorEmpty(w *Writer) {
	w.WriteI32(0)
	w.WriteI32(0)
}

func addCoreAuraMVP(w *Writer, charID int32) {
	expire := time.Now().UnixMilli() + 24*3600*1000
	w.WriteI32(0) // aura row id
	w.WriteI32(charID)
	w.WriteI32(0) // skill level
	w.WriteI32(0)
	w.WriteI32(0)
	w.WriteI32(0)
	w.WriteI32(0)
	w.WriteI32(0)
	w.WriteI32(5) // att
	w.WriteI32(5) // dex
	w.WriteI32(5) // luk
	w.WriteI32(0) // magic
	w.WriteI32(5) // int
	w.WriteI32(5) // str
	w.WriteI32(0)
	w.WriteI32(5) // total
	w.WriteI32(0)
	w.WriteI32(0)
	w.WriteI64(PacketHelperGetTime(expire))
	w.WriteI32(0)
	w.WriteU8(0) // 蒼龍俠客
}

func addRedLeafMVP(w *Writer, accID, charID int32) {
	idarr := []int32{9410165, 9410166, 9410167, 9410168}
	w.WriteI32(accID)
	w.WriteI32(charID)
	w.WriteI32(4)
	w.WriteI32(0)
	for _, id := range idarr {
		w.WriteI32(id)
		w.WriteI32(0)
	}
}

func addCharacterInfoMVP(w *Writer, charID, accID int32, d *CreateCharData) error {
	w.WriteI64(-1)
	for i := 0; i < 7; i++ {
		w.WriteU8(0)
	}
	if err := w.addCharStats(charID, d); err != nil {
		return err
	}
	w.WriteU8(50) // buddy capacity（與常見新角一致）
	w.WriteU8(0)  // bless fairy
	w.WriteU8(0)  // bless empress
	w.WriteU8(0)  // ultimate explorer
	w.WriteI64(packetHelperZeroTime)
	if err := addInventoryInfoMVP(w, charID, d); err != nil {
		return err
	}
	addSkillInfoEmpty(w)
	addCoolDownEmpty(w)
	addQuestInfoEmpty(w)
	addRingInfoCharInfoEmpty(w)
	addRocksInfoEmpty(w)
	writeQuestInfoPacketEmpty(w)
	j := int(d.JobID)
	if j >= 3300 && j <= 3312 {
		w.WriteU8(0)
		for i := 0; i < 20; i++ {
			w.WriteU8(0)
		}
	}
	w.WriteU16(0)
	w.WriteU16(0)
	addStealSkillsEmpty(w)
	addAbilityEmpty(w)
	addHonorEmpty(w)
	addCoreAuraMVP(w, charID)
	w.WriteU16(0)
	w.WriteU16(0)
	addRedLeafMVP(w, accID, charID)
	return nil
}

// BuildWarpToMapCharInfo 對齊 CField.getCharInfo（首次進頻道 WARP_TO_MAP 0xD5）。
// channel1Based 為頻道編號（1..N），內層寫入 channel-1。
func BuildWarpToMapCharInfo(channel1Based int, charID, accID int32, d *CreateCharData) ([]byte, error) {
	if channel1Based < 1 {
		channel1Based = 1
	}
	var w Writer
	w.WriteU16(SendWarpToMap)
	w.WriteI32(int32(channel1Based - 1))
	w.WriteU8(0)
	w.WriteI32(0)
	w.WriteU8(1)
	w.WriteI32(0)
	w.WriteU8(1)
	w.WriteU16(0)
	// CRand connectData（三個 int32）
	w.WriteI32(randInt31())
	w.WriteI32(randInt31())
	w.WriteI32(randInt31())
	if err := addCharacterInfoMVP(&w, charID, accID, d); err != nil {
		return nil, err
	}
	for i := 0; i < 16; i++ {
		w.WriteU8(0)
	}
	// 149 CField.getCharInfo：writeLong(PacketHelper.getTime(ms)) — 標準小端 int64，非 LoginPacket 的 writeReversedLong。
	w.WriteI64(PacketHelperGetTime(time.Now().UnixMilli()))
	w.WriteI32(100)
	w.WriteU8(0)
	w.WriteU8(0)
	w.WriteU8(1)
	return w.Bytes(), nil
}
