---
id: M1
title: "M1: Port raftpb types, proto2 wire codecs, entryID, and logSlice"
depends_on: [M0]
status: merged
workstream: data-model
owns:
  - raft/raft.proto and its provenance
  - raft/raftpb.blood
  - raft/raftpb_wire.blood
  - raft/types.blood
  - vendor/blood-proto/
  - M1 tests, fixtures, and differential scenarios
---

# M1: Port raftpb types, proto2 wire codecs, entryID, and logSlice

## Objective

Create the shared data model with upstream-compatible values, defaults, validation behavior, helper semantics, and **exact etcd proto2 wire interoperability**. D2 was revised during M1: wire compatibility is required, not excluded.

## Decision gates

- **D2 revised:** use the exact pinned proto2 `raft.proto` as the schema authority and explicit codecs over Blood's `pkg/proto` runtime. Do not convert the schema to proto3; `bproto` accepts only proto3 and conversion could change presence or packing.
- D3 is resolved: use the single `raft` package. Vendor only the pinned proto runtime needed for portable builds; the generator is not a build dependency.
- Preserve optional scalar, nested-message, and byte presence, unknown enum numbers, and unknown protobuf fields. Canonical behavioral differentials remain separate from wire evidence.

## Tasks

- [ ] Read the pinned upstream `raft.proto`, `raftpb` definitions/tests, `types.go`, and helper tests for value, helper, and wire semantics.
- [ ] Copy `raft.proto` exactly, record its commit and SHA-256, and verify it remains byte-identical to the pinned reference.
- [ ] Implement hand-written Blood structs/enums for every message and enum, with `Option` presence, unknown enum values, and `proto.UnknownFields` on every message.
- [ ] Vendor the exact Blood `v0.0.19` proto runtime with license/provenance and declare the workspace dependency.
- [ ] Implement encode/decode/merge codecs for all nine messages in field-number order, including recursive `Message.responses`.
- [ ] Match proto2 behavior: explicit default presence, unpacked repeated emission, packed/unpacked repeated acceptance, singular-submessage merging, last-value-wins scalars, and wrong-wire fields retained as unknown.
- [ ] Port `entryID`, `logSlice`, confchange helpers, `ConfState` equivalence, ensure helpers, and root empty-state helpers with exact comparison and validation semantics.
- [ ] Port applicable `raftpb/*_test.go` and upstream types tests without weakening assertions; document Go-only `unsafe.Sizeof` exclusions.
- [ ] Add repeated bidirectional Go/Blood wire fixtures for empty, present-default, and full values of every message, plus unknowns, wrong wire types, packed fields, merging, non-minimal varints, and malformed inputs.
- [ ] Keep the existing canonical behavioral oracle and document all remaining non-wire diagnostic divergences.

## Deliverables

- `raft/raft.proto`, `raft/raftpb.blood`, `raft/raftpb_wire.blood`, and `raft/types.blood` with in-package tests.
- `vendor/blood-proto/` with exact pinned sources, MIT license, and reproducibility checks.
- Go-generated wire fixtures and `scripts/oracle/wire/check.sh` for repeated bidirectional interoperability checks.
- A compatibility note covering defaults, presence, enums, unknowns, errors, proto2 behavior, and verification evidence.

## Verification

- Run the narrow raftpb/types/wire tests, then `blood test`, `blood check`, and `blood lint`.
- Run every applicable ported upstream raftpb/types test.
- Run `bash scripts/oracle/wire/check.sh`: 27 message cases, edge cases, and malformed inputs must match Go repeatedly in both directions.
- Run `bash scripts/oracle/check-m1.sh` and all pre-existing oracle regressions.
- Run `BLOOD_SRC=<pinned Blood checkout> bash scripts/proto/check-vendor.sh` and verify both source pins and the schema hash.
- Report exact commands and any upstream tests not portable, with reasons.

## Acceptance criteria

- All in-scope upstream tests pass with equivalent assertions.
- Every message round-trips through Go and Blood with identical canonical wire bytes for the fixture suite.
- Absent and present-default fields, including empty bytes, remain distinguishable; unknown fields and unknown enum numbers survive.
- `entryID` and `logSlice` match Go at zero, boundary, wrapping, and invalid-ordering cases.
- The exact proto2 schema and vendored runtime match their pinned sources; no second schema or machine-specific build path is required.
- Later M2/M4 agents can use the values and codecs without changing their semantics.

## Collaboration boundaries

M1 defines shared value and wire semantics. Later issues must request a coordinated change rather than adding component-specific interpretations. M4 must add storage persistence interoperability using these codecs; M8 must retain the wire suite in final verification. Oracle schema changes affecting existing scenarios require integrator review.

## Out of scope

- Quorum, storage, log, or consensus behavior.
- Performance optimization of Entry storage or codec allocation.
- Converting the upstream schema to proto3 or introducing a second hand-maintained schema.
- Making `bproto` a required build dependency; its proto3-only generator cannot consume the pinned proto2 file unchanged.
- A replacement serialization format presented as etcd-compatible.
