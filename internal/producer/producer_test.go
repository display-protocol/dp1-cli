package producer

import (
	"strings"
	"testing"

	pl "github.com/display-protocol/dp1-go/playlist"
)

func evmItem(id, chainID string) pl.PlaylistItem {
	return pl.PlaylistItem{ID: id, Source: "https://a", Provenance: &pl.ProvenanceBlock{
		Type:     pl.ProvenanceOnChain,
		Contract: &pl.ProvenanceContract{Chain: pl.ChainEVM, ChainID: chainID, Address: "0xabc", TokenID: "1"},
	}}
}

func TestCheckPlaylist(t *testing.T) {
	t.Parallel()
	ok := &pl.Playlist{DPVersion: "1.2.0", Items: []pl.PlaylistItem{evmItem("a", "eip155:8453")}}
	if err := CheckPlaylist(ok); err != nil {
		t.Fatal(err)
	}
	bad := &pl.Playlist{DPVersion: "1.2.0", Items: []pl.PlaylistItem{evmItem("a", "eip155:1"), evmItem("b", ""), evmItem("", "")}}
	err := CheckPlaylist(bad)
	if err == nil {
		t.Fatal("missing chainId accepted")
	}
	for _, want := range []string{"items[1] (id b)", "items[2]", "chainId", "1.2.0"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err, want)
		}
	}
	// The rule binds from 1.2.0; a 1.1.0 document with the same items is legacy, not wrong.
	legacy := &pl.Playlist{DPVersion: "1.1.0", Items: bad.Items}
	if err := CheckPlaylist(legacy); err != nil {
		t.Fatalf("1.1.0 document: %v", err)
	}
	if err := CheckPlaylist(&pl.Playlist{DPVersion: "x"}); err == nil {
		t.Fatal("non-semver dpVersion accepted")
	}
}
