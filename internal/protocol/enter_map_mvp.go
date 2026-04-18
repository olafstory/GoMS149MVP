package protocol

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"time"
)

// BuildServerIP 對齊 CField.getServerIP（內層明文，不含 AES 外框）。
func BuildServerIP(ip4 [4]byte, port uint16, charID int32) []byte {
	var w Writer
	w.WriteU16(SendServerIP)
	w.WriteU16(0)
	_, _ = w.b.Write(ip4[:])
	w.WriteU16(port)
	w.WriteI32(charID)
	for i := 0; i < 5; i++ {
		w.WriteU8(0)
	}
	return w.Bytes()
}

func randInt31() int32 {
	var b [4]byte
	_, _ = rand.Read(b[:])
	v := binary.LittleEndian.Uint32(b[:])
	return int32(v & 0x7fffffff)
}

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

// BuildCSUse 對齊 MTSCSPacket.enableCSUse。
func BuildCSUse() []byte {
	var w Writer
	w.WriteU16(SendCSUse)
	w.WriteU8(1)
	w.WriteI32(0)
	return w.Bytes()
}

// BuildTempStatsReset 對齊 CWvsContext.temporaryStats_Reset。
func BuildTempStatsReset() []byte {
	var w Writer
	w.WriteU16(SendTempStatsReset)
	return w.Bytes()
}

// DefaultSpawnForMap 依地圖給合理座標與 foothold（與真實 portal 接近，避免 (100,100) 無效導致角色不渲染）。
func DefaultSpawnForMap(mapID int32) (x, y, fh int16) {
	switch mapID {
	case 100000000: // Henesys / 射手村
		return -154, 91, 7
	default:
		return 100, 100, 0
	}
}

// BuildPendantSlotInactive 對齊 CWvsContext.pendantSlot(false)。
func BuildPendantSlotInactive() []byte {
	var w Writer
	w.WriteU16(SendPendantSlot)
	w.WriteU8(0)
	return w.Bytes()
}

// BuildQuickSlotEmpty 對齊 CField.quickSlot(null)（flag=0，不寫 8×int）。
func BuildQuickSlotEmpty() []byte {
	var w Writer
	w.WriteU16(SendQuickSlot)
	w.WriteU8(0)
	return w.Bytes()
}

// BuildShowChronosphere 對齊 CField.ShowChronosphere（DAY_OF_CHRONOSPHERE）。
func BuildShowChronosphere(mf, cs int32) []byte {
	var w Writer
	w.WriteU16(SendDayOfChronosphere)
	w.WriteI32(mf)
	w.WriteI32(cs)
	return w.Bytes()
}

// BuildSpawnPlayerSelf 對齊 CField.spawnPlayerMapobject（無 buff、無公會、無寵／戒指；足以上線站立）。
func BuildSpawnPlayerSelf(charID int32, d *CreateCharData, posX, posY, foothold int16) ([]byte, error) {
	magic := randInt31()
	var w Writer
	w.WriteU16(SendSpawnPlayer)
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
	w.addCharLook(d)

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

// BuildEnableActions 對齊 CWvsContext.enableActions → updatePlayerStats(空 map, itemReaction=true, null)。
// 149 CWvsContext.java：writeLong(mask) 後尚有 SetSecondaryStatChangedPoint(byte 0)、SetBattleRecoveryInfo 開頭(byte 0)，共 2 byte，不可省略。
func BuildEnableActions() []byte {
	var w Writer
	w.WriteU16(SendUpdateStats)
	w.WriteU8(1)
	w.WriteI64(0)
	w.WriteU8(0)
	w.WriteU8(0)
	return w.Bytes()
}

// BuildKeymapEmpty 對齊 CField.getKeymap（MapleKeyLayout.writeData：空鍵位時先寫 1 即結束）。
func BuildKeymapEmpty() []byte {
	var w Writer
	w.WriteU16(SendKeymap)
	w.WriteU8(1)
	return w.Bytes()
}

// BuildInventoryStatusNoop 對齊 CWvsContext.InventoryPacket.getInventoryStatus。
func BuildInventoryStatusNoop() []byte {
	var w Writer
	w.WriteU16(SendInventoryOperation)
	w.WriteU8(0)
	w.WriteU8(0)
	w.WriteU8(0)
	return w.Bytes()
}

// MVPGameEnterPackets 產生 PLAYER_LOGGEDIN 後需依序送出的內層封包（明文）。
// 順序對齊 149 InterServerHandler.Loggedin：WARP→CS→TEMP→addPlayer(SPAWN)→getKeymap→pendant→quick→Chronosphere→getInventoryStatus，
// 最後送 enableActions 解鎖（官方多處失敗路徑亦會送）。
func MVPGameEnterPackets(channel1Based int, charID, accID int32, d *CreateCharData) ([][]byte, error) {
	warp, err := BuildWarpToMapCharInfo(channel1Based, charID, accID, d)
	if err != nil {
		return nil, fmt.Errorf("warp: %w", err)
	}
	sx, sy, sfh := DefaultSpawnForMap(d.MapID)
	spawn, err := BuildSpawnPlayerSelf(charID, d, sx, sy, sfh)
	if err != nil {
		return nil, fmt.Errorf("spawn: %w", err)
	}
	return [][]byte{
		warp,
		BuildCSUse(),
		BuildTempStatsReset(),
		spawn,
		BuildKeymapEmpty(),
		BuildPendantSlotInactive(),
		BuildQuickSlotEmpty(),
		BuildShowChronosphere(0, 0),
		BuildInventoryStatusNoop(),
		BuildEnableActions(),
	}, nil
}
