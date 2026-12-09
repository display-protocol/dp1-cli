package fields

import "testing"

func TestSemVer(t *testing.T) {
	for _, s := range []string{"1.1.0", " 0.1.2 ", "10.20.30"} {
		if err := SemVer(s); err != nil {
			t.Fatalf("SemVer(%q): %v", s, err)
		}
	}
	for _, s := range []string{"", "1.0", "v1.0.0", "1.0.0.0", "a.b.c"} {
		if err := SemVer(s); err == nil {
			t.Fatalf("SemVer(%q): want error", s)
		}
	}
}

func TestUUID(t *testing.T) {
	valid := "550e8400-e29b-41d4-a716-446655440000"
	if err := UUID(valid); err != nil {
		t.Fatal(err)
	}
	if err := UUIDv4EmptyOK(""); err != nil {
		t.Fatal(err)
	}
	if err := UUIDv4EmptyOK("  "); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"not-a-uuid", "550e8400-e29b-31d4-a716-446655440000", "550e8400-e29b-41d4-c716-446655440000"} {
		if err := UUID(bad); err == nil {
			t.Fatalf("UUID(%q): want error", bad)
		}
	}
}

func TestSlug(t *testing.T) {
	for _, s := range []string{"a", "a-b", "ab-12-cd"} {
		if err := Slug(s); err != nil {
			t.Fatalf("Slug(%q): %v", s, err)
		}
	}
	if err := SlugEmptyOK(""); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"A", "a--b", "-a", "a-", "a_b"} {
		if err := Slug(bad); err == nil {
			t.Fatalf("Slug(%q): want error", bad)
		}
	}
}

func TestURI(t *testing.T) {
	for _, s := range []string{"https://example.com/path", "ipfs://QmX", "ar://foo"} {
		if err := URI(s); err != nil {
			t.Fatalf("URI(%q): %v", s, err)
		}
	}
	if err := URIEmptyOK(""); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", "ftp", "noturi", "https://"} {
		if err := URI(bad); err == nil {
			t.Fatalf("URI(%q): want error", bad)
		}
	}
}

func TestDID(t *testing.T) {
	for _, s := range []string{"did:key:z6Mk", `did:pkh:eip155:1:0xABC`} {
		if err := DID(s); err != nil {
			t.Fatalf("DID(%q): %v", s, err)
		}
	}
	for _, bad := range []string{"", "did:", "mailto:x@y"} {
		if err := DID(bad); err == nil {
			t.Fatalf("DID(%q): want error", bad)
		}
	}
}

func TestChainFamily(t *testing.T) {
	for _, s := range []string{"evm", "tezos", "bitmark", " other "} {
		if err := ChainFamily(s); err != nil {
			t.Fatalf("ChainFamily(%q): %v", s, err)
		}
	}
	for _, s := range []string{"", "ethereum", "EVM"} {
		if err := ChainFamily(s); err == nil {
			t.Fatalf("ChainFamily(%q): want error", s)
		}
	}
}

func TestChainIDFor(t *testing.T) {
	ok := map[string][]string{
		"evm":   {"eip155:1", "eip155:8453", " eip155:42161 "},
		"tezos": {"tezos:NetXdQprcVkpaWU"},
		"other": {"solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp"},
	}
	for chain, ids := range ok {
		for _, id := range ids {
			if err := ChainIDFor(chain)(id); err != nil {
				t.Errorf("%s %q: %v", chain, id, err)
			}
		}
	}
	bad := map[string][]string{
		"evm":     {"", "42161", "eip155:arbitrum", "eip155:0", "tezos:NetXdQprcVkpaWU"},
		"tezos":   {"tezos:mainnet", "eip155:1"},
		"other":   {"eip155:1", "tezos:NetXdQprcVkpaWU", "not caip"},
		"bitmark": {"solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp"},
		"":        {"eip155:1"},
	}
	for chain, ids := range bad {
		for _, id := range ids {
			if err := ChainIDFor(chain)(id); err == nil {
				t.Errorf("%s %q: want error", chain, id)
			}
		}
	}
}

func TestSeriesIDEmptyOK(t *testing.T) {
	for _, s := range []string{"", " ", "0", "777", "115792089237316195423570985008687907853269984665640564039457584007913129639935"} {
		if err := SeriesIDEmptyOK(s); err != nil {
			t.Fatalf("SeriesIDEmptyOK(%q): %v", s, err)
		}
	}
	for _, s := range []string{"-1", "1.5", "0x1f", "abc"} {
		if err := SeriesIDEmptyOK(s); err == nil {
			t.Fatalf("SeriesIDEmptyOK(%q): want error", s)
		}
	}
}
