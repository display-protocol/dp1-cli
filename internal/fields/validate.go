package fields

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"

	pl "github.com/display-protocol/dp1-go/playlist"
)

var (
	// semverPattern matches dotted triples: major.minor.patch (digits only).
	semverPattern = regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	// slugPattern matches lowercase hyphenated slugs (no leading/trailing hyphen).
	slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	// uuidPattern matches RFC 4122 version 4 UUID strings (hex, version nibble 4, RFC variant).
	uuidPattern = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	// evmReference and tezosReference are the CAIP-2 references the DP-1 v1.2.0 schema accepts
	// under chain evm and tezos ($defs/ChainAgreement): a decimal EIP-155 chain id, and a Tezos
	// network chain id (Net and 12 Base58 characters).
	evmReference   = regexp.MustCompile(`^[1-9][0-9]*$`)
	tezosReference = regexp.MustCompile(`^Net[1-9A-HJ-NP-Za-km-z]{12}$`)
	// decimalPattern matches the decimal-string form of a provenance seriesId.
	decimalPattern = regexp.MustCompile(`^[0-9]+$`)
)

// SeriesIDEmptyOK accepts blank input; otherwise requires decimal digits. A seriesId may be too
// large for a JSON number (a 256-bit id), so it is taken as text.
func SeriesIDEmptyOK(s string) error {
	s = strings.TrimSpace(s)
	if s == "" || decimalPattern.MatchString(s) {
		return nil
	}
	return fmt.Errorf("must be decimal digits")
}

// SemVer validates a non-empty semver string major.minor.patch (e.g. 1.1.0).
func SemVer(s string) error {
	s = strings.TrimSpace(s)
	if !semverPattern.MatchString(s) {
		return fmt.Errorf("must match major.minor.patch (e.g. 1.1.0)")
	}
	return nil
}

// UUIDv4EmptyOK accepts blank input; otherwise requires a UUID version 4 string.
func UUIDv4EmptyOK(s string) error {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return UUID(s)
}

// UUID requires a UUID version 4 in canonical hyphenated hex form.
func UUID(s string) error {
	s = strings.TrimSpace(s)
	if !uuidPattern.MatchString(s) {
		return fmt.Errorf("must be a UUID v4")
	}
	return nil
}

// SlugEmptyOK accepts blank input; otherwise requires a slug (see Slug).
func SlugEmptyOK(s string) error {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return Slug(s)
}

// Slug requires lowercase alphanumeric segments separated by single hyphens (no spaces).
func Slug(s string) error {
	s = strings.TrimSpace(s)
	if !slugPattern.MatchString(s) {
		return fmt.Errorf("lowercase alphanumeric segments separated by single hyphens")
	}
	return nil
}

// URI requires an RFC 3986–style URI with a non-empty scheme (https, ipfs, ar, …).
// http/https URLs must be absolute (include a host).
func URI(s string) error {
	s = strings.TrimSpace(s)
	u, err := url.Parse(s)
	if err != nil || u.Scheme == "" {
		return fmt.Errorf("must be a URI with a scheme")
	}
	if u.Scheme == "http" || u.Scheme == "https" {
		if u.Host == "" {
			return fmt.Errorf("absolute https URL must include a host")
		}
	}
	return nil
}

// URIEmptyOK accepts blank input; otherwise applies the same rules as URI.
func URIEmptyOK(s string) error {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return URI(s)
}

// DID performs a shallow check: value must start with "did:" and contain at least
// method and method-specific id segments (did:method:…).
func DID(s string) error {
	s = strings.TrimSpace(s)
	l := strings.ToLower(s)
	if !strings.HasPrefix(l, "did:") || len(strings.Split(l, ":")) < 3 {
		return fmt.Errorf("must start with did:method:…")
	}
	return nil
}

// ChainFamily accepts the DP-1 provenance chain families (core §6). A family says how to read
// a contract's address and standard; it names no network — that is ChainID's job.
func ChainFamily(s string) error {
	switch strings.TrimSpace(s) {
	case pl.ChainEVM, pl.ChainTezos, pl.ChainBitmark, pl.ChainOther:
		return nil
	default:
		return fmt.Errorf("must be one of evm, tezos, bitmark, other")
	}
}

// ChainIDFor returns a validator for a CAIP-2 chainId written beside the given chain family
// (DP-1 v1.2.0 §6 "Network"). It mirrors the schema's agreement rule so the prompt refuses what
// validation would refuse later: eip155:<decimal> under evm, tezos:Net… under tezos, any other
// namespace under other, and no chainId at all under bitmark.
func ChainIDFor(chain string) func(string) error {
	return func(s string) error {
		s = strings.TrimSpace(s)
		ns, ref, err := pl.ParseChainID(s)
		if err != nil {
			return fmt.Errorf("must be a CAIP-2 chain id such as eip155:1 or tezos:NetXdQprcVkpaWU")
		}
		switch strings.TrimSpace(chain) {
		case pl.ChainEVM:
			if ns != "eip155" || !evmReference.MatchString(ref) {
				return fmt.Errorf("chain evm needs eip155:<decimal chain id>, e.g. eip155:8453")
			}
		case pl.ChainTezos:
			if ns != "tezos" || !tezosReference.MatchString(ref) {
				return fmt.Errorf("chain tezos needs tezos:<network chain id>, e.g. tezos:NetXdQprcVkpaWU (not tezos:mainnet)")
			}
		case pl.ChainOther:
			if ns == "eip155" || ns == "tezos" {
				return fmt.Errorf("namespace %s belongs to chain %s, not other", ns, map[string]string{"eip155": "evm", "tezos": "tezos"}[ns])
			}
		case pl.ChainBitmark:
			return fmt.Errorf("chain bitmark carries no chainId")
		default:
			return fmt.Errorf("set chain before chainId")
		}
		return nil
	}
}
