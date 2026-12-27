---
id: M5-FOLLOWUPS
title: "M5 follow-up: decide whether invalid Go map identities need representation"
depends_on: [M5]
status: planned
workstream: membership
owns:
  - Future quorum/tracker representation changes and their differential cases
---

# M5 representation follow-ups

M5 matches every valid upstream state and all unchanged fixtures. Two malformed-input details need an explicit future decision rather than silent claims of exact equivalence.

## Outgoing-map nil identity

Go can construct a non-joint `tracker.Config` whose `Voters[1]` is present but empty; `checkInvariants` rejects it with `cfg.Voters[1] must be nil when not joint`. Blood's `JointConfig.second` is always a value `MajorityConfig`, so nil and present-empty outgoing maps have the same representation and this invalid state cannot be constructed.

Decide whether M6 or a later hardening milestone needs to admit and diagnose that malformed Go state. If yes, change the joint-config representation and update M2/M3/M5 canonical differentials together. Do not add a parallel boolean solely for valid raft flows: present-empty and nil outgoing maps have identical valid behavior.

## Multiply-invalid error selection

Go iterates maps when checking invariants, so a config with several independent violations can report different first errors across processes. Blood sorts IDs before validation and therefore chooses a stable first error.

Keep this deterministic behavior unless exact emulation of Go's unspecified iteration is explicitly required. Add any future malformed-config differential with one independent violation at a time, or encode the sorted-error contract in both adapters for multiply-invalid cases.

## Evidence and boundary

See [M5 verification](../M5-verification.md). No upstream fixture is unparseable, no valid state is unrepresentable, and no fixture expectation was modified. These follow-ups do not block M6's valid membership-change flows.
