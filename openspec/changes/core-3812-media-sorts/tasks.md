## 1. Build

- [x] 1.1 Add `MediaSortSpec`, `MaxMediaSortFields` and `Bundle.MediaSorts`
- [x] 1.2 Validate media sorts in `ValidateBundle`
- [x] 1.3 Regenerate docs with `script/gen-docs.sh`; CHANGELOG entry

## 2. Prove

- [x] 2.1 Unit test: a valid sort passes; each invalid shape is rejected
- [x] 2.2 `openspec validate core-3812-media-sorts --type change --strict` passes
- [x] 2.3 `script/gate.sh` passes on the lane head in candidate mode for v0.7.6

## 3. Close

- [ ] 3.1 Tag v0.7.6, then archive this change before completing the ticket
