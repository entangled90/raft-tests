# Vendored Blood proto runtime

- Upstream: `anomalyco/blood`
- Tag: `v0.0.22`
- Commit: `0d07ddcf89721ce27cff19f8a346029fc0f28937`
- Source directory: `pkg/proto`
- License: MIT; see `LICENSE`

This is an exact, unmodified copy of the proto runtime sources needed by generated-style message codecs. The schema parser/generator (`pkg/proto/gen`), `apps/bproto`, tests, and unrelated packages are not vendored. The pinned etcd schema is proto2, while `bproto` accepts only proto3, so this repository calls the runtime directly from explicit proto2 codecs.

Copied files:

- `package.blood`
- `types.blood`
- `reader.blood`
- `reader/packed_fixed.blood`
- `reader/packed_varint.blood`
- `writer.blood`
- `writer/packed.blood`
- `README.md`
- `LICENSE` from the Blood repository root

Verify the copy against the pinned Blood checkout with `bash scripts/proto/check-vendor.sh`.

The root `blood-lint.json` allows `large_copy_struct` because the exact upstream `proto.Reader` is a 72-byte `@derive(Copy)` type and the runtime relies on inexpensive reader copies. The allowance preserves the pinned source rather than changing its API or ownership semantics; it does not suppress any warning-tier lint rule.
