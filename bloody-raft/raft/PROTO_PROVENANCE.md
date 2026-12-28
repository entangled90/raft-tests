# `raft.proto` provenance

`raft.proto` is an exact, unmodified copy of `raftpb/raft.proto` from:

- Repository: `etcd-io/raft`
- Tag: `v3.7.0`
- Commit: `b867cf13f6bc0dae21204302df97bc2355c3af55`
- SHA-256: `bd0fcbc7b76b85843c038af64bc6ea6ef0863d06335ecab79cb66144ad1aebd1`
- Syntax: **proto2**
- License: Apache License 2.0; see `../reference/LICENSE.etcd-raft`

This file is the schema authority for `raftpb_wire.blood`. Do not convert it to proto3 or maintain a second set of field numbers. Blood's `bproto` generator accepts only proto3, so the codecs call the pinned `pkg/proto` runtime directly and are verified against Go in both directions.

Run `bash scripts/oracle/wire/check.sh` to compare this file with the pinned reference and execute the wire compatibility suite. Run `BLOOD_SRC=/path/to/blood bash scripts/proto/check-vendor.sh` to also verify the vendored Blood runtime against tag `v0.0.22` at commit `0d07ddcf89721ce27cff19f8a346029fc0f28937`.
