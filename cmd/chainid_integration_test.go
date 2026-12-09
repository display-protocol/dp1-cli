package cmd_test

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	dp1 "github.com/display-protocol/dp1-go"
	"github.com/display-protocol/dp1-go/sign"

	"github.com/display-protocol/dp1-cli/v2/cmd"
)

// playlistDoc is an unsigned playlist with one onChain evm contract; chainID "" leaves it out.
func playlistDoc(dpVersion, chainID string) []byte {
	contract := `{"chain":"evm","standard":"erc721","address":"0x47a91457a3a1f700097199fd63c039c4784384ab","tokenId":"0"`
	if chainID != "" {
		contract += `,"chainId":"` + chainID + `"`
	}
	contract += `}`
	return []byte(`{"dpVersion":"` + dpVersion + `","title":"chain-id","items":[{"id":"0f3b6f0e-5a1c-4c58-9d5e-7c2a4be1a001","source":"https://example.invalid/i.json","provenance":{"type":"onChain","contract":` + contract + `}}]}`)
}

func runCLI(t *testing.T, args ...string) (string, error) {
	t.Helper()
	defer resetCLIState(t)
	root := cmd.Root
	root.SetOut(io.Discard)
	root.SetErr(io.Discard)
	root.SetArgs(args)
	t.Cleanup(func() {
		root.SetArgs(nil)
		resetCLIState(t)
	})
	var err error
	out := captureStdout(t, func() { err = root.Execute() })
	return out, err
}

func writeFile(t *testing.T, name string, b []byte) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// DP-1 v1.2.0 §6: a 1.2.0 playlist must name the network of every evm onChain contract. The
// schema cannot check it, so validate reports it, naming the item.
func TestExecute_playlistValidate_chainIDProducerRule(t *testing.T) {
	missing := writeFile(t, "missing.json", playlistDoc("1.2.0", ""))
	out, err := runCLI(t, "--json", "playlist", "validate", missing, "--allow-unsigned")
	if err == nil {
		t.Fatal("1.2.0 draft without chainId validated")
	}
	if !strings.Contains(out, "chainId") || !strings.Contains(out, "items[0] (id 0f3b6f0e-5a1c-4c58-9d5e-7c2a4be1a001)") {
		t.Fatalf("error does not name the rule and item: %s", out)
	}

	// A case-variant top-level member is unknown to the schema and must not replace the member
	// the rule reads: the draft below is still a non-conforming 1.2.0 document.
	for name, alias := range map[string]string{
		"DPVersion alias": `,"DPVersion":"1.1.0"}`,
		"Items alias":     `,"Items":[]}`,
	} {
		doc := playlistDoc("1.2.0", "")
		doc = append(doc[:len(doc)-1], alias...)
		if _, err := runCLI(t, "playlist", "validate", writeFile(t, "alias.json", doc), "--allow-unsigned"); err == nil {
			t.Errorf("%s: non-conforming 1.2.0 draft validated", name)
		}
	}

	for name, doc := range map[string][]byte{
		"1.2.0 with chainId":    playlistDoc("1.2.0", "eip155:42161"),
		"1.1.0 without chainId": playlistDoc("1.1.0", ""),
		"1.1.0 with chainId":    playlistDoc("1.1.0", "eip155:8453"),
	} {
		if _, err := runCLI(t, "playlist", "validate", writeFile(t, "doc.json", doc), "--allow-unsigned"); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// sign refuses to produce a non-conforming 1.2.0 document, and signs a conforming one so that
// the signature covers chainId and the result still validates and verifies after the dp1-go bump.
func TestExecute_playlistSign_chainID(t *testing.T) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	key := hex.EncodeToString(priv)

	bad := writeFile(t, "bad.json", playlistDoc("1.2.0", ""))
	badOut := filepath.Join(t.TempDir(), "bad-signed.json")
	if _, err := runCLI(t, "playlist", "sign", bad, "--private-key", key, "-o", badOut); err == nil {
		t.Fatal("signed a 1.2.0 playlist without chainId")
	}
	if _, err := os.Stat(badOut); !os.IsNotExist(err) {
		t.Fatalf("non-conforming signed document was written: %v", err)
	}

	in := writeFile(t, "in.json", playlistDoc("1.2.0", "eip155:42161"))
	outPath := filepath.Join(t.TempDir(), "out.json")
	if _, err := runCLI(t, "playlist", "sign", in, "--private-key", key, "-o", outPath); err != nil {
		t.Fatal(err)
	}
	signed, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	p, err := dp1.ParseAndValidatePlaylist(signed)
	if err != nil {
		t.Fatalf("signed doc invalid: %v", err)
	}
	if id, ok := p.Items[0].Provenance.Contract.Network(); !ok || id != "eip155:42161" {
		t.Fatalf("chainId lost in signing: %q", id)
	}
	if ok, _, err := sign.VerifyPlaylistSignatures(signed); err != nil || !ok {
		t.Fatalf("verify: ok=%v %v", ok, err)
	}
	// The signature covers chainId: changing the network breaks it.
	tampered := []byte(strings.Replace(string(signed), "eip155:42161", "eip155:1", 1))
	if ok, _, err := sign.VerifyPlaylistSignatures(tampered); err == nil && ok {
		t.Fatal("signature still verifies after chainId changed")
	}
	if _, err := runCLI(t, "playlist", "verify", outPath); err != nil {
		t.Fatalf("playlist verify: %v", err)
	}
}
