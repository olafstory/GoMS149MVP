package protocol

// SendPacketOpcode（SendPacketOpcode.java static 區塊）— 目前僅登入／創角路徑會用到。
const (
	SendLoginStatus     uint16 = 0x00
	SendServerList      uint16 = 0x02
	SendCharList        uint16 = 0x03
	SendCharNameResp    uint16 = 0x05
	SendAddNewCharEntry uint16 = 0x06
	SendServerStatus    uint16 = 0x01 // 介於 LOGIN_STATUS 與 SERVERLIST 之間（未在 static 顯式指派時常見值）
	SendLoginAuth       uint16 = 0x26
	SendLoginWelcome    uint16 = 0xDA
	SendServerIP        uint16 = 0x04
	SendCSUse           uint16 = 0x0A
	SendTempStatsReset  uint16 = 0x30
	SendWarpToMap       uint16 = 0xD5
	SendSpawnPlayer          uint16 = 0x104
	SendUpdateStats          uint16 = 0x2C  // CWvsContext.enableActions（空 mask）
	SendInventoryOperation   uint16 = 0x2A  // InventoryPacket.getInventoryStatus
	SendKeymap               uint16 = 0x27B // CField.getKeymap（空鍵位）
	SendPendantSlot          uint16 = 0x83  // CWvsContext.pendantSlot
	SendQuickSlot            uint16 = 0xF4  // CField.quickSlot（無自訂欄位）
	SendDayOfChronosphere    uint16 = 0x2AA // CField.ShowChronosphere
)

// RecvPacketOpcode（RecvPacketOpcode.java static）。
const (
	RecvClientHello        uint16 = 0x14
	RecvLoginPassword      uint16 = 0x15
	RecvCheckCharName      uint16 = 0x1C
	RecvCreateChar         uint16 = 0x1D
	RecvCharSelectNoPic    uint16 = 0x1A
	RecvCharListReq        uint16 = 0x19
	RecvPong               uint16 = 0x21
	RecvInvalidDecoding    uint16 = 0x22 // 客戶端 INVALID_DECODING 探測（149 PacketHandlerRegistrar 僅記錄字串）
	RecvClientStart        uint16 = 0x29
	RecvLoginAuth          uint16 = 0x41
	RecvPlayerLoggedIn     uint16 = 0x1B // InterServerHandler.Loggedin
	RecvClientProbe3E      uint16 = 0x3E
	RecvServerStatusQ      uint16 = 0x40
	RecvClientPostLoginBlob uint16 = 0x44
	RecvChangeKeymap       uint16 = 0xED
	RecvUseTitle           uint16 = 0x62  // PlayerHandler.UseTitle
	RecvQuestAction        uint16 = 0xB8  // QuestHandler.handleQuestAction
	RecvStolenTick         uint16 = 0x132 // noop（149 空 handler）
	RecvQuickSlot          uint16 = 0x131 // PlayerHandler.QuickSlot（8×int 鍵位資料）
	RecvProbe1A0           uint16 = 0x1A0 // 未列於 149 RecvPacketOpcode；常見 2-byte 探測
)

// PacketHelper.FT_UT_OFFSET
const ftUtOffset int64 = 116444592000000000
