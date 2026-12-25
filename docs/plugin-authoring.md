# Plugin authoring guide

How to design, build, test, package, and ship plugins and dynamic addons against
`github.com/beamfall/plugin-sdk`. This is the hand-authored concepts and wire
ABI guide; exact Go signatures and field-level contracts live in the generated
API reference ([`sdk`](reference/sdk.md), [`wasmguest`](reference/wasmguest.md),
[`scrobble`](reference/scrobble.md), [`sdktest`](reference/sdktest.md),
[`catalogindex`](reference/catalogindex.md),
[`compatibility`](reference/compatibility.md),
[`updateplan`](reference/updateplan.md)), and the module dependency invariants
live in the [README](../README.md).

## Choosing a plugin tier

Beamfall supports four progressive execution tiers. Every tier shares the same
declarative `Bundle` vocabulary for entities, typed fields, layouts, config
schemas, permissions, and host-rendered surfaces; you only step up to a higher
tier when you need custom runtime logic.

| Tier | Artifact & runtime | Isolation boundary | Best suited for |
| --- | --- | --- | --- |
| **1. Declarative `.bfp` bundle** | `.bfp` ZIP (`manifest.json` + `bundle.json`), `runtime: "declarative"` | Pure JSON data; zero code execution | Custom media schemas, layouts, declarative surfaces, `http-json`/`http-graphql`/`rss`/`exif` scrapers, static `LabelMaps` |
| **2. Portable WASM `.bfp` addon** | `.bfp` ZIP (+ `plugin.wasm`), `runtime: "wasm-wasi-v1"`, `abiVersion: 1` | In-process `wazero` WASI sandbox: zero host FS, zero env, zero raw sockets; memory/CPU/output caps; `beamfall_host` RPC bridge | Cross-platform custom filename parsers (single & batch), match scorers, actions, webhook formatters, KV state, interactive Viewer surfaces, child extension providers |
| **3. OS-sandboxed Integration Worker** | Native binary + package manifest, UDS protocol v2 | Dedicated OS process confined via Landlock/seccomp-BPF (Linux) or `sandbox-exec` (macOS); fd 3 one-shot token + length-prefixed JSON IPC | Long-lived background daemons, local inference/media tools, stateful event subscribers, high-throughput external bridges |
| **4. Compiled-in First-Party Domain Plugin** | Go module (`github.com/beamfall/plugin-*`) compiled into Core | Verified at build/test time via `sdktest` & `RequireAllowedImports` | Core-bundled first-party library domains (`filmtv`, `music`, `podcasts`, `photos`, `audiobook`, `archive`, `karaoke`, `livetv`, `enrichment`, `adult`) |

Core's schema stays generic across all four tiers: `Media` is the sole wire
entity, domain nouns live in your plugin's `Bundle`, and clients render trusted
native controls from plugin data rather than executing downloaded HTML, CSS, or
JavaScript.

---

## Tier 1: Declarative `.bfp` bundles

A declarative `.bfp` archive is a deterministic ZIP archive (`formatVersion: 1`)
containing two entries:

- `manifest.json` — package header (`formatVersion`, `pluginID`, `version`,
  `sdkFloor`, `sdkCeiling`, `runtime: "declarative"`).
- `bundle.json` — serialized `sdk.Bundle` validated by `sdk.ValidateBundle`.

Declarative bundles execute zero code on Core and zero script on clients, yet
can express rich domain libraries:

- **Identity & compatibility**: `ID`, `Version`, `SDKFloor`, `SDKCeiling` (same
  major version, `SDKFloor <= SDKCeiling`).
- **Display & localization**: `DisplayName`, `MediaLabel`, `MediaClassLabels`,
  `PartyTerms`, and labels as BCP-47 `LocaleString` maps with an `"en"` anchor.
- **Entity kinds & typed fields**: `EntityKinds` (`FieldSpec` + relations to
  `MediaKindName` or other entities), `MediaFields`, `LockableMediaFields`,
  `MediaSubtitle`, `CertificationScale`, `CreditRoles`, and `InteractiveSidecars`.
- **Layouts & declarative surfaces**: `Layouts` (`browse` + `detail` roles,
  `SectionSpec` with `Subtitle`, `CardStyle`, `Limit`, and `HideWhenEmpty`) plus
  `Surfaces` (`SurfaceSpec` binding fixed Beamfall templates such as
  `catalog.browse`, `catalog.detail`, `catalog.search`, `plugin.form`,
  `plugin.wizard`, `plugin.status`, `plugin.job-detail`, and
  `playback.companion` with anti-markup validation).
- **Scoped config schema**: `ConfigFields` supporting `"server"`, `"library"`,
  and `"profile"` scopes (`ConfigScopes()`), `Min`/`Max`, `Pattern`,
  `MaxLength`, `Options`, `Group`, `Advanced`, and `VisibleWhen` dependency
  conditions (`ValidateConfigFieldValue`).
- **Declarative scrapers & importers**: `ScraperSpec` (`http-json`,
  `http-graphql`, `rss`, `exif`), `ReferenceDocuments`, `LoginSpec`,
  `SignatureSpec`, `EntityMaps`, `ChildListing`, `ArchiveBackfill`, `DocumentMap`,
  `LabelMaps`, and `ImporterSpec` definitions.

For a flat child list, set `ListTemplate` to a path such as
`/releases/{id}?limit=100&offset={offset}` and `PageSize` to `100`
(`pageSize` in JSON). Match the provider's page length, from 1 to 100.
Offsets start at zero and advance by `PageSize` until a short page or
`MaxItems` total rows (default 200, maximum 500). Omit both `PageSize`
and `{offset}` for one request. Grouped lists use one request.

---

## Tier 2: Portable WASM `.bfp` addons (`wasm-wasi-v1`)

A Tier 2 addon adds a compiled `plugin.wasm` binary inside the `.bfp` archive:

```json
{
  "formatVersion": 1,
  "pluginID": "example-companion",
  "version": "1.0.0",
  "sdkFloor": "0.7.0",
  "sdkCeiling": "0.7.1",
  "runtime": "wasm-wasi-v1",
  "wasmEntry": "plugin.wasm",
  "wasmSHA256": "<lowercase-64-hex-sha256>",
  "capabilities": ["parser", "scorer", "action", "webhook"],
  "abiVersion": 1,
  "scorer_threshold": 0.8
}
```

Core verifies the `wasmSHA256` digest in constant time when loading the `.bfp`,
precompiles `plugin.wasm` with `wazero`, and executes each invocation in an
anonymous, stateless WASI instance with:

- zero host filesystem mounts (`os.ReadFile("/etc/passwd")` fails),
- zero host environment variables (`os.Environ()` is empty),
- zero raw network sockets,
- bounded memory pages, wall-time timeout, stdin/stdout byte budgets, and
  per-host concurrency limits.

### ABI v1 wire protocol (`stdin`/`stdout`)

For each invocation, Core writes one JSON `ABIRequest` to WASI `stdin` and reads
one JSON `ABIResponse` from WASI `stdout`:

```json
{
  "abiVersion": 1,
  "operation": "parse_filename",
  "config": {
    "mode": "strict"
  },
  "payload": {
    "path": "/media/Horizon (2024).mkv",
    "probe": {
      "HasVideo": true,
      "HasAudio": true,
      "DurationSeconds": 6420,
      "Tags": { "language": "en" }
    }
  }
}
```

And the guest writes:

```json
{
  "ok": true,
  "data": {
    "matched": true,
    "parsed": {
      "Title": "Horizon",
      "Year": 2024
    }
  }
}
```

Supported ABI v1 operations:

| Operation | Purpose | Request / Response |
| --- | --- | --- |
| `parse_filename` | Parse one file path and probe | `ParseFilenameRequest` / `ParseFilenameResponse` |
| `parse_filename_batch` | Parse a slice of files in one WASI call | `ParseFilenameBatchRequest` (`items`) / `ParseFilenameBatchResponse` (`results`) |
| `score_candidate` | Score one scraper candidate in `[0, 1]` | `ScoreCandidateRequest` / `ScoreCandidateResponse` |
| `score_candidate_batch` | Score a batch of candidates in one WASI call | `ScoreCandidateBatchRequest` (`items`) / `ScoreCandidateBatchResponse` (`scores`) |
| `run_action` | Execute an operator-triggered action | `RunActionRequest` / `RunActionResponse` |
| `format_webhook` | Render webhook headers/body (Core owns URL & delivery) | `FormatWebhookRequest` / `FormatWebhookResponse` |
| `surface_query` | Populate a Store-safe interactive Viewer surface (`search`, `workflow`, or contextual `entity-detail`) | `SurfaceQueryRequest` / `SurfaceQueryResponse` |
| `surface_action` | Handle a Viewer surface action/toggle | `SurfaceActionRequest` / `SurfaceActionResponse` |
| `handle_extension` | Handle a Core-brokered parent extension call | `HandleExtensionRequest` / `HandleExtensionResponse` |
| `subtitle_search` | Search external subtitle providers by hash, title, or ordinals | `SubtitleSearchRequest` / `SubtitleSearchResponse` |
| `subtitle_download` | Fetch UTF-8 caption text or its base64 encoding by provider `fileId` | `SubtitleDownloadRequest` / `SubtitleDownloadResponse` |
| `run_scheduled_task` | Execute a host-scheduled or manually triggered background task | `RunScheduledTaskRequest` / `RunScheduledTaskResponse` |
| `on_event` | React to filtered server lifecycle and playback events | `EventRequest` / `EventResponse` |
| `metadata_search` | Search custom metadata/artwork providers for candidates | `MetadataSearchRequest` / `MetadataSearchResponse` |
| `metadata_fetch` | Fetch full metadata fields, external IDs, and artwork URLs for a selected candidate | `MetadataFetchRequest` / `MetadataFetchResponse` |

#### Batch scan operations

During large library scans, Core can send `parse_filename_batch` and
`score_candidate_batch` carrying `{"items": [...]}` slices so one WASI
instantiation handles a batch of files or candidates. Using Go's
[`wasmguest`](reference/wasmguest.md), `Handler` automatically loops
`ParseFilename` / `ScoreCandidate` when `ParseFilenameBatch` /
`ScoreCandidateBatch` is omitted, or you can supply dedicated batch callbacks
to amortize setup work across `items`.

### `beamfall_host` WASI imports (`host_call` and `host_read`)

Sandboxed WASM addons reach approved Core services exclusively through two
imported functions in module `"beamfall_host"`:

1. `host_call(reqPtr uint32, reqLen uint32) int32` — guest passes a UTF-8 JSON
   `HostCallRequest` (`{"method": "...", "payload": ...}`) in linear memory.
   - Return value `>= 0`: byte length of the serialized `HostCallResponse`
     buffered on the host for this call (`0` means empty reply).
   - Return value `< 0`: negative error code from the host runtime.
2. `host_read(dstPtr uint32, dstCap uint32) int32` — guest allocates `n` bytes
   (bounded, e.g. 16 MiB max) and reads the buffered `HostCallResponse` JSON
   (`{"ok": true, "data": ...}` or `{"ok": false, "error": "..."}`).

Host RPC methods available via `beamfall_host`:

| Method | Permission / Gate | Purpose |
| --- | --- | --- |
| `log` | Built-in (redacted) | Structured host logging (`level`, `message`, `fields`) |
| `http.request` | `declared-outbound` + approved origin | Proxied outbound HTTP/HTTPS with zero-exposure secret injection |
| `state.get` | `status-write` | Read a plugin-scoped JSON KV entry (`StateEntry` or `null`) |
| `state.put` | `status-write` | Create/update a plugin-scoped JSON KV entry (<= 64 KiB JSON) |
| `state.delete` | `status-write` | Delete a plugin-scoped JSON KV entry |
| `state.list` | `status-write` | List plugin-scoped KV entries by `prefix` and `limit` |
| `catalog.lookup_external_ids` | `read-catalog` (high-risk audited) | Reveal-filtered lookup from external IDs (`ExternalIDQuery`) to Core `mediaID`s |
| `catalog.search` | `read-catalog` (high-risk audited) | Search Reveal-filtered catalog items (`CatalogMediaSummary`) by query/library/profile |
| `catalog.get_media` | `read-catalog` (high-risk audited) | Read Reveal-filtered metadata (`CatalogMediaDetail`) for one `mediaID` |
| `catalog.write_metadata` | `write-metadata` (high-risk audited) | Apply undoable typed field edits (`MetadataFieldWrite`); respects user-locked fields |
| `catalog.create_collection` | `write-collections` (high-risk audited) | Create a collection in an approved Library and return its `collectionID` |
| `catalog.add_collection_media` | `write-collections` (high-risk audited) | Append visible Media items to a collection in the same Library |
| `catalog.set_artwork` | `write-artwork` (high-risk audited) | Import artwork bytes into a named slot; never overwrites locked artwork |
| `catalog.write_markers` | `write-markers` (high-risk audited) | Write detected timeline markers (`MarkerWrite`); manual user markers always win |
| `playback.read_state` | `read-playback-state` (high-risk audited) | Read one approved Profile's playback progress and watched state (`PlaybackState`) |
| `playback.set_watched` | `write-watch-state` (high-risk audited) | Mark one visible Media item watched or unwatched for one approved Profile |
| `extension.list` | Extension broker | Discover active child extensions bound to an `extensionPointID` |
| `extension.invoke` | Extension broker (audited) | Invoke a bound child extension provider (`handle_extension`) |

#### Zero-exposure secret injection

WASM addons never read raw API keys or tokens into WASM linear memory for
outbound API calls. In `HTTPRequest` (`http.request`), specify secret key names
(stored in Core's `0600` secret store) via:

- `secretHeaders`: maps HTTP header name -> Core secret key name, e.g.
  `{"X-Api-Key": "api-key"}` or `{"Authorization": "bearer-token"}`.
- `secretQuery`: maps query parameter name -> Core secret key name, e.g.
  `{"apikey": "api-key"}`.

Core resolves the plugin-scoped secret bytes immediately before dialing, injects
them into the outbound request, and redacts headers, URLs, and query strings
from activity audit rows and transport error messages.

#### Operator-approved HTTPS and LAN outbound origins

`http.request` never allows a guest to open raw sockets or dial arbitrary IPs:

- **Public HTTPS origins** must be declared in the package manifest as exact
  origins (`https://host[:port]`, hostname only, no literal IPs, no paths or
  credentials) AND explicitly approved by the server operator. Core's hardened
  outbound proxy performs DNS-once resolution, verifies public routability
  (blocking loopback, private, link-local, and cloud-metadata `169.254.169.254`
  IPs), and refuses cross-origin redirects.
- **Local / LAN origins** (`LocalApproved`) can be approved explicitly by the
  operator at runtime (HTTP or HTTPS, hostname or LAN IP, e.g.
  `http://media-helper.local:8080` or `http://192.168.1.50:8080`) without being
  hardcoded in the manifest; link-local/cloud-metadata, unspecified, and
  multicast IP ranges remain unconditionally blocked.

#### Plugin-scoped KV state

Addons holding `status-write` can persist operational state across stateless WASI
invocations via `state.get`, `state.put`, `state.delete`, and `state.list`.
Keys are strictly namespaced to the calling plugin, values are bounded valid
JSON (`<= 64 KiB`), and `StateEntry` carries `{key, value, updatedAt}`.

#### Reveal-filtered catalog and playback RPCs

Addons granted `read-catalog` can inspect visible Beamfall Libraries via
`catalog.lookup_external_ids`, `catalog.search`, and `catalog.get_media`.
Write operations (`catalog.write_metadata`, `catalog.create_collection`,
`catalog.add_collection_media`, `catalog.set_artwork`, `catalog.write_markers`)
and profile-bound playback operations (`playback.read_state`,
`playback.set_watched`) each require their dedicated high-risk grant, write an
audit ledger entry, enforce the strict intersection of the plugin's Library
grant and the acting `CallerContext` Profile's allowed Libraries, never bypass
Reveal filtering, and honor user locks (locked metadata fields, locked artwork
slots, and manual timeline markers are never overwritten).

#### Store-safe interactive Viewer surfaces

Plugins can power interactive Viewer panels across `search`, `workflow`, and
contextual `entity-detail` placements using structured, plain-text data
(`SurfaceQueryRequest`/`Response`, `SurfaceActionRequest`/`Response`) without
shipping HTML, JS, or CSS:

- Core stamps verified `CallerContext` (`profileID`, `profileName`, `isOwner`,
  `isAdmin`, `locale`) onto every request so plugins never trust client-claimed
  identity. For contextual `entity-detail` surfaces, Core also stamps the active
  item's `mediaID` and/or `entityID` onto `SurfaceQueryRequest` and
  `SurfaceActionRequest`.
- Responses return bounded plain-text `SurfaceItem` cards (`title`, `subtitle`,
  `description`, `imageURL`, `badgeLabel`, `badgeTone`, `mediaID`, `meta`,
  `actions`), `FilterOption` pills (with optional `count`), `HeaderToggle`
  switches, and `ItemAction` buttons (with optional `confirmMessage`,
  `promptLabel`, `promptPlaceholder`, and JSON `payload`).
- Core strips any markup tags, enforces rune and cardinality limits, validates
  image URLs and `mediaID` slugs, and restricts `tone` values to closed
  vocabularies (`ActionToneDefault`/`Primary`/`Danger`;
  `BadgeToneNeutral`/`Accent`/`Success`/`Warning`/`Danger`).
- **Store distribution firewall**: consumer app-store clients and `beamfall_appstore`
  builds automatically suppress surfaces from plugins with non-empty
  `StoreSensitivity` (`"adult"` or `"acquisition-adjacent"`), third-party
  provenance, or unverified/unsigned trust state.

#### Child extension providers (`ExtensionPoints` and `Extends`)

A parent plugin may declare up to `sdk.MaxExtensionPoints` (16) typed slots in
`Bundle.ExtensionPoints`, and a child addon binds to one slot via
`Bundle.Extends` (depth-1 composition only — a bundle setting `Extends` cannot
declare `ExtensionPoints`). At runtime, Core mediates discovery and execution:

1. Parent calls `extension.list` (optionally filtered by `extensionPointID`) to
   receive active `ExtensionDescriptor` entries (`ExtensionListResult`).
   `ListExtensions` also filters the returned bindings by exact extension point
   ID for hosts that return all bindings. An empty ID selects all points.
2. Parent calls `extension.invoke` (`ExtensionInvokeRequest` naming
   `childPluginID`, `extensionPointID`, `interface`, and bounded `input`).
3. Core checks depth-1/cycle rules, payload caps (`<= 256 KiB`), slot timeouts,
   concurrency semaphores, and attenuated 5-way permissions (parent ∩ child ∩
   slot ceiling ∩ requested ∩ approved), writes an audit record, and dispatches
   `handle_extension` to the child.

---

### Complete WASM ABI examples

#### Go (`github.com/beamfall/plugin-sdk/wasmguest/abiv1`)

The examples alias the canonical ABI v1 package as `wasmguest`. Existing
guests can keep their original import and callbacks; see
[compatibility notes](../COMPATIBILITY.md#v0714-abi-v1-guest-support-and-scraper-pagination).

`wasmguest` is pure Go standard library (zero external dependencies, not even
`golang.org/x/text`) so compiled `.wasm` binaries remain minimal and portable.

```go
package main

import (
	"encoding/json"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	wasmguest "github.com/beamfall/plugin-sdk/wasmguest/abiv1"
)

var titleYearRe = regexp.MustCompile(`^(.*?)\s*\((\d{4})\)$`)

func main() {
	wasmguest.Run(wasmguest.Handler{
		ParseFilename: func(cfg map[string]string, req wasmguest.ParseFilenameRequest) (wasmguest.ParseFilenameResponse, error) {
			base := strings.TrimSuffix(filepath.Base(req.Path), filepath.Ext(req.Path))
			title, year := base, 0
			if m := titleYearRe.FindStringSubmatch(base); len(m) == 3 {
				title = strings.TrimSpace(m[1])
				year, _ = strconv.Atoi(m[2])
			}
			_ = wasmguest.Log("debug", "parsed filename", map[string]any{"title": title, "mode": cfg["mode"]})
			return wasmguest.ParseFilenameResponse{
				Matched: title != "",
				Parsed:  wasmguest.ParsedMedia{Title: title, Year: year},
			}, nil
		},
		QuerySurface: func(_ map[string]string, req wasmguest.SurfaceQueryRequest) (wasmguest.SurfaceQueryResponse, error) {
			httpResp, err := wasmguest.HTTPRequestCall(wasmguest.HTTPRequest{
				Method:        "GET",
				URL:           "https://api.example.test/v1/search?q=" + req.Query,
				Headers:       map[string]string{"Accept": "application/json"},
				SecretHeaders: map[string]string{"X-Api-Key": "api-key"},
			})
			if err != nil {
				return wasmguest.SurfaceQueryResponse{}, err
			}
			var remote struct {
				Results []struct {
					ID    string `json:"id"`
					Title string `json:"title"`
					Year  int    `json:"year"`
				} `json:"results"`
			}
			if err := json.Unmarshal([]byte(httpResp.Body), &remote); err != nil {
				return wasmguest.SurfaceQueryResponse{}, err
			}

			ids := make([]wasmguest.ExternalIDQuery, 0, len(remote.Results))
			for _, r := range remote.Results {
				ids = append(ids, wasmguest.ExternalIDQuery{Scheme: "example", Value: r.ID})
			}
			inLibrary, _ := wasmguest.LookupExternalIDs(req.Caller.ProfileID, ids)

			items := make([]wasmguest.SurfaceItem, 0, len(remote.Results))
			for _, r := range remote.Results {
				mediaID := inLibrary["example:"+r.ID]
				badge, tone := "Available", wasmguest.BadgeToneNeutral
				if mediaID != "" {
					badge, tone = "In Library", wasmguest.BadgeToneSuccess
				}
				items = append(items, wasmguest.SurfaceItem{
					ID:         r.ID,
					Title:      r.Title,
					Subtitle:   strconv.Itoa(r.Year),
					BadgeLabel: badge,
					BadgeTone:  tone,
					MediaID:    mediaID,
					Actions: []wasmguest.ItemAction{{
						ID:          "bookmark",
						Label:       "Bookmark",
						Tone:        wasmguest.ActionTonePrimary,
						PromptLabel: "Note",
						Payload:     json.RawMessage(`{"id":"` + r.ID + `"}`),
					}},
				})
			}
			return wasmguest.SurfaceQueryResponse{Title: "Catalog Companion", Items: items}, nil
		},
		InvokeSurfaceAction: func(_ map[string]string, req wasmguest.SurfaceActionRequest) (wasmguest.SurfaceActionResponse, error) {
			if err := wasmguest.StatePut("bookmark:"+req.Caller.ProfileID, req.Payload); err != nil {
				return wasmguest.SurfaceActionResponse{}, err
			}
			return wasmguest.SurfaceActionResponse{OK: true, Message: "Saved bookmark", Refresh: true}, nil
		},
	})
}
```

Compile to WASI and test natively (without compiling WASM) using
`wasmguest.SetTestHostCall`:

```sh
# Native unit test with mocked beamfall_host RPCs
go test ./...

# Compile portable plugin.wasm
GOOS=wasip1 GOARCH=wasm CGO_ENABLED=0 go build -o plugin.wasm .
```

#### Rust (`wasm32-wasip1`)

In Rust, declare the `beamfall_host` extern block directly and read/write JSON
over `stdin`/`stdout` (using `serde` / `serde_json` in a `wasm32-wasip1` crate):

```rust
use std::io::{self, Read, Write};
use serde::{Deserialize, Serialize};
use serde_json::{json, Value};

const MAX_HOST_BYTES: usize = 16 * 1024 * 1024;

#[link(wasm_import_module = "beamfall_host")]
unsafe extern "C" {
    fn host_call(req_ptr: u32, req_len: u32) -> i32;
    fn host_read(dst_ptr: u32, dst_cap: u32) -> i32;
}

#[derive(Deserialize)]
#[serde(rename_all = "camelCase")]
struct AbiRequest {
    abi_version: u32,
    operation: String,
    #[serde(default)]
    config: std::collections::HashMap<String, String>,
    payload: Value,
}

#[derive(Serialize)]
struct AbiResponse {
    ok: bool,
    #[serde(skip_serializing_if = "Option::is_none")]
    error: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    data: Option<Value>,
}

#[derive(Deserialize)]
struct HostCallResponse {
    ok: bool,
    #[serde(default)]
    error: String,
    #[serde(default)]
    data: Value,
}

fn call_host(method: &str, payload: Value) -> Result<Value, String> {
    let req_bytes = serde_json::to_vec(&json!({ "method": method, "payload": payload }))
        .map_err(|e| e.to_string())?;
    if req_bytes.len() > MAX_HOST_BYTES {
        return Err("host request exceeds 16 MiB".into());
    }
    let len = unsafe { host_call(req_bytes.as_ptr() as u32, req_bytes.len() as u32) };
    if len < 0 {
        return Err(format!("host_call failed with code {len}"));
    }
    if len == 0 {
        return Ok(Value::Null);
    }
    let size = len as usize;
    if size > MAX_HOST_BYTES {
        return Err(format!("host response {size} exceeds 16 MiB"));
    }
    let mut buf = vec![0u8; size];
    let read_n = unsafe { host_read(buf.as_mut_ptr() as u32, buf.len() as u32) };
    if read_n < 0 {
        return Err(format!("host_read failed with code {read_n}"));
    }
    buf.truncate(read_n as usize);
    let reply: HostCallResponse = serde_json::from_slice(&buf).map_err(|e| e.to_string())?;
    if !reply.ok {
        return Err(if reply.error.is_empty() { "host call failed".into() } else { reply.error });
    }
    Ok(reply.data)
}

fn handle(req: AbiRequest) -> Result<Value, String> {
    if req.abi_version != 1 {
        return Err(format!("unsupported abiVersion {}", req.abi_version));
    }
    match req.operation.as_str() {
        "parse_filename" => {
            let path = req.payload.get("path").and_then(Value::as_str).unwrap_or("");
            let stem = std::path::Path::new(path).file_stem().and_then(|s| s.to_str()).unwrap_or("");
            Ok(json!({ "matched": !stem.is_empty(), "parsed": { "Title": stem } }))
        }
        "surface_query" => {
            let query = req.payload.get("query").and_then(Value::as_str).unwrap_or("");
            let http_resp = call_host("http.request", json!({
                "method": "GET",
                "url": format!("https://api.example.test/v1/search?q={query}"),
                "secretHeaders": { "X-Api-Key": "api-key" }
            }))?;
            let _cached = call_host("state.get", json!({ "key": "last-sync" }))?;
            Ok(json!({
                "title": "Rust Addon",
                "items": [{ "id": "1", "title": format!("Status {}", http_resp["statusCode"]) }]
            }))
        }
        other => Err(format!("unsupported operation {other:?}")),
    }
}

fn main() {
    let mut input = Vec::new();
    io::stdin().read_to_end(&mut input).unwrap();
    let out = match serde_json::from_slice::<AbiRequest>(&input) {
        Ok(req) => match handle(req) {
            Ok(data) => AbiResponse { ok: true, error: None, data: Some(data) },
            Err(err) => AbiResponse { ok: false, error: Some(err), data: None },
        },
        Err(err) => AbiResponse { ok: false, error: Some(err.to_string()), data: None },
    };
    serde_json::to_writer(io::stdout(), &out).unwrap();
}
```

Compile with:

```sh
rustup target add wasm32-wasip1
cargo build --release --target wasm32-wasip1
```

#### TypeScript / JavaScript (WASI)

Any WASI-capable JS/TS toolchain (such as QuickJS-WASI / Javy with imported host
bindings) speaks the exact same `beamfall_host` linear-memory ABI and JSON
`stdin`/`stdout` envelope:

```ts
// Host import bindings exposed by the WASI JS runtime for module "beamfall_host":
declare const beamfallHost: {
  hostCall(reqBytes: Uint8Array): number;
  hostRead(dst: Uint8Array): number;
};
declare function readStdin(): Uint8Array;
declare function writeStdout(bytes: Uint8Array): void;

const enc = new TextEncoder();
const dec = new TextDecoder();
const MAX_HOST_BYTES = 16 * 1024 * 1024;

interface AbiRequest {
  abiVersion: number;
  operation: string;
  config?: Record<string, string>;
  payload: Record<string, unknown>;
}

function callHost<T = unknown>(method: string, payload: unknown): T {
  const reqBytes = enc.encode(JSON.stringify({ method, payload }));
  const n = beamfallHost.hostCall(reqBytes);
  if (n < 0) throw new Error(`host_call failed with code ${n}`);
  if (n === 0) return null as T;
  if (n > MAX_HOST_BYTES) throw new Error(`host response ${n} exceeds 16 MiB`);

  const buf = new Uint8Array(n);
  const readN = beamfallHost.hostRead(buf);
  if (readN < 0) throw new Error(`host_read failed with code ${readN}`);

  const reply = JSON.parse(dec.decode(buf.subarray(0, readN))) as {
    ok: boolean;
    error?: string;
    data?: T;
  };
  if (!reply.ok) throw new Error(reply.error || "host call failed");
  return reply.data as T;
}

function dispatch(req: AbiRequest): unknown {
  if (req.abiVersion !== 1) {
    throw new Error(`unsupported abiVersion ${req.abiVersion}`);
  }
  switch (req.operation) {
    case "parse_filename": {
      const path = String(req.payload.path ?? "");
      const base = path.split("/").pop()?.replace(/\.[^.]+$/, "") ?? "";
      return { matched: base.length > 0, parsed: { Title: base } };
    }
    case "surface_query": {
      const resp = callHost<{ statusCode: number; body: string }>("http.request", {
        method: "GET",
        url: `https://api.example.test/v1/items?q=${encodeURIComponent(String(req.payload.query ?? ""))}`,
        secretHeaders: { "X-Api-Key": "api-key" },
      });
      callHost("state.put", { key: "last-status", value: { status: resp.statusCode } });
      return {
        title: "TypeScript Addon",
        items: [{ id: "status", title: `HTTP ${resp.statusCode}` }],
      };
    }
    default:
      throw new Error(`unsupported operation ${req.operation}`);
  }
}

try {
  const req = JSON.parse(dec.decode(readStdin())) as AbiRequest;
  writeStdout(enc.encode(JSON.stringify({ ok: true, data: dispatch(req) })));
} catch (err) {
  const message = err instanceof Error ? err.message : String(err);
  writeStdout(enc.encode(JSON.stringify({ ok: false, error: message })));
}
```

---

## Tier 3: OS-sandboxed Integration Workers

When a plugin needs a long-lived background process, persistent event tailing,
or native tooling that cannot run inside a stateless WASI invocation, ship an
OS-sandboxed Integration Worker supervised by Core's `integrationhost`:

- **Process confinement**: Core launches the worker inside an OS sandbox
  (Landlock + seccomp-BPF on Linux, `sandbox-exec` on macOS) and passes
  `--host-api-socket <unix-socket-path>` alongside a one-shot capability token
  on file descriptor 3 (`fd 3`).
- **Length-prefixed JSON IPC over UDS**: Every frame on the Unix domain socket is
  a **4-byte big-endian unsigned length** followed by that exact number of UTF-8
  JSON bytes (`maxFrameBytes = 1 MiB`). Keeping IPC on the socket leaves
  `stdout`/`stderr` free for structured diagnostics without corrupting control
  frames.
- **Handshake & capability negotiation (protocol v2)**: The worker opens the UDS,
  reads the token from `fd 3`, and sends a handshake frame (`token`,
  `minVersion`, `maxVersion`, `capabilities` such as `"plugin-surface-v1"` and
  `"extensions-v1"`). Core replies with the negotiated version and active
  capabilities.
- **Full-duplex RPC surface**:
  - **Worker -> Core**: permission-gated methods (`read-catalog`,
    `subscribe-events`, `get-secret`, `set-secret`, `enqueue-job`,
    `request-ingest`, `request-file-mutation`, `request-outbound`,
    `publish-artifact`, `write-status`, `link-profile`, `state-get`/`put`/
    `delete`/`list`, `lookup-external-ids`, `extension-list`/`invoke`, and
    scoped catalog write/playback methods) carrying Core-minted `causationToken`
    headers for mutation containment.
  - **Core -> Worker**: inbound `run-action`, `surface-query`, `surface-action`,
    and `handle-extension` frames answered by `action-result`, `surface-result`,
    and `extension-result` frames keyed by `requestID`.

---

## Tier 4: Compiled-in First-Party Domain Plugins

A first-party domain plugin is its own Go module (`github.com/beamfall/plugin-*`)
compiled directly into Core. It contributes four kinds of seams:

1. **A `Bundle`** — validated with `sdk.ValidateBundle` / `sdk.ValidateBundles`
   at startup.
2. **Scan hooks** — a `FilenameParser` (or `ContextFilenameParser`) and
   `MatchScorer`, plus optional `MediaFieldParser` / `TypedMediaFieldParser`
   extensions. Core may invoke each implemented hook separately in one scan pass,
   so hooks sharing expensive sidecar parsing should cache per-call internally.
3. **A Migration Wizard `Source`** (optional) — yields deterministic
   `ForeignItem`s from a predecessor server.
4. **Scrobble `Adapter`s** (optional) — concrete integrations built over the
   neutral `scrobble` substrate.

---

## `beamfall-plugin` CLI workflow

Use `beamfall-plugin` during local authoring, signing, packaging, and
smoke-testing, alongside Core's server administration commands (`beamfall plugin`):

| Command | Role in the workflow |
| --- | --- |
| `beamfall-plugin init` | Scaffold a new plugin directory with `manifest.json`, `bundle.json`, guest entrypoint (`main.go` using `wasmguest`, or Rust/TS template), and conformance test harness. |
| `beamfall-plugin validate` | Validate `bundle.json` against `sdk.ValidateBundle` (vocabularies, scoped `ConfigFields`, `VisibleWhen` cycle checks, `SurfaceSpec` anti-markup rules, `ExtensionPoints`/`Extends`) and verify `manifest.json` consistency. |
| `beamfall-plugin keygen` | Generate an Ed25519 author signing keypair (public/private key + `kid`) for signing `.sig.json` envelopes or local third-party plugin server catalogs. |
| `beamfall-plugin pack` | Deterministically package `manifest.json`, `bundle.json`, and optional `plugin.wasm` (computing `wasmSHA256`) into a reproducible `.bfp` archive, optionally emitting a signed `.sig.json` trust envelope. (Core servers also provide `beamfall plugin pack` and `beamfall plugin export-builtin`.) |
| `beamfall-plugin verify` | Verify `.bfp` ZIP safety limits, `wasmSHA256` constant-time digest, Ed25519 author/registry countersignatures, and `[sdkFloor, sdkCeiling]` compatibility against the target SDK version. |
| `beamfall-plugin run` | Execute a packaged `.bfp` or `plugin.wasm` locally against sample `ABIRequest` JSON inputs and mocked `beamfall_host` fixtures (`http.request`, `state.*`, `catalog.*`, `playback.*`, `extension.*`) without booting Core. |
| `beamfall-plugin repo build` | Build a signed static community repository (`index.json`, Ed25519 signature, and SHA-256 digests) from a directory of `.bfp` packages in one command for static hosting (GitHub Pages, S3, Caddy, or Nginx). |

Typical inner loop:

```sh
beamfall-plugin init my-companion --runtime wasm-wasi-v1
beamfall-plugin validate ./my-companion
GOOS=wasip1 GOARCH=wasm CGO_ENABLED=0 go build -o ./my-companion/plugin.wasm ./my-companion
beamfall-plugin keygen --out ./keys
beamfall-plugin pack --bundle ./my-companion/bundle.json --wasm ./my-companion/plugin.wasm \
  --capabilities parser,scorer,surface --key ./keys/author.key --out ./dist/my-companion-1.0.0.bfp
beamfall-plugin verify ./dist/my-companion-1.0.0.bfp --sig ./dist/my-companion-1.0.0.bfp.sig.json
beamfall-plugin run ./dist/my-companion-1.0.0.bfp --op parse_filename --input ./testdata/parse.json
beamfall-plugin repo build --dir ./dist --key ./keys/author.key \
  --base-url https://addons.example.test/repo --out ./public
```

On a Core server, install or sideload via `beamfall plugin install` /
`beamfall plugin sideload --confirm` (or the Console Plugins area).

---

## Zero-downtime Console hot-reload & live diagnostics

Beamfall Core is designed so operators configure, reload, and debug plugins
without dropping active playback or restarting the server:

- **Live scoped config propagation**: Changes saved in the Beamfall Console at
  `"server"`, `"library"`, or `"profile"` scope emit a `ConfigChangeBus` event
  and take effect on the very next WASM invocation (`ABIRequest.Config` resolved
  with precedence `default < server < library < profile`) or worker call — no
  WASM recompilation or process restart required.
- **Zero-downtime inventory hot-reload & rollback**: Staging, upgrading,
  disabling, or rolling back `.bfp` addons (via the Console Plugins UI, `SIGHUP`,
  or `beamfall plugin rollback`) swaps the active inventory snapshot atomically
  while preserving bounded rollback history (`history.json`) and cleanly draining
  in-flight invocations.
- **Live diagnostics in the Console**: Each plugin card surfaces:
  - **Provenance & trust standing**: `First-Party` / `Third-Party` / `Sideloaded`
    and `Trusted` / `Unsigned` / `Tampered` / `Revoked` diagnostics.
  - **Capabilities, grants & outbound policy**: Approved high-risk permissions
    and exact public HTTPS / local LAN outbound origin allowlists.
  - **Structured runtime logs & status rows**: `beamfall_host` `"log"` events,
    worker `status-write` status & dead-letter summaries, and execution
    latency/timeout/error diagnostics.

---

## Migrating from Jellyfin Plugins

Developers coming from Jellyfin's in-process C#/.NET plugin ecosystem can port
every major plugin category to sandboxed Beamfall `.bfp` addons without
in-process reflection, raw database access, server restarts, or injected client
HTML/CSS/JavaScript.

### Concept mapping

| Jellyfin plugin concept | Beamfall equivalent | Security & isolation upgrade |
| --- | --- | --- |
| `ISubtitleProvider` | ABI v1 `subtitle_search` + `subtitle_download` (`wasmguest.Handler.SubtitleSearch` / `SubtitleDownload`) | Sandboxed WASI execution; outbound HTTP via `http.request` with zero-exposure `SecretHeaders` / `SecretQuery`; Core validates and stores captions |
| `IScheduledTask` | ABI v1 `run_scheduled_task` (`wasmguest.Handler.RunScheduledTask`) + `catalog.*` / `state.*` RPCs | Host-managed cron/manual trigger; audited high-risk grants (`read-catalog`, `write-collections`, `write-metadata`); bounded execution timeout |
| `IEventConsumer` / `ISessionManager` listeners | ABI v1 `on_event` (`wasmguest.Handler.OnEvent`) + `playback.read_state` / `playback.set_watched` | Filtered event stream (`event-subscribe`); profile-bound playback grants; zero-exposure external scrobble credentials |
| `IRemoteMetadataProvider` / `IRemoteImageProvider` | Tier 1 `ScraperSpec` OR ABI v1 `metadata_search` + `metadata_fetch` (+ optional `catalog.write_metadata` / `catalog.set_artwork`) | Core fetches approved HTTPS artwork URLs itself; undoable metadata writes; locked metadata fields and locked artwork slots are never overwritten |
| Intro / chapter detection plugins | `run_scheduled_task` or `on_event` + `catalog.write_markers` (`MarkerWrite` with `SegmentKindIntro` / `SegmentKindRecap` / `SegmentKindCredits`) | Structured timeline markers with detector `method` and `[0, 1]` `confidence`; **manual user markers always win** |
| Custom CSS / client theme overrides | Declarative WCAG-safe skin pack (semantic palette/accent/surface tokens in `.bfp`) | Contrast-checked against WCAG AA before activation; zero raw CSS/JS injection; native clients (Web, Apple, Android, Linux, Windows) keep layout and focus accessibility intact |
| Web UI injections / item detail tabs | Contextual `entity-detail` Viewer surface (`surface_query` + `surface_action` carrying `mediaID` / `entityID`) | Host-sanitized plain-text cards and actions across every native client; guarded by anti-markup sanitization and Store distribution firewall |
| Unsigned third-party `manifest.json` repositories | `beamfall-plugin repo build` signed static repository (`index.json` + Ed25519 signature + SHA-256 digests) | Offline cryptographic verification (`catalogindex`) with zero backend server required |

### 1. Subtitle Providers (`subtitle_search` & `subtitle_download`)

Port `ISubtitleProvider` by implementing `SubtitleSearch` and `SubtitleDownload`
in `wasmguest.Handler`. Core computes the file hash (`OSHash`) and byte size on
the host so the WASM module never touches local disks, and injects API keys via
`SecretHeaders`:

```go
wasmguest.Handler{
	SubtitleSearch: func(_ map[string]string, req wasmguest.SubtitleSearchRequest) (wasmguest.SubtitleSearchResponse, error) {
		httpResp, err := wasmguest.HTTPRequestCall(wasmguest.HTTPRequest{
			Method:        "GET",
			URL:           "https://subtitles.example.test/v1/search?hash=" + req.OSHash + "&lang=" + strings.Join(req.Languages, ","),
			SecretHeaders: map[string]string{"Api-Key": "subtitles-api-key"},
		})
		if err != nil {
			return wasmguest.SubtitleSearchResponse{}, err
		}
		var out wasmguest.SubtitleSearchResponse
		if err := json.Unmarshal([]byte(httpResp.Body), &out); err != nil {
			return wasmguest.SubtitleSearchResponse{}, err
		}
		return out, nil
	},
	SubtitleDownload: func(_ map[string]string, req wasmguest.SubtitleDownloadRequest) (wasmguest.SubtitleDownloadResponse, error) {
		httpResp, err := wasmguest.HTTPRequestCall(wasmguest.HTTPRequest{
			Method:        "GET",
			URL:           "https://subtitles.example.test/v1/files/" + req.FileID,
			SecretHeaders: map[string]string{"Api-Key": "subtitles-api-key"},
		})
		if err != nil {
			return wasmguest.SubtitleDownloadResponse{}, err
		}
		return wasmguest.SubtitleDownloadResponse{
			Format:        "vtt",
			Content:       httpResp.Body,
			ContentBase64: httpResp.BodyBase64,
		}, nil
	},
}
```

### 2. Scheduled Tasks (Auto-Collections & periodic sync)

Port `IScheduledTask` (such as Auto-Collections or periodic catalog curation)
by implementing `RunScheduledTask` and calling `CatalogSearch`,
`CatalogCreateCollection`, `CatalogAddCollectionMedia`, and `StatePut`:

```go
wasmguest.Handler{
	RunScheduledTask: func(cfg map[string]string, req wasmguest.RunScheduledTaskRequest) (wasmguest.RunScheduledTaskResponse, error) {
		items, err := wasmguest.CatalogSearch(cfg["query"], cfg["library_id"], "", 100)
		if err != nil {
			return wasmguest.RunScheduledTaskResponse{}, err
		}
		if len(items) == 0 {
			return wasmguest.RunScheduledTaskResponse{OK: true, Summary: "no matching media"}, nil
		}
		colID, err := wasmguest.CatalogCreateCollection(cfg["library_id"], cfg["collection_name"], "Curated automatically")
		if err != nil {
			return wasmguest.RunScheduledTaskResponse{}, err
		}
		ids := make([]string, 0, len(items))
		for _, item := range items {
			ids = append(ids, item.MediaID)
		}
		if err := wasmguest.CatalogAddCollectionMedia(colID, ids); err != nil {
			return wasmguest.RunScheduledTaskResponse{}, err
		}
		record, _ := json.Marshal(map[string]string{"collectionID": colID})
		if err := wasmguest.StatePut("last-run:"+req.ScheduleID, record); err != nil {
			return wasmguest.RunScheduledTaskResponse{}, err
		}
		return wasmguest.RunScheduledTaskResponse{
			OK:             true,
			Summary:        "updated collection " + colID,
			ItemsProcessed: len(ids),
		}, nil
	},
}
```

### 3. Event Listeners (Scrobblers & notifications)

Port `IEventConsumer` / `ISessionManager` scrobblers and notification hooks by
implementing `OnEvent`. Core delivers filtered lifecycle and playback events
(`media.added`, `playback.started`, `playback.stopped`,
`playback.watched`) with verified IDs, while `PlaybackReadState` and
`PlaybackSetWatched` enable two-way watch-state sync for an approved Profile:

```go
wasmguest.Handler{
	OnEvent: func(_ map[string]string, req wasmguest.EventRequest) (wasmguest.EventResponse, error) {
		if req.Event != "playback.watched" && req.Event != "playback.stopped" {
			return wasmguest.EventResponse{OK: true, Handled: false}, nil
		}
		state, err := wasmguest.PlaybackReadState(req.ProfileID, req.MediaID)
		if err != nil {
			return wasmguest.EventResponse{}, err
		}
		if state != nil && state.Watched {
			body, _ := json.Marshal(map[string]any{
				"mediaID":     req.MediaID,
				"occurredAt":  req.OccurredAt,
			})
			_, err = wasmguest.HTTPRequestCall(wasmguest.HTTPRequest{
				Method:        "POST",
				URL:           "https://scrobble.example.test/v1/history",
				Headers:       map[string]string{"Content-Type": "application/json"},
				SecretHeaders: map[string]string{"Authorization": "scrobble-bearer"},
				Body:          string(body),
			})
			if err != nil {
				return wasmguest.EventResponse{}, err
			}
			return wasmguest.EventResponse{OK: true, Handled: true, Summary: "scrobbled " + req.MediaID}, nil
		}
		return wasmguest.EventResponse{OK: true, Handled: true, Summary: "skipped unwatched"}, nil
	},
}
```

### 4. Custom Metadata & Artwork Scrapers

When a provider's API cannot be expressed with a Tier 1 declarative
`ScraperSpec`, implement `MetadataSearch` and `MetadataFetch` in a WASM addon.
Core ranks candidates, fetches approved HTTPS artwork URLs itself, and applies
field edits without ever overwriting user-locked fields or locked artwork slots.
Background enrichment tasks can also write directly via `CatalogWriteMetadata`
and `CatalogSetArtwork`:

```go
wasmguest.Handler{
	MetadataSearch: func(_ map[string]string, req wasmguest.MetadataSearchRequest) (wasmguest.MetadataSearchResponse, error) {
		resp, err := wasmguest.HTTPRequestCall(wasmguest.HTTPRequest{
			Method:        "GET",
			URL:           "https://metadata.example.test/v1/search?q=" + req.Query,
			SecretHeaders: map[string]string{"X-Api-Key": "metadata-key"},
		})
		if err != nil {
			return wasmguest.MetadataSearchResponse{}, err
		}
		var out wasmguest.MetadataSearchResponse
		if err := json.Unmarshal([]byte(resp.Body), &out); err != nil {
			return wasmguest.MetadataSearchResponse{}, err
		}
		return out, nil
	},
	MetadataFetch: func(_ map[string]string, req wasmguest.MetadataFetchRequest) (wasmguest.MetadataFetchResponse, error) {
		resp, err := wasmguest.HTTPRequestCall(wasmguest.HTTPRequest{
			Method:        "GET",
			URL:           "https://metadata.example.test/v1/items/" + req.ExternalID + "?locale=" + req.Locale,
			SecretHeaders: map[string]string{"X-Api-Key": "metadata-key"},
		})
		if err != nil {
			return wasmguest.MetadataFetchResponse{}, err
		}
		var out wasmguest.MetadataFetchResponse
		if err := json.Unmarshal([]byte(resp.Body), &out); err != nil {
			return wasmguest.MetadataFetchResponse{}, err
		}
		return out, nil
	},
}
```

### 5. Custom Markers (intro, recap, credits & chapters)

Port intro/credits/chapter analyzers by calling `CatalogWriteMarkers` from a
scheduled task or `media.added` event handler. Supply a stable detector `method`
slug and bounded `MarkerWrite` entries (`SegmentKindIntro`, `SegmentKindRecap`,
`SegmentKindCredits`, or titled chapter/point markers). Core preserves the
**manual-always-wins** rule so plugin detections never clobber user edits:

```go
introEnd := 88.5
err := wasmguest.CatalogWriteMarkers(mediaID, "community-chapters", []wasmguest.MarkerWrite{
	{
		Title:        "Opening Title",
		StartSeconds: 14.0,
		EndSeconds:   &introEnd,
		SegmentKind:  wasmguest.SegmentKindIntro,
		Confidence:   0.92,
		Tags:         []string{"opening"},
	},
})
```

### 6. WCAG-Safe Skins (declarative theme tokens, no CSS injection)

Instead of shipping raw CSS that breaks across Web, Apple, Android, Linux, and
Windows clients or degrades focus visibility, Beamfall themes ship as
declarative **WCAG-safe skin packs** in the top-level `"skins"` array of
`manifest.json` inside a `.bfp` bundle. Core parses `manifest.json` with
strict JSON decoding (`DisallowUnknownFields`, no duplicate keys, no trailing
data), so only the documented `BFPManifestSkin` fields (`id`, `name`, `mode`,
`tokens`) are accepted.

Each `.bfp` package may declare up to 16 skins (`MaxBFPSkins = 16`). Every skin
entry requires:

- `id`: unique lowercase slug within the package.
- `name`: plain-text display name (1–120 characters, no markup tags).
- `mode`: `"dark"` or `"light"`.
- `tokens`: map of 1–64 semantic color tokens (`MaxBFPSkinTokens = 64`). Keys
  must match `^[a-zA-Z][a-zA-Z0-9_-]{0,63}$` and values must be `#RRGGBB` or
  `#RRGGBBAA` hex colors (alpha is ignored during WCAG 2.2 contrast checks).

```json
{
  "skins": [
    {
      "id": "midnight-slate",
      "name": "Midnight Slate",
      "mode": "dark",
      "tokens": {
        "bgRoot": "#0E1117",
        "bgSurface": "#161B24",
        "text": "#F2F5F9",
        "accent": "#4DA3FF"
      }
    }
  ]
}
```

**Required WCAG-2.2 AA checked tokens:** Core requires four color tokens and
enforces these contrast floors before accepting the package:

- `bgRoot`, `bgSurface`, `text`, and `accent` are all required.
- `text` on `bgRoot` >= **4.5:1** (`WCAGAANormal`).
- `text` on `bgSurface` >= **4.5:1** (`WCAGAANormal`).
- `accent` on `bgRoot` >= **3.0:1** (`WCAGAALarge`).

**Optional ADR-0231 role override tokens:** Core also accepts optional role
overrides alongside the four required tokens: `bgRaised`, `bgOverlay`, `line`,
`lineSoft`, `borderStrong`, `textMuted`, `accentInk`, `accentOnLight`,
`focusRing`, `stateDirect`, `stateRemote`, `stateRestricted`, `stateWarning`,
and `stateDanger`.

Once installed, `.bfp` skins appear automatically in Core's Theme Studio /
Profile theme presets as read-only `bfp:<pluginID>:<skinID>` presets. Native
clients retain full control over typography, layout geometry, focus rings,
reduced motion, and assistive-technology trees.

### 7. Contextual `entity-detail` Surfaces

Port Jellyfin item-detail tabs, companion badges, and per-item action buttons by
declaring a Viewer surface with placement `"entity-detail"`. When a user opens a
Media or Entity detail page, Core stamps `MediaID` and/or `EntityID` alongside
the verified `CallerContext` onto `SurfaceQueryRequest` and
`SurfaceActionRequest`. Your addon reads Reveal-filtered item details via
`CatalogGetMedia` and returns plain-text `SurfaceItem` cards and actions rendered
natively on every client:

```go
wasmguest.Handler{
	QuerySurface: func(_ map[string]string, req wasmguest.SurfaceQueryRequest) (wasmguest.SurfaceQueryResponse, error) {
		detail, err := wasmguest.CatalogGetMedia(req.MediaID, req.Caller.ProfileID)
		if err != nil || detail == nil {
			return wasmguest.SurfaceQueryResponse{EmptyMessage: "No details available"}, err
		}
		return wasmguest.SurfaceQueryResponse{
			Title: "Companion Notes",
			Items: []wasmguest.SurfaceItem{{
				ID:         detail.MediaID,
				Title:      detail.Title,
				Subtitle:   fmt.Sprintf("%d", detail.Year),
				BadgeLabel: detail.MediaClass,
				BadgeTone:  wasmguest.BadgeToneAccent,
				MediaID:    detail.MediaID,
				Actions: []wasmguest.ItemAction{{
					ID:    "mark-watched",
					Label: "Mark Watched",
					Tone:  wasmguest.ActionTonePrimary,
				}},
			}},
		}, nil
	},
	InvokeSurfaceAction: func(_ map[string]string, req wasmguest.SurfaceActionRequest) (wasmguest.SurfaceActionResponse, error) {
		if req.ActionID == "mark-watched" && req.MediaID != "" {
			if err := wasmguest.PlaybackSetWatched(req.Caller.ProfileID, req.MediaID, true); err != nil {
				return wasmguest.SurfaceActionResponse{}, err
			}
			return wasmguest.SurfaceActionResponse{OK: true, Message: "Marked watched", Refresh: true}, nil
		}
		return wasmguest.SurfaceActionResponse{OK: false, Message: "Unknown action"}, nil
	},
}
```

### 8. 1-Command Signed Static Community Repositories (`beamfall-plugin repo build`)

In Jellyfin, community authors publish an unsigned `manifest.json` on GitHub
Pages. Beamfall preserves that zero-infrastructure static hosting model while
adding cryptographic authenticity and integrity verification in one command:

```sh
# 1. Package and sign one or more .bfp addons into ./dist
beamfall-plugin pack --bundle ./bundle.json --wasm ./plugin.wasm \
  --capabilities subtitle,outbound --key ./keys/repo.key \
  --out ./dist/subtitles-helper-1.0.0.bfp

# 2. Generate the signed static repository into ./public
beamfall-plugin repo build \
  --dir ./dist \
  --key ./keys/repo.key \
  --base-url https://addons.example.test/repo \
  --name "Community Subtitle & Companion Addons" \
  --out ./public
```

`beamfall-plugin repo build` deterministically copies verified `.bfp` packages,
computes SHA-256 digests and `[sdkFloor, sdkCeiling]` compatibility metadata,
writes `index.json`, and signs it with the Ed25519 repository key
(`index.json.sig` + public key fingerprint). Upload `./public` to any static
host (GitHub Pages, Cloudflare Pages, S3, or Nginx); Core operators subscribe to
the repository URL and pin its public key directly in the Console Plugins area.

---

## Update planning and child extensions

The [`updateplan`](reference/updateplan.md) package is a host-side planning
primitive, not a plugin loader. Its caller first verifies signed catalog metadata
and immutable artifact digests, then supplies only that authenticated metadata to
the pure offline resolver. The result is a deterministic,
dependency-before-dependent plan. Fetching, staging, operator approval,
rollback and activation remain Core responsibilities under ADR-0241; delivery
URLs never affect selection or the plan digest.

A package may declare typed extension slots for child modules (`ExtensionPoints`).
Each slot names an interface and API range plus permission and resource ceilings.
A child binds to one exact parent slot (`Extends`) and can only request a
subset of that authority. Core still intersects the result with server and
operator policy. Children cannot declare further slots (depth-1 composition),
and planning does not grant in-process execution.

## Declarative surfaces, not downloaded UI

Plugins describe static or template-driven surfaces by composing host-rendered
SDK primitives:

- **`LayoutSpec` + `SectionSpec`**: Chooses `browse` or `detail` roles and
  optional archetypes; ordered `SectionSpec` values select fixed section kinds
  and bind `SourceSpec` feeds, localized `Title` / `Subtitle`, `CardStyle`,
  `Limit`, `HideWhenEmpty`, artwork slots, playback affordances, and bounded
  filter/sort choices.
- **`HomeRowSpec` (`Bundle.HomeRows`)**: Up to 8 Home row candidates, each a
  `SectionSpec` of kind `shelf`, `grid` or `list` with a required locale-map
  title, plus `Suggested` (at most 2). Rows read only the plugin's own Library
  kind. Only first-party Suggested rows join the default Home; the rest wait in
  the row catalog for a user or Manager to add them (ADR-0251 §3.4).
- **`SurfaceSpec` (`Bundle.Surfaces`)**: Binds closed Beamfall-owned templates
  (`SurfaceTemplateDefinitions()`) across fixed placements
  (`SurfacePlacements()`) within declared `[TemplateVersionMin, TemplateVersionMax]`
  major.minor bounds. `ValidateSurfaceSpecs` enforces template/slot kind rules,
  placement multiplicity limits, and an anti-markup copy firewall.
- **`ActionSpec`**: Supplies localized labels, an optional host-known `Icon`,
  declared `Risk`, `RequiredPermissions`, and typed `InputFields` (including
  conditional `VisibleWhen` rules). Clients render native controls and
  confirmations while Core authorizes and performs the action.
- **`PlayerSpec` (`Bundle.PlayerSpecs`)**: Declares how the host player
  presents the plugin's plays (ADR-0246): transport rows, skip intervals,
  directional and system-skip inputs, info sheet tabs, playback options,
  up-next and post-play, Marker affordances and overflow (`more`) entries.
  Each spec `extends` a host preset (`PlayerSpecPresets()`) and overrides only
  what differs; `appliesTo` selects plays by the bundle's own `EntityKinds`
  names and `MediaClasses`, and the most specific selector wins. Every value
  comes from a closed shape-named vocabulary (`PlayerSpecControls()`,
  `PlayerSpecTabs()`, ...); a plugin Action reaches the overflow menu as
  `action:<id>`, at most four of them. `requiredCapabilities` lists the
  `PlayerSpecCapabilityIDs()` a client must render for the plugin to play at
  all, and each must be used by the spec. `ValidateBundle` rejects an invalid
  spec with a `*PlayerSpecError` whose diagnostics name each violation
  (`ValidatePlayerSpecs` runs the same rules on raw JSON); a spec declaring a
  newer `schemaVersion` is ignored with a warning, not rejected. The contract
  schema and validation vectors are vendored under `contracts/player-spec/v1/`.

Clients own native rendering, responsive layout, focus/accessibility semantics,
and performance adaptations. Plugins never ship HTML, JavaScript, CSS, SwiftUI,
Compose, or another client-executed view implementation.

## Declaring the Bundle

`Bundle` is the root of everything declarative. The load-bearing parts:

- **Identity**: `ID`, `Version`, `SDKFloor` — the minimum SDK semver the
  bundle requires; Core rejects bundles whose floor is newer than the SDK it
  embeds — and `SDKCeiling`, the required upper bound of the listing compat
  range `[SDKFloor, SDKCeiling]` that `CompatibleWithSDK` and the `sdktest.Admit`
  compat gate check. Both bounds must be non-empty valid semvers, share a major
  version, and satisfy `SDKFloor <= SDKCeiling`.
- **Display**: `DisplayName` and `MediaLabel` are `LocaleString` maps
  (BCP-47), and English (`"en"`) is the required fallback anchor — `L()`
  resolves through it. Clients render `MediaLabel` for the wire entity inside
  this plugin's Libraries; the schema name stays `Media`.
- **Vocabularies, not free text**: archetypes, artwork slots, section kinds,
  source kinds, field types, scraper kinds, surface placements, card styles, etc.
  are fixed SDK vocabularies (`Archetypes()`, `FieldTypes()`, `CardStyles()`, …).
  `ValidateBundle` rejects values outside them. New vocabulary values are
  SDK/client releases, not plugin releases.
- **Entity Kinds** (`EntityKind`): the plugin's domain entities (artist,
  album, series, …) with typed fields (`FieldSpec`) and relations to `Media`
  (`MediaKindName` is the reserved relation target).
- **Typed Media fields** (`MediaFields`): fields on the wire entity itself,
  assigned at parse/identification time; Core stores and serves them without
  interpreting values. A plugin that subdivides its Media declares a text
  field named `class` keyed to `MediaClassLabels` by convention.
- **Media subtitle** (`MediaSubtitle`): ordered template segments that tell
  sibling Media apart on a card or list row, for example `S{sequence}`,
  `E{index}`, `{episode-title}`. Placeholders name a declared text or number
  Media field or a structural ordinal (`sequence`, `index`, `index-end`).
  Hosts render it with `RenderMediaSubtitle`: a segment with a missing value is
  dropped and the rest join with `" · "`.
- **Store sensitivity**: `StoreSensitivity` (`"adult"` /
  `"acquisition-adjacent"`) is a declared floor that store-distributed clients
  use to suppress the plugin's surfaces; it complements, not replaces, the
  structural client-side denylist.
- **Scrapers** (`ScraperKinds()`): declarative fetch-and-map definitions —
  network kinds (`http-json`, `http-graphql`, `rss`) require an https
  endpoint + URL templates; `exif` is the lone local-file kind and runs in
  the scan pass instead of the network identification pipeline.

### Declaring an asynchronous producer action

An operator-initiated `ActionSpec` may set `Producer` when it transforms staged
files into generated artifacts. The descriptor is deliberately narrow:

- each `StagedInputSpec` names accepted canonical media types and a byte limit;
- `ProviderRequirement` names a generic task class and hard CPU, memory,
  scratch-disk, wall-time and GPU-posture ceilings;
- each `GeneratedOutputSpec` names accepted canonical media types and a byte
  limit; and
- the action's risk is `high` and it requires the declared `plugin-job` and
  `publish-artifact` permissions. Publication is high risk and separately
  approved.

At runtime Core supplies a `ProducerJob`. Its `StagedFile` values contain
authenticated metadata and opaque, expiring read capabilities—not host paths,
URLs, bytes, credentials or Library identifiers. Core also supplies a
write-only capability confined to the job's private artifact-staging namespace,
a non-secret job ID and publication-intent digest, a causation token, and a
Core-owned binding digest. Destination publication bearer authority never
leaves Core.
That digest commits to the plugin/action/job, ordered source metadata,
generation plan, admitted provider/runtime revision, destination and expiry. A
worker returns a `ProducerResult` that echoes the exact job ID and digests and
may contain only a `GeneratedArtifact` whose name, media type and byte length
match the descriptor; the result binds its bytes by SHA-256 and records each
code/model/voice/dataset component's digest and canonical SPDX license
expression. Bounded attribution text and digest-bound notice/model-card/dataset-card
references preserve distribution obligations. `ProducerCheckpoint` is versioned
and opaque so a durable job can resume without Core interpreting plugin state; it
echoes the same job binding, is sensitive and redacted from logs, and expires
with the job and sources.

These SDK types grant nothing by themselves. Core owns bounded staging,
capability expiry, durable checkpoints, confinement, resource enforcement,
digest verification, audit, atomic publication and cleanup. A host that has not
implemented those seams keeps them unavailable even when a bundle declares the
permissions. Producers remain manual actions until a later contract explicitly
defines automation retry, idempotency, commitment and disable/uninstall rules.

## Configuring shelves and grids

Declare up to 16 credit roles in `Bundle.CreditRoles`. Each role has a unique
lowercase slug `ID` and a localized `Label` with an English fallback, such as
`sdk.CreditRoleSpec{ID: "translator", Label: sdk.L("Translator")}`.
An `entity-items` source targeting a declared `person` archetype can set
`CreditRole` to a role ID from the same bundle. Two shelves can use the same
entity kind and request different roles. Each shelf requires an exact role
match. Leave `CreditRole` empty to include people across all roles, including
people whose credits lack a role.

A grid section can set `ProgressFilter` to `not-started`, `in-progress`, or
`finished` for the current profile. Leave it empty to include every progress
state. Set `SortKey` to an entry in
[`GridSortKeys()`](reference/sdk.md#func-gridsortkeys), or leave it empty to
use the source's default order. The `person-relation` key sorts by the name of
a related person with the credit role selected by `SortCreditRole`. This key
requires a role ID from the same bundle. The `ordered-container-position` key
uses the item's resolved child position in a container whose kind declares
`OrderedChildren`. These options require host support.

## Implementing the scan seam

`FilenameParser.Parse(path, probe)` returns the best-guess `ParsedMedia` for
one unidentified file (the `ParseProbe` carries scan's FFmpeg view: streams,
duration, tags). Parsing must be **deterministic** — same input, same output —
and the conformance harness enforces that. `MatchScorer.Score(candidate,
parsed)` ranks scraper search candidates against the parse; identification
policy (`IdentificationPolicy` on the Bundle) decides whether Core may act on
scores automatically (`auto`, the empty default) or routes everything to the
manual queue (`queue`).

## Implementing an importer Source

`Source` is called once per import run: `Categories()` declares which of the
fixed import categories (`CategoryWatchState`, `CategoryRatings`,
`CategoryCollections`, `CategorySubscriptions`, `CategoryItemState`) the
items carry, and `Items(ctx)` yields every `ForeignItem`. The match key
follows the item's shape: a file-keyed item resolves by its recorded file
`Path`, then by `ExternalID`s; an item carrying a `Scrobble` (a
metadata-keyed play) resolves by the scrobble metadata chain — track,
confirmed by artist, album as tiebreaker — *instead of* Path;
`Subscription` / `ItemState` items are keyed by feed URL (plus item GUID),
never by Path; and a `SmartCollection` imports as a static current-member
snapshot, surfaced on the report's distinct smart-collection→static warning
line. An item with no Path, no Scrobble, and no external IDs is recorded
unmatched. Runs are re-runnable — an error aborts the whole job rather than
half-applying. Fields outside the run's selected categories are ignored even
when populated.

## Implementing scrobble Adapters

The `scrobble` package is the engine and seam layer only: `Dispatcher`
routes `WatchedEvent`s by `Service` and `MediaClass` (`video` / `audio`),
handles retry/dead-letter/skip, and loads adapter config via the registry
(`LoadAdapters`). The plugin module contributes the `Service` constants and
`Adapter` implementations, using the seam's `SecretSource` / `LinkSource` /
`Doer` for credentials, account links, and HTTP. Concrete adapters live in
their owning plugin modules (e.g. `github.com/beamfall/plugin-music`,
`github.com/beamfall/plugin-filmtv`), never in the SDK. See
[reference/scrobble.md](reference/scrobble.md) for the exact signatures.

**What an adapter declares.** Each `Adapter` returns its outbound endpoint
origins from `DeclaredEndpoints() []string`. A bare host (no scheme) declares
the https origin on the default port; cleartext http or a non-default port
must be declared explicitly (e.g. `"http://127.0.0.1:8080"` in tests).
`LoadAdapters` wraps the injected `Doer` in an allowlist that matches the
**full origin** — scheme + host + port — so a declared https endpoint never
authorizes an http downgrade on the same host, and a request to any
undeclared origin is rejected.

**The allowlist + redirect-guard contract.** The allowlist checks the
**initial** request origin only; it cannot see redirects the `Doer` follows
internally. So a declared origin that 30x-es to an undeclared one would escape
the allowlist unless the composition root closes that gap. For the "rejects
requests to any other origin" promise to hold end-to-end, the composition root
**must** make the injected `Doer` refuse cross-origin redirects — install
`scrobble.RedirectGuard(endpoints func() []string)` on
`http.Client.CheckRedirect`, or configure the client to not follow redirects.
`RedirectGuard` applies the same scheme+host+port origin check to every
redirect hop, calling `endpoints` per hop so it always reflects the currently
declared set.

## Conformance: proving the contract in your CI

Every plugin pins golden vectors with `sdktest` in its own
`conformance_test.go`:

- `sdktest.RunBundleConformance` — Bundle + locale invariants. Every plugin
  has a Bundle, so **every plugin calls this one**. It includes
  `RequirePlayerSpecNegativeCorpus`, which proves invalid Player Specs are
  rejected with their named diagnostic codes whether or not the bundle
  declares any.
- `sdktest.RunConformance` — golden filename-parse vectors for the
  `FilenameParser` (includes the determinism check). The vector table must
  also clear a coverage floor: at least one `WantOK: false` vector (a
  hostile input the parser correctly refuses) and at least one
  `WantOK: true` vector whose `Want` sets two or more `ParsedMedia` fields.
- `sdktest.RunScoreConformance` — golden match-score vectors for the
  `MatchScorer`. `Score` must be **deterministic** and return a value in
  [0,1]; NaN or an out-of-range value is a contract violation the runner
  fails loudly rather than picks on.
- `sdktest.RunMatchCorpus` — the matching-regression corpus:
  `MatchFamily` groups of `MatchCase` fixtures drive the parser + scorer
  through a fail-closed pick against a frozen candidate set (the winner must
  score strictly above the case's `MinScore`, defaulting to
  `DefaultMatchThreshold`; a `MinScore` outside [0,1] or NaN is a fixture
  error). Candidate popularity breaks EXACT score ties at the top only — it
  never promotes a lower score. Fixtures are hermetic: the harness swaps
  `http.DefaultTransport` for a sealing transport and reds any case that
  attempts an outbound request, even one whose error the plugin swallows.
  Because that guard mutates process-global state, corpus runs are
  serialized — do **not** call `RunMatchCorpus` under `t.Parallel()`.
- `sdktest.RunImporterConformance` — golden Migration Wizard importer vectors
  for `sdk.Source`. Each `ImporterVector` grades one Source on
  the categories it declares (from the fixed `ImportCategories` vocabulary),
  deterministic `ForeignItems`, **repeatability** (two runs must agree),
  **cancellation** (a cancelled context yields an error and no items), and
  **failure atomicity** (a `WantErr` run reports an error and emits no partial
  items). Category, determinism, cancellation, and atomicity violations each red
  with a message naming the dimension.
- `sdktest.RunScraperTraceConformance` — golden **reference traces** for
  declarative `ScraperSpec`s. `CompileScraperTrace` re-derives, purely and
  offline, what a spec *should* produce for an input: the request plan (implicit
  method, path/query substitution, auth placement, pagination) and the mapping
  outputs (response-path resolution, transforms, artwork composition, emitted
  values). It is a **reference-trace validator, not the scraper executor** —
  Core owns the executor; this is the independent oracle it is checked against,
  and it never fetches anything. A method, URL, auth-placement, pagination,
  response-path, transform, or artwork divergence each reds diagnostically.
- `sdktest.RequireEntityKindVocab` — pins the bundle's declared `EntityKind`
  name + archetype pairs (`KindVocab`) against a design of record, so a
  rename or archetype change reds the plugin's own gate instead of drifting.
- `sdktest.RequireBundlesValid` / `sdktest.RequireBundlesReject` — the
  accept and reject paths of the cross-plugin `sdk.ValidateBundles` contract
  (e.g. a colliding kind name), for tests that activate more than one
  bundle together.

For WASM addons built on `wasmguest`, pair `sdktest.RunBundleConformance` with
unit tests using `wasmguest.SetTestHostCall` and `wasmguest.Dispatch` to prove
ABI v1 payload handling and host-call integration natively without spinning up a
full WASI host.

The runners also invoke `sdktest.RequireAllowedImports`, a **targeted static
gate** over the plugin module's non-test Go files — NOT a full dependency
allowlist (third-party modules are reviewed via `go.mod` in registry
admission). It denies importing `net`, `net/smtp`, `os/exec`, `plugin`,
`syscall`, and `unsafe`, plus every other network-capable `net/*` package
(`net/rpc`, `net/textproto`, `net/http/httputil`, …) — the transitive-reach
guard, since a module-wide walk catches such a package pulled in through a
local helper; only the parse-only value packages `net/url` and `net/netip` are
permitted from that tree. It allows `net/http` only in registered
`scrobble.Adapter` seam files (outbound calls only inside `Adapter.Submit`);
bans constructing an `http.Client`/`http.Transport` or touching the HTTP
defaults anywhere (adapters must use the injected scrobble `Doer`); bans
filesystem-mutating `os` functions outside SDK-declared hook seams —
capturing one as a function value counts — plus `os.StartProcess` /
`os.FindProcess`; and bans dot imports, which would defeat the selector
checks. A contract break reds the plugin's CI and its tagged release instead
of drifting silently.

## Versioning and dependencies

- Pin the SDK by **tagged semver** in `go.mod` — committed plugin modules
  must not `replace github.com/beamfall/plugin-sdk`. Local development may
  use an uncommitted `go.work`. Policy details: [COMPATIBILITY.md](../COMPATIBILITY.md).
- Set `Bundle.SDKFloor` to the oldest SDK your bundle actually works with.
- The SDK's dependency surface is the Go standard library plus
  `golang.org/x/text` (Unicode normalization in bundle validation); don't
  propose SDK changes that widen it. `wasmguest` itself uses the Go standard
  library only.

## Regenerating these docs

The API reference and `llms.txt` / `llms-full.txt` are generated:

```sh
script/gen-docs.sh
```

Run it after any exported-API or doc-comment change; hand-edit only this
guide, the README, COMPATIBILITY.md, and the
[registry admission runbook](registry-admission-runbook.md).
