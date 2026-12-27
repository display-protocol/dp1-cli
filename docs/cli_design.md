# CLI Design

Operator-facing contract for **dp1-cli** (commands, flags, config, env vars, HTTP behavior, and `--json` shapes). See [`README.md`](../README.md) for install and quick start, and [dp1-feed-v2](https://github.com/display-protocol/dp1-feed-v2) (`api/openapi.yaml`) for server-side `publish` semantics.

## Global Behavior

- **Binary name:** `dp1`
- **`--json` (persistent root flag):** encodes both success and error objects as JSON to **stdout** for piping; inspect `ok` to distinguish outcomes.

## Config & Environment Variables

- **Path:** `~/.dp1/config.yaml` (`dp1 config path`; `dp1 init` creates defaults if missing).
- **Writable keys (`dp1 config set KEY VALUE`; `VALUE` may be `-` for stdin):** `signing.private_key`, `signing.public_key`, `feed.url`, `defaults.output_format` (`human` or `json`).
- **`dp1 config show`:** prints merged config with defaults applied (YAML in human mode, `ConfigShowOK` with `--json`).

| Variable | Purpose |
| -------- | ------- |
| `DP1_PRIVATE_KEY` | Hex Ed25519 private key (seed or expanded) for `sign` when `--private-key` and config are unset. |
| `DP1_FEED_URL` | Base feed URL for `publish` when `--feed-url` is unset. |

Feed URL precedence: **`flag → env → config`** (must be non-empty after resolution). Published documents authenticate via their embedded signature; no API key is sent.

## Input Sources (`<source>`)

`validate`, `verify`, and `publish` accept `<source>` as:

| Form | Meaning |
| ---- | ------- |
| `-` or empty | Read **stdin**. |
| `http://` / `https://` | HTTP `GET` (bounded timeout, signal cancellation, `User-Agent: dp1-cli/1.0`). |
| File path | Read bytes from disk. |
| Other non-file string | Decode as standard base64 if valid; otherwise return a file error. |

Unsupported URL schemes are rejected explicitly.

## Command Tree

| Command | Purpose |
| ------- | ------- |
| `dp1 version` | Print `dp1-cli`, `dp1-go`, and Go versions (`--json` supported). |
| `dp1 init` | Create `~/.dp1` and default `config.yaml` if missing. |
| `dp1 config …` | `path`, `show`, `get KEY`, `set KEY VALUE`. |
| `dp1 key …` | `generate`, `import`, `show` (Ed25519 multi-signatures). |
| `dp1 playlist \| group \| channel …` | `validate`, `verify`, `create`, `sign`, `publish`. |

## Document Commands

- **`validate <source>`:** validates against the resource's DP-1 schema. `--allow-unsigned` accepts a draft whose **only** schema error is missing/empty `signatures`/`signature` (does not verify cryptography; `verify` and `publish` still require signatures). For playlists with `dpVersion` ≥ `1.2.0`, enforces DP-1 §6: every `evm` contract of `onChain` or `seriesRegistry` provenance must carry `provenance.contract.chainId`, failing `validate`, `sign`, and `publish` with `items[<index>] (id <id>)`.
- **`verify <source>`:** validates and verifies signatures. `--pubkey` filters verification to a matching key (`did:key`, `did:pkh`, Ed25519 hex, or Ethereum address).
- **`create`:** writes an interactive unsigned draft to stdout or `-o` / `--output`; `playlist create` defaults `dpVersion` to `1.2.0` and reads `contract.seriesId` as decimal text.
- **`sign <file>`:** adds or replaces (matching trimmed `kid` and case-insensitive `role`) one v1.1+ Ed25519 multi-signature while preserving unknown top-level fields. Flags: `--private-key` (else `DP1_PRIVATE_KEY`, else `signing.private_key`), `--role` (defaults: `curator` for playlist/group, `publisher` for channel), `--ts` (RFC3339, default now), `-o` / `--output` (default overwrites `<file>`; `-` for stdout). `playlist sign` enforces the `1.2.0` `chainId` rule before writing.
- **`publish <source>`:** validates (including the playlist `chainId` rule), then `POST`s to `/api/v1/playlists`, `/api/v1/playlist-groups`, or `/api/v1/channels` (`--feed-url` overrides env/config). Expects HTTP **`201 Created`** (other 2xx codes are not treated as success). Non-201 JSON bodies (`{"error":"...","message":"..."}`) are surfaced in the error message / JSON `error` field. `publish` wraps feed **create** (`POST`) only — `PUT`/`PATCH`/`DELETE`, registry endpoints, and conditional `GET` (`ETag`) are not exposed.

## Key Commands & Secret Suppression

- **`key generate --save-config`:** writes `signing.private_key` and `signing.public_key` to `~/.dp1/config.yaml` and **never prints the private key** to stdout (human or `--json` — only public `did:key`, public hex, and save confirmation).
- **`key generate` (without `--save-config`):** prints the private key hex (`private_key_hex_expanded` in `--json`).
- **`key import`:** writes a private key to config; stdout prints public `did:key` only.
- **`key show`:** prints public key material from flag, env, or config (never secrets).

## Stable `--json` Output Shapes

- **`ValidateOK`:** `ok`, `resource`, optional `dpVersion` / `version`, `id`, `title`, `unsignedDraft`, `message`.
- **`VerifyOK`:** `ok`, `resource`, optional `mode`, `message`, `pubkeyMatch`.
- **`PublishOK`:** `ok`, `resource`, `feed`, `statusCode`, `response` (raw JSON from server).
- **`ConfigShowOK`:** `ok`, `signing` (`private_key`, `public_key`), `feed` (`url`), `defaults` (`output_format`).
- **`ErrorReport`:** `ok: false`, `command`, `error`, optional `resource`.
