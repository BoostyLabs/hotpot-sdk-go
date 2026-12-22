package types

import (
	"encoding/json"
	"testing"
)

func TestRgbClaimOffer_Unmarshal(t *testing.T) {
	vout := uint32(0)
	amount := uint64(100)
	raw := `{
		"psbt": "cHNidP8=",
		"secret": "ab",
		"witness_invoice": "wvout:bcrt:rgb1...",
		"lock_txid": "aa",
		"lock_vout": 0,
		"asset_id": "rgb:example",
		"asset_amount": 100
	}`
	var offer RgbClaimOffer
	if err := json.Unmarshal([]byte(raw), &offer); err != nil {
		t.Fatal(err)
	}
	if offer.Secret != "ab" || offer.AssetID != "rgb:example" {
		t.Fatalf("unexpected offer: %+v", offer)
	}
	if offer.LockVout == nil || *offer.LockVout != vout {
		t.Fatalf("lock_vout: got %v", offer.LockVout)
	}
	if offer.AssetAmount == nil || *offer.AssetAmount != amount {
		t.Fatalf("asset_amount: got %v", offer.AssetAmount)
	}
}
