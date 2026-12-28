# Issue drafts and agent workflow

Each `M*.md` file is an issue-ready draft with local YAML frontmatter. The frontmatter is for coordination; when creating a GitHub issue, use the frontmatter `title` as the issue title and the Markdown after the frontmatter as the body.

No remote issues have been created by this planning change.

## Frontmatter

| Field | Meaning |
| --- | --- |
| `id` | Stable milestone identifier used by dependency links |
| `title` | Issue title |
| `depends_on` | Issues that must be merged first |
| `status` | `planned`, `ready`, `in_progress`, `blocked`, or `done`; initially `planned` |
| `workstream` | Primary coordination group |
| `owns` | Paths the assigned agent may change without a separate ownership agreement |

The integrator updates status. Implementation agents record progress in their branch/PR rather than concurrently editing these planning files.

## Starting an issue

1. Read `plans/README.md`, `plans/PLAN.md`, `plans/DECISIONS.md`, this file, and the assigned issue.
2. Confirm every dependency is merged and every listed decision gate is resolved.
3. Read the pinned upstream source and tests for the assigned component. The M0 pin record is authoritative if paths or behavior differ from older etcd/raft versions.
4. Inspect existing repository guidance and neighboring code before editing.
5. Create one focused branch/PR for the issue, or a sequence of small PRs if the issue explicitly requires phases. Do not stack PRs unless the maintainer requests it.
6. Keep changes within `owns`. Request integrator coordination for shared workspace, package, oracle-protocol, or test-helper changes.
7. Run the issue's verification plus relevant existing checks. Include exact commands, fixture/scenario coverage, and any intentional divergence in the PR.

## Agent dispatch template

Copy this into each implementation session, replacing the placeholders:

> You are the implementation agent for **<M0–M8 issue ID and title>** in `entangled90/bloody-raft`. Read `plans/README.md`, `plans/PLAN.md`, `plans/DECISIONS.md`, `plans/issues/README.md`, and `plans/issues/<issue-file>` before editing. Confirm all dependencies and decision gates, then work only within the issue's ownership boundaries. Use the exact upstream pin, preserve fixtures, add the required ported and differential tests, and record deterministic verification commands. Do not resolve open decisions, change shared protocols, or edit another issue's files without integrator coordination. Deliver a focused branch/PR with the required evidence and report every blocker or intentional divergence.

## File ownership

| Issue | Primary ownership |
| --- | --- |
| M0 | `workspace.blood`, `raft/package.blood`, `reference/`, shared `scripts/oracle/` harness, `scripts/tla/` baseline runner, `scripts/spikes/`, spike/tests scaffolding |
| M1 | `raft/raft.proto`, `raft/raftpb.blood`, `raft/raftpb_wire.blood`, `raft/types.blood`, `vendor/blood-proto/`, associated tests and oracle cases |
| M2 | `raft/quorum.blood`, associated tests, issue-owned fixtures, and oracle cases |
| M3 | `raft/tracker.blood`, associated tests and oracle cases |
| M4 | `raft/log.blood`, `raft/storage.blood`, associated tests and oracle cases |
| M5 | `raft/confchange.blood`, associated tests, issue-owned fixtures, and oracle cases |
| M6 | `raft/raft.blood`, associated core tests and oracle scenarios |
| M7 | `raft/rawnode.blood`, associated tests, interaction replays, and oracle scenarios |
| M8 | `raft/trace.blood`, `scripts/trace/`, `scripts/bench/`, `scripts/oracle/final/`, final differential suite, benchmarks |

`reference/` is read-only after M0 unless the integrator coordinates a new pin. Component fixture copies belong in the issue's own test tree, not in the pinned reference. M1–M7 may add scenarios under `scripts/oracle/scenarios/<id>/`; changes to the shared harness, canonical protocol, or another issue's runners require integrator coordination.

Shared files require a small interface contract agreed with affected agents before editing. Ownership controls conflicts; it does not permit changing another milestone's public semantics unilaterally.

## Required PR evidence

- Link the milestone issue and list any resolved decision IDs.
- Identify the pinned upstream revision used.
- List ported upstream tests and unchanged datadriven fixtures.
- List differential scenarios and canonical outputs compared.
- Report determinism checks, including repeated runs or fixed-seed evidence.
- Report exact verification commands and failures.
- Document intentional divergences and follow-up issues; never hide them in implementation comments.

## Issue sizing

M0–M5 and M7–M8 are intended as focused milestone PRs, although they may be split by vertical testable slices. M6 is deliberately a single-owner or sequential-sub-PR milestone because concurrent edits to election, replication, snapshot, and Ready-adjacent state are high risk. Parallelism comes from independent milestones, not unsafe concurrent edits to one state machine.
