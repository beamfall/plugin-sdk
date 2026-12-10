## 1. Build

- [ ] 1.1 Add `ChildListing.GroupsPath`, `GroupSequence`, `Detail` and `MaxChildDetails`
- [ ] 1.2 Add `EntityMap.KindRelations`; document `{parent}` lookups, ordinal map paths and `Path` `"$"`
- [ ] 1.3 Validate the new fields in `ValidateBundle`, sharing the sibling-relation check with `ContainerRelations`
- [ ] 1.4 Regenerate docs with `script/gen-docs.sh`; CHANGELOG and COMPATIBILITY entries

## 2. Prove

- [ ] 2.1 Unit tests: each new shape is accepted; each invalid shape is rejected
- [ ] 2.2 `openspec validate --all --strict` passes
- [ ] 2.3 gofmt, vet, `go test ./...` and golangci-lint pass on the lane head

## 3. Close

- [ ] 3.1 Tag v0.7.7, then archive this change before completing the ticket
