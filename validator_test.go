package validator

import "testing"

func TestInspectAddress(t *testing.T) {
	btc := InspectAddress("btc", "bc1qar0srrr7xfkvy5l643lydnw9re59gtzzwf5mdq", "")
	if !btc.Valid || btc.Family != "btc" || btc.MemoSensitive {
		t.Fatalf("unexpected btc result: %+v", btc)
	}

	evmZero := InspectAddress("eth", "0x0000000000000000000000000000000000000000", "")
	if evmZero.Valid || evmZero.Error != "evm zero address" {
		t.Fatalf("expected zero evm rejection, got: %+v", evmZero)
	}

	xrp := InspectAddress("xrp", "rEb8TK3gBgk5auZkwc6sHnwrGVJH8DuaLh", "")
	if !xrp.Valid || !xrp.MemoSensitive {
		t.Fatalf("expected valid memo-sensitive xrp address, got: %+v", xrp)
	}

	if IsValidAddress("btc", "invalid") {
		t.Fatalf("expected invalid btc address to fail")
	}
}
