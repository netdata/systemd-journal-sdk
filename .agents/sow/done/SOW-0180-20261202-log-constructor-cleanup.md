# SOW-0180 - Release journal writer resources on failed construction

## Status

Status: completed

Sub-state: Validated SDK forward-port on the canonical `master` base with matching Go and Rust regression coverage.

## Requirements

### Purpose

Release the resources of a partially constructed directory writer before returning a startup error in both SDKs.

### User Request

The user approved porting the Go constructor fix and regression onto current SDK `master`, validating the equivalent Rust startup paths, and opening an SDK PR. Netdata PR #25137 keeps its verified v0.10.0-based SDK pin.

### Assistant Understanding

The Go backport fixed ownership after either eager creation or recovery of an active file. SDK `master` still has the same Go constructor path. The equivalent Rust path stores ownership in the local `Log`; verify cleanup on returned errors through the public constructor and fix Rust if it exhibits the same resource leak.

### Acceptance Criteria

1. On SDK `master`, failed eager startup and startup with an existing active journal release acquired process resources before returning the original retention failure. Startup retries work and preserve readable history.
2. Exercise this resource guarantee on Linux for both Go and Rust. Rust production changes depend on reproduced behavior.
3. Open an SDK PR against `master`. Keep the prior v0.10.0 backport branch and Netdata pin available for their existing consumers.

## Analysis

The backport at `11e4fbafd59d23e16fb753ccce6002960394c99c` corrected Go `NewLog` after a legacy retention error left its file descriptor and arena mapping alive. Its `log.go`, writer, and retention control flow match `master`. Rust owns the equivalent `ActiveFile` through `Log` and `JournalFile<MmapMut>` during constructor errors. SOW-0025 covers successful retention on open. The failed-constructor resource guarantee is a separate defect from that original success contract. The reader and runtime-purity SOWs, and the planned v0.11.0 release and Netdata adoption SOWs, have separate scope.

## Pre-Implementation Gate

Status: ready

Problem / root-cause model: Go returns a nil `Log` after acquiring a writer and before handing ownership to the caller. The shared constructor boundary must clean up the writer it still holds.

Evidence reviewed: The current SDK default head, the v0.10.0 backport and its failed-open fixture, both directory-writer constructors, Linux mmap ownership, the nearby retention tests, and the open SDK PRs.

Affected contracts and surfaces: Legacy eager and recovered directory construction, root-mode fatal startup errors, archive compatibility, Go `NewLog` and Rust `Log::new_with_hooks`.

Existing patterns to reuse: Go `Writer.release`, the v0.10.0 Linux regression, Rust ownership via `Log` and `ActiveFile`, the artifact-sizing hook, and existing synthetic test fixtures.

Risk and blast radius: The core change is failed startup cleanup. It preserves successful construction, writer layout, retention policy, and the existing error kind.

Sensitive data handling plan:

- Use generated identities and synthetic events. Durable records omit live journal data, credentials, and workstation paths.

Implementation plan: Confirm the Go regression fails on `master`. Port the narrow Go fix, harden parity coverage with the same class of Rust startup failure, and update the resource ownership guarantee in the SDK spec and Go API reference.

Validation plan: Check file descriptors and mappings during the injected failure and after constructor return, retry and read the generated files, run both writer suites plus Go vet and stock journalctl, review the complete diff, and verify the SDK PR base and head.

Artifact impact plan: Update the SDK API reference, product spec and SOW indexes. Use existing runtime and release guidance. Keep the Go module version and Netdata dependency pin outside this change.

Open-source reference evidence: `netdata/systemd-journal-sdk @ 83eabc588bf10ac21a71a3004f8c335ee595ce9f` and `@ 11e4fbafd59d23e16fb753ccce6002960394c99c`, `go/journal` and `rust/src/crates/journal-log-writer`. Netdata PR #25137 documents the existing backport consumer.

Open decisions: Forward-port and SDK PR approved. Rust implementation scope is determined by the verified constructor behavior.

## Implications And Decisions

1. Use a separate SDK topic branch off current `master` for the upstream fix. The backport remains on its existing branch for the Netdata pin.
2. Require the same resource cleanup guarantee in both public constructors. Preserve the idiomatic resource owner in each implementation.

## Plan

1. Establish the baseline Go failure and port the Go test and fix.
2. Exercise the equivalent Rust startup failure and confirm retry and interoperability.
3. Complete whole-deliverable review and open the SDK PR.

## Implementation And Review Plan

Implementation: SDK Go constructor and regression, Rust parity coverage, and the ownership documentation.

Reviewers: Whole-deliverable self-review per SDK instructions.

Failure handling: Compare failures with the exact base and resolve any blocker attributable to the port before publication.

## Execution Log

### 2026-12-02

- Verified the canonical `master` SHA and opened a separate local topic branch for the forward-port.

- The Go integration test reproduced the leak on the exact `master` base before the fix. Ported the validated Go constructor and test without source differences from the backport. Verified the equivalent Rust startup error and added a Rust regression.

## Validation

Acceptance criteria evidence:

- Before the port, the Go test returned the original retention failure with one descriptor and one mapping still present. After the port, the eager and recovered-active cases each return the error and release their live writer resources synchronously. A retry succeeds and the seed archive bytes match.
- The Rust `Log::new_with_hooks` regression injects the same failure after a writer is mapped and holds a descriptor in both modes. The error observation, zero remaining resources, retained archive, and successful retry pass on the existing Rust implementation. `Log` owns `ActiveFile`, `JournalFile<MmapMut>` and the window manager with its file handle. They are dropped on the constructor's early-return path. Rust runtime code has no ownership defect to repair in this scope.

Tests or equivalent validation:

- Linux ARM64 Go 1.26.2 `go test ./...`, focused race coverage for failed open and both retention scopes, and `go vet ./...` passed. The CLI test environment included PCRE2 and the `en_US.UTF-8` locale. The macOS Go retention suite passed.
- The Rust 1.91.1 directory-writer suite passed unprivileged (107 tests), including the focused rerun after final edits. `gofmt`, `rustfmt --check`, and `git diff --check` passed.
- Stock systemd 261.3 passed the Go unsealed compatibility suite and both new failed-open and retry regressions. Go passed eight consecutive regression runs. Seven sealed-file stock checks rejected fixtures with `Operation not supported` on both the exact base and forward-port. They use low-level sealing APIs outside the repaired path and are a limitation of this stock verification run.

Real-use evidence:

- Tests used real Linux journal descriptors and mappings and verified generated files with `journalctl --verify --file`. Both languages preserve the seed archive bytes across failed startup and successfully append after recovery.

Reviewer findings:

- Whole-deliverable self-review traced successful startup, constructor errors before writer acquisition, legacy startup errors after acquisition, and root fatal retention errors. The shared Go cleanup releases only the still-owned writer, preserves the original error, and combines any release error. Successful constructor paths, published writer shutdown, and persisted file layout retain their existing code paths.
- Existing GitHub scanning shows no open findings on the changed constructor path. The current base passed Go, Rust, and Codacy analysis. Hosted checks on the new PR are separate from the local validation.

Same-failure scan:

- Lower-level Go creation and append-open own cleanup until they return a writer. Active-file archive paths clear already released objects. Rust scope ownership closes file handles and mmap windows on error and is explicitly covered by the new regression.

Sensitive data gate:

- All regression files use generated identifiers and synthetic messages. The staged diff and SOW contain no live journal data, credentials, or personal data.

Artifact maintenance gate:

- The Go API reference and shared product spec document the ownership guarantee. Project instructions and existing runtime and operator skills stay applicable. Both SOW indexes reflect closure.

Specs update: `product-scope.md` records failed-construction resource cleanup for Go and Rust.

Project skills update: Existing journal compatibility and SOW guidance apply.

End-user/operator docs update: `go/API.md` documents the cleanup guarantee.

End-user/operator skills update: Existing usage applies.

Lessons: Exercise constructor failures after acquiring a real writer, then observe synchronous process-level cleanup and verify a retry in both SDKs.

Follow-up mapping: The default-branch integration uses this changeset's SDK PR. The existing Netdata pin stays on the validated backport while SDK release work remains tracked by SOW-0163.

## Outcome

Go releases the writer on failed construction, and tests verify matching resource cleanup in Rust. Both languages preserve readable journal history through retry.

## Lessons Extracted

The shared spec and paired regressions record the ownership guarantee.

## Followup

Netdata PR #25137 keeps its published v0.10.0 backport pin. SDK release work remains tracked by SOW-0163.

## Regression Log

The initial failed-open leak was discovered during Netdata integration and reproduced before the v0.10.0 backport and again on SDK `master`.
