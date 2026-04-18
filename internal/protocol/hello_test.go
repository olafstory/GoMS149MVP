package protocol

import (
	"encoding/hex"
	"testing"
)

func TestDefaultHello_FixedIV_MatchesJava(t *testing.T) {
	b, err := DefaultHello(FixedIVRecv, FixedIVSend)
	if err != nil {
		t.Fatal(err)
	}
	want, _ := hex.DecodeString("0e009500010032087d9ba92ce74d2106")
	if len(b) != len(want) {
		t.Fatalf("len got %d want %d", len(b), len(want))
	}
	for i := range b {
		if b[i] != want[i] {
			t.Fatalf("byte %d: got %02x want %02x", i, b[i], want[i])
		}
	}
}
