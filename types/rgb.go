package types

// RgbClaimOffer is the JSON package for an RGB HTLC claim (PSBT + preimage + RGB seals).
// Claim PSBTs are built by the resolver (not served by RFQ); this type is the shared wire
// format for claim offer files / tooling.
type RgbClaimOffer struct {
	Psbt              string  `json:"psbt"`
	Secret            string  `json:"secret"`
	WitnessInvoice    string  `json:"witness_invoice,omitempty"`
	ResolverTapScript string  `json:"resolver_tap_script,omitempty"`
	LockTxid          string  `json:"lock_txid,omitempty"`
	LockVout          *uint32 `json:"lock_vout,omitempty"`
	AssetID           string  `json:"asset_id,omitempty"`
	AssetAmount       *uint64 `json:"asset_amount,omitempty"`
}
