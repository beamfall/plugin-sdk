# Player Spec v1 contract (vendored)

These files are byte-identical copies of the core-owned `player-spec` contract boundary
(ADR-0246), taken from `github.com/beamfall/beamfall` at commit
`7ba7e7085fb0aa0a37bfa94a4d8bad4c1d15047b` (`contracts/player-spec/v1/`, contract version 1.0.0, presets 1.2.0), the
Player Spec vocabulary change that adds `inputs.horizontal: skip-interval-scrubber` and
`inputs.vertical: queue` (CORE-3872).
Core is the producer; this SDK is a registered consumer. Do not edit them here: change the
contract in core, then refresh this copy before core pins the new version.

| File | SHA-256 |
|---|---|
| `schema.json` | `e4fc19a1ba4d6ea09236a280ba03297e4768ffe0b9ccefe94afdba2dc37fc06c` |
| `presets.json` | `7211c087e83025d4201bad437acd04098621889490acff89f634e51429dfe16c` |
| `vectors-resolution.json` | `88755ec73b9137ba9917f299fb2bc5dd1f9006bf5fa96ab9456be220e1327e94` |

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
