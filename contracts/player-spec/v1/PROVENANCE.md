# Player Spec v1 contract (vendored)

These files are byte-identical copies of the core-owned `player-spec` contract boundary
(ADR-0246), taken from `github.com/beamfall/beamfall` at commit
`76c9c3dc16df7b4bc5d105bb41bfefb5cfc711c3` (`contracts/player-spec/v1/`, contract version 1.0.0).
The three files are unchanged at the reviewed core head
`98792262b01b7a9ec16339ec548c6dcb0a97e13d` (`playerspec-2-core`); its changes since `76c9c3dc1` are
resolver-only (`internal/playerspec/resolve.go` guarantees), which this SDK does not port.
Core is the producer; this SDK is a registered consumer. Do not edit them here: change the
contract in core, then refresh this copy before core pins the new version.

| File | SHA-256 |
|---|---|
| `schema.json` | `220adc1c3f3c653d60fd022f54bfe3e8c21ae7955d47c72f38c422218c160ec1` |
| `presets.json` | `be064d6f8851be84d3771978ae09e8f2e700f081fd1deba9d51fa5395b594528` |
| `vectors-resolution.json` | `d7f481450f9947a87b542f0a6ab76759507ea3f84c8f55a5dc79bfc20a27178b` |

- `schema.json` is the declared form `Bundle.PlayerSpecs` serializes to. `playerspec_contract_test.go`
  checks the SDK types and vocabularies against it.
- `presets.json` is embedded by the SDK validator: the merged-spec rules (transport, navigation,
  option homes, required capabilities) run over the preset a spec inherits.
- `vectors-resolution.json`: `playerspec_vectors_test.go` runs every `validation` vector through
  `ValidatePlayerSpecs` and `ValidateBundle`. The `resolution`, `canonicalization` and `digest`
  sections are core's resolver and are not used here.

Refresh:

```sh
for f in schema.json presets.json vectors-resolution.json; do
  git -C <core checkout> show <commit>:contracts/player-spec/v1/$f > contracts/player-spec/v1/$f
done
shasum -a 256 contracts/player-spec/v1/*.json   # update the table and the commit above
go test ./ -run PlayerSpec
```
