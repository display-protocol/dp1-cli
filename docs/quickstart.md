# dp1-cli Quickstart (public beta)

Validation is the fastest way to confirm your integration is on the right track.

This page shows a minimal first run with **dp1-cli**, the open-source command-line tool for DP-1 documents.

**dp1-cli** is the **actively maintained** line in this repository, the **successor** to the frozen legacy **dp1-validator** tag line. **Release tags** separate the two: use **dp1-cli** tags and binaries for current validation, signing, verification, and feed publish workflows.

**dp1-cli is in public beta**; behavior and flags may evolve. See [`docs/cli_design.md`](cli_design.md) for the operator contract.

- What this is: validate, sign, verify, and optionally publish playlists (and related feed resources) using [dp1-go](https://github.com/display-protocol/dp1-go) for schema checks and Ed25519 signatures.
- Why use it: catch payload and signature issues before feed or player debugging; run the same checks locally or in CI.
- What to do next: validate one playlist now, then align schema details with the canonical spec.

## Version note

This quickstart follows **DP-1 core [v1.2.0](https://github.com/display-protocol/dp1/blob/main/core/v1.2.0/spec.md)** (`dpVersion: "1.2.0"`). Each playlist item's `id` is a **UUID**, and a valid document has either a **`signatures[]`** block (recommended) or the legacy top-level **`signature`** field.

v1.2.0 adds **`provenance.contract.chainId`**, a [CAIP-2](https://chainagnostic.org/CAIPs/caip-2) id naming the network a contract is on (`eip155:1` Ethereum, `eip155:8453` Base, `eip155:42161` Arbitrum One, `tezos:NetXdQprcVkpaWU` Tezos). `chain: "evm"` names only a family, never Ethereum mainnet, so a `1.2.0` playlist must give `chainId` for every `evm` contract of type `onChain` or `seriesRegistry`. `validate`, `sign` and `publish` refuse a `1.2.0` playlist that leaves it out; a `1.1.0` playlist is unaffected.

The sample below uses a **`signatures[]`** object with **placeholder** `sig` and `payload_hash` values so you can run `validate` and see the shape. Those placeholders are not a real signed playlist, and **`dp1-cli playlist sign`** keeps signatures already in the file: delete the `signatures` array before you sign, or **`verify`** and **publish** fail.

dp1-cli delegates validation and signature semantics to **dp1-go**. Other tools in your pipeline may still differ on `signatures[]` verification details — confirm behavior where it matters.

## What dp1-cli does

- **Validate** playlist, playlist-group, and channel JSON against DP-1 rules.
- **Sign** and **verify** documents (Ed25519, per dp1-go).
- **Publish** to a compatible feed API (`POST` to `/api/v1/...` paths), once you configure the feed URL. The document's embedded signature authenticates the request; the feed uses no API key.

See the [main README](../README.md) for install, config (`~/.dp1/config.yaml`), and environment variables.

## Minimal first run

**Step 1 — Save a minimal playlist as `playlist.json`:**

```json
{
  "dpVersion": "1.2.0",
  "id": "385f79b6-a45f-4c1c-8080-e93a192adccc",
  "title": "Minimal DP-1 Playlist",
  "created": "2025-10-17T07:02:03Z",
  "items": [
    {
      "id": "f47ac10b-58cc-4372-a567-0e02b2c3d479",
      "title": "Example Item",
      "source": "https://example.com/artwork.html",
      "duration": 30,
      "license": "open",
      "provenance": {
        "type": "onChain",
        "contract": {
          "chain": "evm",
          "chainId": "eip155:8453",
          "standard": "erc721",
          "address": "0x47a91457a3a1f700097199fd63c039c4784384ab",
          "tokenId": "0"
        }
      }
    }
  ],
  "signatures": [
    {
      "alg": "ed25519",
      "kid": "did:key:z6MkfZ6S4fHBifwKPMdB11HTEHgBuQtB9qrmQcRW7Vc8shxk",
      "ts": "2025-10-17T07:02:03Z",
      "payload_hash": "sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
      "role": "curator",
      "sig": "00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000"
    }
  ]
}
```

**Step 2 — Install and validate** (requires [Go](https://go.dev/dl/) 1.24+):

```bash
go install github.com/display-protocol/dp1-cli/v2@latest
dp1-cli playlist validate ./playlist.json
```

`go install` places the binary on your `PATH` as **`dp1-cli`** (the module name; Go drops the `/v2` major-version suffix). Keep the `/v2` in the install path: without it, `@latest` resolves to the legacy v1.0.0 dp1-validator tag and the install fails. If you build from a clone with `go build -o dp1 .`, invoke **`dp1`** instead — the command tree is the same as documented in [`docs/cli_design.md`](cli_design.md).

Machine-readable output:

```bash
dp1-cli playlist validate ./playlist.json --json
```

For signing and verification flows, see [`docs/cli_design.md`](cli_design.md).

## Common failure points

- Wrong `dpVersion` for the document you intend to support (this page targets **`1.2.0`**).
- Invalid item `id` (must be a **UUID**, not an arbitrary string).
- A `1.2.0` playlist with an `evm` contract and no **`chainId`**, or a `chainId` that disagrees with `chain` (`eip155:*` goes with `evm`, `tezos:*` with `tezos`; `bitmark` takes none).
- Missing **`signatures`** and **`signature`** (the schema requires at least one).
- Signature mismatch caused by payload changes after signing.
- Placeholder **`sig`** / **`payload_hash`** pass structural validation but fail **`verify`** — delete the placeholder entry, then run **`playlist sign`**. `sign` replaces only an entry with the same `kid` and `role` as your key.

## Next step

Read the DP-1 [Schemas](https://github.com/display-protocol/dp1/blob/main/docs/schemas.md) page and align your payload model.
