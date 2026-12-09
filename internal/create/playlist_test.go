package create

import (
	"encoding/json"
	"testing"

	pl "github.com/display-protocol/dp1-go/playlist"

	"github.com/display-protocol/dp1-cli/v2/internal/fields"
)

func TestNonEmptyValidator(t *testing.T) {
	t.Parallel()
	v := nonEmpty()
	if err := v(""); err == nil {
		t.Fatal("empty: expected error")
	}
	if err := v("  "); err == nil {
		t.Fatal("whitespace: expected error")
	}
	if err := v("ok"); err != nil {
		t.Fatal(err)
	}
}

func TestEVMNetworkChoices(t *testing.T) {
	t.Parallel()
	choices := evmNetworkChoices()
	if len(choices) != len(evmNetworks)+1 || choices[len(choices)-1] != otherEVMNetwork {
		t.Fatalf("choices: %v", choices)
	}
	for i, n := range evmNetworks {
		id, ok := chainIDFromChoice(choices[i])
		if !ok || id != n.ID {
			t.Fatalf("choice %q -> %q %v, want %q", choices[i], id, ok, n.ID)
		}
		if err := fields.ChainIDFor(pl.ChainEVM)(id); err != nil {
			t.Fatalf("offered network %s fails validation: %v", id, err)
		}
	}
	if _, ok := chainIDFromChoice(otherEVMNetwork); ok {
		t.Fatal("free-entry choice mapped to a fixed network")
	}
}

func TestOptionalChainID(t *testing.T) {
	t.Parallel()
	v := optionalChainID(pl.ChainTezos)
	for _, s := range []string{"", " ", noChainID, tezosMainnet} {
		if err := v(s); err != nil {
			t.Fatalf("%q: %v", s, err)
		}
	}
	for _, s := range []string{"tezos:mainnet", "eip155:1"} {
		if err := v(s); err == nil {
			t.Fatalf("%q accepted under tezos", s)
		}
	}
	if normalizeOptionalChainID(" none ") != "" || normalizeOptionalChainID(" "+tezosMainnet) != tezosMainnet {
		t.Fatal("normalizeOptionalChainID")
	}
}

func TestSeriesIDAndMousePrefs(t *testing.T) {
	t.Parallel()
	if seriesID(" ") != nil {
		t.Fatal("blank seriesId not absent")
	}
	big := "115792089237316195423570985008687907853269984665640564039457584007913129639935"
	if got := seriesID(big); got == nil || string(*got) != big {
		t.Fatalf("seriesId %v", got)
	}
	// A "no" answer leaves the flag absent on the wire rather than writing false, which dp1-go
	// would read as revoking an interaction a lower layer enabled.
	m := mousePrefs(true, false, false, true)
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `{"click":true,"hover":true}` {
		t.Fatalf("mouse prefs wire form: %s", b)
	}
}
