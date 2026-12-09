# SOW-0183 - Rust Derived Rotation Size Single Owner

## Status

Status: open

Sub-state: tracked 2026-12-02 from the SOW-0156 regression; scheduled after
the stacked PRs merge (user decision 2026-12-02).

## Requirements

### Purpose

Keep one owner for max-file-size normalization in Rust, so later size fixes
are made once.

### User Request

The user decided on 2026-12-02 to track this follow-up as a pending SOW, not
to fix it inside the open stack.

### Assistant Understanding

Facts:

- `rust/src/crates/journal-log-writer/src/log/helpers.rs`
  `normalize_derived_max_file_size` repeats the alignment, minimum and 4 GiB
  cap of `journal-core` `file.rs` `normalize_journal_max_file_size`. The PR #18
  review blocker had to be fixed in both places.
- They differ on 0: the core maps 0 to the default size, while the derived path
  raises it to 1 before aligning. Go uses one normalizer for both
  (`go/journal/format.go`).

Inferences:

- Exposing the core normalizer, with a way to request the derived behavior for
  0, removes the copy without changing results.

Unknowns:

- The API shape for the derived behavior at 0 (a parameter on the core
  normalizer or a separate function). This is public SDK surface, so it is
  a user decision at activation.

### Acceptance Criteria

- The Rust log writer calls the core normalizer, and its copy is removed.
- Derived rotation sizes are unchanged, verified by the existing derived
  rotation tests and `derived_rotation_size_is_clamped_for_regular_files`.
- `tests/duplication/check_duplication.py` reports no new duplication.

## Analysis

Sources checked:

- `rust/src/crates/journal-log-writer/src/log/helpers.rs`
- `rust/src/crates/journal-core/src/file/file.rs`
- `go/journal/format.go`

Current state:

- Two Rust copies, one Go owner.

Risks:

- A public core function becomes SDK surface; keep it `#[doc(hidden)]` or
  crate-internal across the workspace if possible.

## Pre-Implementation Gate

Status: needs-user-decision

Problem / root-cause model:

- Duplicate normalizer in the Rust log writer (see Facts).

Evidence reviewed:

- The files above.

Affected contracts and surfaces:

- Rust log-writer derived rotation size. Go: none, because it already has one
  owner.

Existing patterns to reuse:

- `journal-core` already exposes `#[doc(hidden)]` helpers to sibling crates.

Risk and blast radius:

- Low: one internal call site.

Sensitive data handling plan:

- None involved.

Implementation plan:

1. Expose the core normalizer to the log writer.
2. Replace the copy and keep the zero handling.
3. Run the log-writer and core tests and the duplication check.

Validation plan:

- The acceptance criteria above.

Artifact impact plan:

- AGENTS.md: none.
- Runtime project skills: none.
- Specs: none.
- End-user/operator docs: none.
- End-user/operator skills: none.
- SOW lifecycle: move to done when complete.
- SOW-status.md: updated whenever this SOW changes state.

Open-source reference evidence:

- None needed.

Open decisions:

- The API shape above, decided by the user at activation. Candidate shapes:
  1. A parameter on the core normalizer (`normalize_journal_max_file_size`)
     that selects the derived behavior at 0.
  2. A separate core function for the derived behavior at 0, leaving the
     core normalizer unchanged.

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

- A failing test or audit stops the work; the failure and its fix are
  recorded in the Execution Log.

## Execution Log

### 2026-12-02

- Created from the SOW-0156 regression.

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
