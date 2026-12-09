package jsonsign

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"fmt"
	"strings"

	dp1 "github.com/display-protocol/dp1-go"
	"github.com/display-protocol/dp1-go/playlist"
	"github.com/display-protocol/dp1-go/sign"

	"github.com/display-protocol/dp1-cli/v2/internal/producer"
)

// AppendEd25519 signs orig (same bytes hashing expects), preserves unknown JSON keys,
// updates "signatures", strips legacy "signature", and runs validate on the result.
// If "signatures" already contains an entry with the same kid and role as the new
// signature, that entry is replaced so each (kid, role) appears at most once.
func AppendEd25519(orig []byte, priv ed25519.PrivateKey, role, tsRFC3339 string, validate func([]byte) error) ([]byte, error) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(orig, &m); err != nil {
		return nil, fmt.Errorf("decode JSON: %w", err)
	}

	if lv, ok := m["signature"]; ok {
		var leg string
		_ = json.Unmarshal(lv, &leg)
		if strings.TrimSpace(leg) != "" && string(lv) != "null" {
			return nil, fmt.Errorf(`document has legacy "signature" — remove it before adding v1.1 multi-signatures`)
		}
	}

	newSig, err := sign.SignMultiEd25519(orig, priv, role, tsRFC3339)
	if err != nil {
		return nil, err
	}

	var existing []playlist.Signature
	if sg, ok := m["signatures"]; ok && string(sg) != "null" {
		if err := json.Unmarshal(sg, &existing); err != nil {
			return nil, fmt.Errorf("decode signatures: %w", err)
		}
	}
	// One logical slot per (kid, role): re-signing replaces an older signature for that pair
	// instead of appending a duplicate chain entry.
	merged := make([]playlist.Signature, 0, len(existing)+1)
	for _, s := range existing {
		if signatureSameSignerSlot(s, newSig) {
			continue
		}
		merged = append(merged, s)
	}
	merged = append(merged, newSig)
	signed, err := json.Marshal(merged)
	if err != nil {
		return nil, err
	}
	m["signatures"] = signed
	delete(m, "signature")

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(m); err != nil {
		return nil, err
	}

	out := bytes.TrimSuffix(buf.Bytes(), []byte{'\n'})
	newLine := append(out, '\n')

	if validate != nil {
		if err := validate(newLine); err != nil {
			return nil, fmt.Errorf("signed document failed validation: %w", err)
		}
	}
	return newLine, nil
}

func signatureSameSignerSlot(a, b playlist.Signature) bool {
	if a.Kid != b.Kid {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(a.Role), strings.TrimSpace(b.Role))
}

// ValidatePlaylist wires [dp1.ParseAndValidatePlaylist], then the producer rules the schema cannot
// check ([producer.CheckPlaylist]). sign runs it on the signed result and publish on the bytes it
// is about to send, so the CLI neither writes nor publishes a non-conforming playlist.
func ValidatePlaylist(b []byte) error {
	p, err := dp1.ParseAndValidatePlaylist(b)
	if err != nil {
		return err
	}
	return producer.CheckPlaylist(p)
}

// ValidateChannel wires [dp1.ParseAndValidateChannel].
func ValidateChannel(b []byte) error {
	_, err := dp1.ParseAndValidateChannel(b)
	return err
}

// ValidatePlaylistGroup wires [dp1.ParseAndValidatePlaylistGroup].
func ValidatePlaylistGroup(b []byte) error {
	_, err := dp1.ParseAndValidatePlaylistGroup(b)
	return err
}
