# SOW-0182 - Rust Last Visible Entry Without Collecting All Offsets

## Status

Status: open

Sub-state: tracked 2026-12-02 from the SOW-0176 regression; scheduled after
the stacked PRs merge (user decision 2026-12-02).

## Requirements

### Purpose

Follow the performance contract: get an Online file's last visible entry
without expanding the whole entry array.

### User Request

The user decided on 2026-12-02 to track this follow-up as a pending SOW, not
to fix it inside the open stack.

### Assistant Understanding

Facts:

- `rust/src/crates/journal-core/src/file/reader_recovery.rs:394-416`
  `reader_last_visible_entry` collects every entry offset into a vector to
  read the last one (used by `list_boots` via `rust/src/journal/src/boots.rs`)
  for every Online file, and for any file whose header has no
  `tail_entry_offset` (`header_size < 272`, older systemd), archived or not.
  The work is O(entries) and allocates.
- SOW-0176's regression fix bounds that allocation, but the full walk remains.

Inferences:

- Walking the entry array chain to its last node and reading that node's last
  live slot gives the same answer at O(array nodes) cost. The chain walk
  must not trust the header item count, which may be damaged.

Unknowns:

- Whether the Go counterpart does the same work; check it during analysis.

### Acceptance Criteria

- `reader_last_visible_entry` returns the same result without collecting all
  offsets. Verified by the boot tests, including
  `list_boots_survives_huge_header_entry_count`, and by a test comparing it to
  the full collection on live, recovered and damaged files.
- Go parity checked, and fixed if Go has the same cost.

## Analysis

Sources checked:

- `rust/src/crates/journal-core/src/file/reader_recovery.rs`
- `rust/src/crates/journal-core/src/file/offset_array.rs`

Current state:

- Full offset collection per Online file per boot listing.

Risks:

- The tail walk must keep the recovered-prefix and tail-hint rules exactly.

## Pre-Implementation Gate

Status: blocked

Blocked on: the Go counterpart analysis (Unknowns), done at activation.
Scheduling was decided by the user on 2026-12-02 (after the stack merges).

Problem / root-cause model:

- See Facts.

Evidence reviewed:

- The files above.

Affected contracts and surfaces:

- Rust boot listing on Online files; Go to be checked.

Existing patterns to reuse:

- `offset_array` node traversal (`List::head`, `Node::next`, `Node::len`).

Risk and blast radius:

- Medium: boot listing correctness on live files.

Sensitive data handling plan:

- None involved.

Implementation plan:

1. Analyze Go, then implement the tail walk in both if needed.

Validation plan:

- The acceptance criteria above, plus the reader hardening matrix.

Artifact impact plan:

- AGENTS.md: none.
- Runtime project skills: none.
- Specs: none expected.
- End-user/operator docs: none.
- End-user/operator skills: none.
- SOW lifecycle: move to done when complete.
- SOW-status.md: updated whenever this SOW changes state.

Open-source reference evidence:

- None needed.

Open decisions:

- None now; the Go analysis may surface one.

## Implications And Decisions

- None yet.

## Plan

1. See the implementation plan.

## Implementation And Review Plan

Implementation:

- The project manager implements and validates the SOW in one chunk.

Reviewers:

- Whole-SOW self-review after local validation; tests are the gate. External
  reviewers are not used.

Repository boundary block for every external-agent prompt:

```text
CRITICAL REPOSITORY BOUNDARY:
- Do not make changes outside this repository for any reason.
- Repository path: current repository root.
- You may inspect external references read-only when the task requires it.
- Write, edit, delete, move, reset, checkout, install, generate, cache, or format nothing outside this repository.
- The only write exception outside the repository is /tmp.
- Prefer .local/ inside this repository for scratch work, generated temporary files, cloned references, logs, and working notes.
```

Failure handling:

- A failing test, audit or activation check (including the Go analysis)
  stops the work; the failure and its fix are recorded in the Execution Log.

## Execution Log

### 2026-12-02

- Created from the SOW-0176 regression.

## Validation

Pending.

## Outcome

Pending.

## Lessons Extracted

Pending.

## Followup

None.

## Regression Log

None.
