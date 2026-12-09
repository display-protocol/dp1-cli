// Package producer holds DP-1 rules that bind documents a producer writes but that JSON Schema
// cannot check, so a schema-valid document can still break them. The CLI applies them wherever
// it validates a playlist it is about to accept, sign or publish.
package producer

import (
	"fmt"
	"strings"

	pl "github.com/display-protocol/dp1-go/playlist"
)

// CheckPlaylist reports the DP-1 v1.2.0 §6 producer rule as an error: a playlist declaring
// dpVersion 1.2.0 or later must carry chainId on every contract whose chain is evm and whose
// provenance type is onChain or seriesRegistry. The schema cannot check it because a
// PlaylistItem is also validated on its own, where no dpVersion is in view. Documents declaring
// an earlier dpVersion pass unchanged.
//
// Pass a playlist from a dp1.ParseAndValidatePlaylist* entrypoint where one exists: those read
// dpVersion, items and provenance by exact JSON key (see playlist.CheckChainIDs).
func CheckPlaylist(p *pl.Playlist) error {
	findings, err := pl.CheckChainIDs(p)
	if err != nil {
		return err
	}
	if len(findings) == 0 {
		return nil
	}
	parts := make([]string, 0, len(findings))
	for _, f := range findings {
		where := fmt.Sprintf("items[%d]", f.Index)
		if f.ItemID != "" {
			where += fmt.Sprintf(" (id %s)", f.ItemID)
		}
		parts = append(parts, where)
	}
	return fmt.Errorf("dpVersion %s requires provenance.contract.chainId on every evm onChain/seriesRegistry contract (DP-1 §6); missing on %s",
		p.DPVersion, strings.Join(parts, ", "))
}
