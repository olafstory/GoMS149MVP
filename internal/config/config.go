// Package config 集中 MVP 時期散落各處的硬編碼值；日後要改接設定檔或環境變數，從這裡擴。
package config

// WorldName 回傳給客戶端 SERVER_LIST 的世界名稱（同時作為 channel 名前綴）。
const WorldName = "Olaf"

// WorldEventMsg 是 SERVER_LIST 的 event message 欄位。
const WorldEventMsg = "olafgo"

// FakeCharStartID 無資料庫時創角 cid 的起始值；實際分配由 atomic 遞增。
const FakeCharStartID uint32 = 100000
