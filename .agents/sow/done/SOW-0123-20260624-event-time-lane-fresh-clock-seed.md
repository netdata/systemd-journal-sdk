# SOW-0123 - Event-time lane: caller-seedable fresh-journal realtime clock

## Status

Status: completed

Sub-state: implemented and validated in Rust and Go on 2026-11-01, following the reviewed plan.

Python/Node were retired in SOW-0116, so only Rust + Go are in scope. The consumer is the Netdata
netflow plugin's cloud VPC flow-log "vpc ingestion" event-time lane, specified in the Netdata repo
SOW `.agents/sow/active/SOW-20260624-netflow-vpc-flow-logs.md` (Decision #4). This SDK change is the
prerequisite that unblocks that lane.

## Requirements

### Purpose

Let the high-level directory journal writers expose a caller-chosen **fresh-chain realtime floor** so
a consumer that writes entries whose **event time is in the past** (and in non-decreasing event-time
order) gets those event times onto the journal `__REALTIME_TIMESTAMP` axis instead of having them
clamped forward to an ingestion-time floor.

This unblocks **event-time-ordered journals**: the Netdata netflow VPC flow-log lane writes cloud
flow records (which arrive minutes late, out of order) into a per-source reorder buffer, sorts them
by event time, and flushes them in order. It needs the journal's realtime axis to equal event time so
the existing realtime query serves event-time queries unchanged.

Rust has the functional fresh-lazy gap. Go already behaves like seed `0` for caller-supplied
fresh-lazy event-time writes, but it lacks an explicit parity knob, tests, and documentation for the
same public contract.

### User Request

The user asked for this SOW so another agent can implement the fresh-chain realtime-clock seed. The
user then asked the project manager to perform an independent gap analysis and implementation plan,
and to have `glm`, `minimax`, `kimi`, `mimo`, `deepseek`, and `qwen` verify both.

### Assistant Understanding

Facts verified against this repository at `944fe5c6662a`:

- Rust `RealtimeClock::new()` seeds `max_seen` from wall-clock `Microseconds::now()`:
  `rust/src/crates/journal-common/src/time.rs:255-259`.
- Rust already has the exact primitive needed for an explicit seed:
  `RealtimeClock::with_initial(initial)` at
  `rust/src/crates/journal-common/src/time.rs:261-268`.
- Rust `RealtimeClock::observe(candidate)` adopts only values strictly greater than the previous
  maximum; otherwise it returns `max_seen + 1`:
  `rust/src/crates/journal-common/src/time.rs:287-300`.
- Rust high-level startup seeds from an existing chain tail when present, else uses
  `RealtimeClock::new()`:
  `rust/src/crates/journal-log-writer/src/log/startup.rs:320-328`. The call site is
  `rust/src/crates/journal-log-writer/src/log/startup.rs:396-405`.
- Rust append honors caller-supplied `entry_realtime_usec`, but still routes it through
  `self.clock.observe(...)`:
  `rust/src/crates/journal-log-writer/src/log/mod.rs:200-207`.
- Rust `Config` is the public high-level writer configuration surface:
  `rust/src/crates/journal-log-writer/src/log/config.rs:107-167`.
- Go high-level `Log` carries `lastRealtime` as an in-memory clamp floor:
  `go/journal/log.go:192-211`.
- Go reopens an existing chain by copying tail realtime into `lastRealtime`:
  `go/journal/log.go:367-380`.
- Go fresh-lazy startup does not initialize `lastRealtime` to wall-clock time; it remains the zero
  value when no tail exists:
  `go/journal/log.go:236-268` and `go/journal/log.go:367-380`.
- Go append preserves a caller-supplied non-zero `RealtimeUsec` or explicitly set zero
  `RealtimeUsecSet`, fills wall-clock time only when the caller omitted realtime, and clamps only
  when the chosen realtime is `<= lastRealtime`:
  `go/journal/log.go:832-839`.
- Go direct-file writer fills wall-clock realtime only when direct writer callers omit
  `EntryOptions.RealtimeUsec`:
  `go/journal/writer.go:444-448`. This SOW targets high-level directory writers, not that low-level
  direct-file omission behavior.
- Rust eager-open creates an active file before any entry exists by peeking an empty timestamp
  override:
  `rust/src/crates/journal-log-writer/src/log/mod.rs:281-284`. The peek uses wall-clock time when no
  entry realtime override exists:
  `rust/src/crates/journal-log-writer/src/log/mod.rs:88-98`.
- Go eager-open similarly calls `entryOptionsForAppend(EntryOptions{})` and `ensureWriter(...)`
  before any entry exists:
  `go/journal/log.go:264-266`. Non-strict active file naming uses entry realtime, falling back to
  wall-clock time when that value is zero:
  `go/journal/log.go:715-733`.

Open-source reference evidence:

- `systemd/systemd @ 926bf653591e`
- `src/libsystemd/sd-journal/journal-file.c:2533-2568`: `journal_file_append_entry()` accepts an
  explicit `dual_timestamp`; it calls `dual_timestamp_now()` only when no timestamp is supplied.
- `src/libsystemd/sd-journal/journal-file.c:2338-2365`: strict-order mode rejects backward realtime
  within the file.
- `src/basic/time-util.c:76-83`: `dual_timestamp_now()` uses current realtime and monotonic clocks.

Diagnosis:

- Rust has the functional gap. A fresh lazy Rust directory writer starts `RealtimeClock.max_seen` at
  wall-clock `now()`. Event-time entries from the past are therefore clamped to `now + k usec`, even
  when the caller supplies valid non-decreasing event timestamps.
- Go does not have the same fresh-lazy functional gap for normal event-time writes. With no existing
  tail, `lastRealtime == 0`, so a caller-supplied Unix microsecond event timestamp greater than zero
  is adopted. The previous wording that Go had the same root cause was incorrect.
- Go still needs an explicit API parity contract because this project promises Rust/Go behavior
  parity for high-level writers. Without a public seed knob and tests, Go cannot express a non-zero
  fresh floor and has no durable contract matching Rust's new behavior.
- Eager-open is a separate caveat. If the writer creates the active file before the first event, the
  writer cannot infer that future event's realtime. Consumers that require active chain filenames to
  include the first event-time floor must use lazy open. Renaming the active file on first append is
  out of scope because it affects live-reader path stability.
- The strict `>` monotonic clamp remains correct and in scope to document, not change. Equal event
  timestamps still become `last + 1 usec`; out-of-order timestamps still clamp forward.

### Acceptance Criteria

- AC1 (Rust fresh seed works): a **fresh lazy Rust** directory journal opened with seed `0`, then fed
  entries whose `entry_realtime_usec` values are in the past and strictly increasing, writes those
  values verbatim to `__REALTIME_TIMESTAMP` instead of clamping to wall-clock `now()`.
- AC2 (Rust default unchanged): with the knob unset, a fresh Rust writer still uses the existing
  wall-clock `RealtimeClock::new()` behavior. Existing Rust writer tests remain green, and a focused
  test proves the default path still clamps a past event-time value forward.
- AC3 (restart tail wins): Rust and Go writers with an existing valid non-zero chain tail use the
  tail realtime as the clamp floor regardless of the configured fresh seed. Reopen tests prove a
  lower configured seed cannot move the axis backward.
- AC4 (monotonicity preserved): Rust and Go still clamp duplicate or out-of-order caller timestamps to
  `last + 1 usec`. Tests document this as intended behavior, not a defect.
- AC5 (public API exposure): the high-level Rust `journal_log_writer::Config` and Go
  `journal.LogConfig` expose an optional fresh-chain realtime seed. Rust keeps `Config::new(...)`
  source-compatible; Go's nil/zero-value config keeps existing behavior.
- AC6 (Go parity contract): Go implements the same optional public seed contract and tests. Go's
  explicit seed `0` test records current fresh-lazy behavior and proves explicit zero is equivalent
  to the nil/unset path for positive caller-supplied event realtime; a non-zero seed test proves Go
  can now express a configured fresh floor and clamps a lower first event.
- AC7 (scope boundaries and open mode): low-level direct-file writers are unchanged except for
  tests/docs if needed to prove they are out of scope. Lazy open with an explicit first event realtime
  uses the first event realtime for the non-strict active filename. Eager open still creates the
  active file before the first event exists, so consumers that need active chain filenames to reflect
  event time must use lazy open.
- AC8 (invalid maximum seed rejected): Rust rejects `u64::MAX` and Go rejects `math.MaxUint64` as
  configured fresh seeds because no strictly greater realtime can be produced from that floor without
  saturation or overflow. Tests cover the validation error.

## Analysis

Sources checked: `rust/src/crates/journal-common/src/time.rs`,
`rust/src/crates/journal-log-writer/src/log/{startup.rs,config.rs,mod.rs}`,
`go/journal/log.go`, `go/journal/writer.go`, docs/API examples, and upstream
`systemd/systemd @ 926bf653591e`. Current state and evidence are in the
Pre-Implementation Gate. Risk is in Risk and blast radius.

## Pre-Implementation Gate

### Problem / root-cause model

- Rust high-level directory writer realtime is strictly non-decreasing through
  `RealtimeClock::observe`. For event-time consumers, the initial `max_seen` value determines whether
  past-dated event times are adopted or clamped.
- Rust fresh lazy startup currently seeds `max_seen = now()`. Past-dated event times are then all
  `< now`, so `observe(event_time)` returns `now + k usec`; the axis carries ingestion order rather
  than event time.
- Go fresh lazy startup currently leaves `lastRealtime == 0` when no chain tail exists, so Go already
  adopts normal positive Unix microsecond event timestamps in that case. The Go work is parity API,
  explicit tests, and non-zero seed support.
- The minimal Rust fix is to let the consumer seed the fresh clock at or below its first event time.
  Seed `0` is sufficient for Unix microsecond event timestamps and self-bootstraps the first
  `observe(event_time)`.

### Evidence reviewed

See the file:line references in Assistant Understanding. Evidence covers Rust, Go, and upstream
systemd behavior.

### Affected contracts and surfaces

- Rust `journal_log_writer::Config` (`rust/src/crates/journal-log-writer/src/log/config.rs:107-167`).
- Rust `initial_log_clock` (`rust/src/crates/journal-log-writer/src/log/startup.rs:320-328`).
- Rust high-level append timestamp path
  (`rust/src/crates/journal-log-writer/src/log/mod.rs:200-207`).
- Go `journal.LogConfig` (`go/journal/log.go:172-187`).
- Go high-level chain startup and append clamp path (`go/journal/log.go:236-268`,
  `go/journal/log.go:367-380`, `go/journal/log.go:832-839`).
- Docs and examples for Rust and Go high-level writer APIs.
- Tests under `rust/src/crates/journal-log-writer/` and `go/journal/`.

### Clean-end-state target

- Rust and Go high-level directory writers expose a documented optional "fresh-chain realtime seed"
  with equivalent semantics.
- Rust default remains unchanged: unset seed means fresh chains still use wall-clock `now()`.
- Go default remains unchanged: unset seed means fresh lazy chains keep current `lastRealtime == 0`
  behavior for caller-supplied realtime, and omitted realtime still uses wall-clock `now()`.
- Existing tail state wins over the fresh seed in both languages.
- No change to readers, query behavior, low-level direct-file writers, monotonic timestamp policy,
  duplicate/out-of-order timestamp clamping, compression, file format, or chain scanning.
- Netdata-side consumer wiring is tracked in the Netdata SOW and is out of scope here.
- Eager-open cannot infer first event time. This SOW records that lazy open is required for event-time
  active filename floors; it does not add active-file rename-on-first-append behavior.

### Existing patterns to reuse

- Reuse Rust `RealtimeClock::with_initial(...)` for the new seed.
- Preserve Rust `Config::new(...)` as the stable construction path and add a builder method matching
  existing `with_*` methods in `log/config.rs`.
- In Go, add a pointer field to `LogConfig` to distinguish "unset" from an explicit seed `0`, matching
  the pointer-field optionality convention used inside `RotationPolicy`, `RetentionPolicy`, and
  `Options` fields such as `MaxFileSize *uint64`, `MaxAge *time.Duration`, and
  `LivePublishEveryEntries *uint64`.
- Preserve the existing chain-tail resume paths before applying any fresh-only seed.

### Risk and blast radius

- **Low-to-medium / additive.** Runtime behavior changes only when callers set the new seed.
- **Rust source compatibility risk:** adding a public field can break downstream struct literals.
  Mitigation: do not change `Config::new(...)`; initialize the field there; provide a builder method;
  update in-repo struct literals if any exist.
- **Go source compatibility risk:** adding a field to `LogConfig` is compatible for keyed literals but
  can break unkeyed composite literals. In-repo uses appear keyed; implementation must grep and record.
- **Semantic risk:** eager-open cannot use first event time because the first event is not available
  yet. Mitigation: document lazy open as the required mode for event-time chain filenames.
- **False-positive scope risk:** Go direct writer has a wall-clock default for omitted realtime, but
  that is not the high-level fresh-chain clamp problem. Do not expand this SOW to low-level direct
  writer API changes without new evidence.
- **Maximum seed risk:** a maximum-value seed cannot produce `last + 1 usec` safely. Rust would
  saturate and Go would risk unsigned wrap if the clamp path advanced from `MaxUint64`. Reject this
  seed value during config validation in both languages.

### Sensitive data handling plan

Public technical content only; no secrets/credentials/customer data. Placeholders if any examples are
added.

### Implementation plan

1. Rust API: add `pub fresh_realtime_seed_usec: Option<u64>` to
   `journal_log_writer::Config`, initialize it to `None` in `Config::new(...)`, and add
   `with_fresh_realtime_seed_usec(seed: u64) -> Self`. Add maximum-seed validation to
   `validate_config` in `rust/src/crates/journal-log-writer/src/log/helpers.rs`.
2. Rust startup: change `initial_log_clock` to receive `&Config`. Existing tail realtime remains
   first priority. If no tail exists and `config.fresh_realtime_seed_usec` is `Some(seed)`, return
   `RealtimeClock::with_initial(Microseconds::new(seed))`; otherwise keep `RealtimeClock::new()`.
3. Rust tests:
   - seed `0` fresh lazy writer adopts strictly increasing past event times verbatim;
   - unset seed fresh lazy writer still clamps a past event-time value forward;
   - non-zero seed `X` adopts caller realtime `Y > X` verbatim;
   - non-zero seed `X` clamps caller realtime `Y <= X` to `X + 1`;
   - existing tail wins over configured seed after reopen;
   - duplicate and out-of-order timestamps still clamp to `last + 1 usec`;
   - `u64::MAX` fresh seed is rejected by config validation before append;
   - seed `0` does not interfere with wall-clock default behavior when caller realtime is omitted.
4. Go API: add `FreshRealtimeSeedUsec *uint64` to high-level `LogConfig`. Add a small helper only if
   it matches local style and improves call-site clarity; otherwise tests can take an address of a
   local `uint64`. Validate that `*FreshRealtimeSeedUsec != math.MaxUint64` in
   `validateNewLogConfig` in `go/journal/log.go`.
5. Go startup: after constructing `l` in `NewLog` and before calling `openExistingChain`, if
   `FreshRealtimeSeedUsec != nil`, initialize `l.lastRealtime = *FreshRealtimeSeedUsec`.
   `applyChainTailState` must continue to overwrite `l.lastRealtime` with the existing tail when a
   tail exists; when no tail exists, its early return preserves the configured fresh seed for lazy
   append and eager-open floor behavior.
6. Go tests:
   - explicit seed `0` fresh lazy writer records current adoption of positive event times and matches
     the nil/unset path;
   - non-zero seed `X` adopts caller realtime `Y > X` verbatim;
   - non-zero seed clamps a lower first event to `seed + 1`;
   - existing tail wins over configured seed after reopen;
   - duplicate and out-of-order timestamps still clamp to `last + 1 usec`;
   - `math.MaxUint64` fresh seed is rejected by config validation before append;
   - seed `0` does not interfere with wall-clock default behavior when caller realtime is omitted.
7. Docs/specs: update `.agents/sow/specs/product-scope.md`, `docs/Rust-API.md`,
   `docs/Go-API.md`, and `docs/Options-Reference.md` with the fresh-chain seed contract, default
   behavior, restart precedence, duplicate/out-of-order behavior, validation of maximum seed values,
   omitted-realtime behavior, and eager-open caveat. Omitted realtime still chooses wall-clock first;
   the seed is a floor, not a replacement timestamp.
8. Reference search: grep and record construction sites for `Config::new(`, `Config {`,
   `LogConfig{`, `LogConfig {`, and `NewLog(`. Update only sites affected by source compatibility or
   docs/tests.

### Validation plan

- Rust focused tests for AC1-AC4.
- Go focused tests for AC3, AC4, and AC6.
- Invalid maximum-seed validation tests in Rust and Go.
- Existing Rust writer suite.
- Existing Go `go test ./...` or the narrowest documented equivalent if full Go suite is not viable.
- Search for shared conformance and cross-language interoperability tests that exercise fresh-journal
  timestamp behavior; update them or record evidence-backed reason none are affected.
- Search `tests/` and `fixtures/` for explicit fresh-journal realtime writes and read-back assertions;
  update or rerun affected tests and record evidence.
- Same-failure search over construction sites and timestamp clamp paths.
- Preserve the completed external read-only verification of the gap and implementation plan recorded
  below.

### Artifact impact plan

- Specs: update `.agents/sow/specs/product-scope.md`.
- End-user/operator docs: update `docs/Rust-API.md`, `docs/Go-API.md`, and
  `docs/Options-Reference.md` where the high-level directory writer configuration and caller
  realtime behavior are described.
- Project skills: no workflow change expected; confirm at close.
- AGENTS.md: no workflow change expected; confirm at close.
- SOW status summary: update `.agents/sow/SOW-status.md` when SOW state changes.

### Open decisions

- None requiring user input before implementation. The project-manager recommendation is the
  long-term-best API shape in this SOW: Rust optional field plus builder without changing
  `Config::new(...)`; Go pointer field to preserve unset-vs-explicit-zero semantics.

## Implications And Decisions

- **Chosen approach: high-level config seed floor, reusing Rust `with_initial`.** Rationale: smallest
  Rust behavioral fix, no `RealtimeClock` state-model change, self-bootstrapping for seed `0`, and
  default behavior untouched.
- **Go parity approach: explicit optional `LogConfig` seed.** Rationale: Go fresh lazy already adopts
  normal event-time values from zero, but a public optional seed gives Rust/Go the same documented
  contract and lets callers choose a non-zero floor.
- **Eager-open decision: document, do not rename.** Rationale: the first event timestamp is unknown at
  eager-open time; renaming an active file on first append would affect live-reader path stability and
  is outside this SOW.
- **Maximum seed decision: reject.** Rationale: a maximum seed cannot advance to `last + 1 usec`;
  rejecting it during config validation preserves the strict monotonic contract and avoids Go unsigned
  wrap.
- Alternative considered: an explicit "adopt-first observed timestamp" mode on `RealtimeClock`
  (start `max_seen` unset; first `observe` adopts). More invasive (changes `RealtimeClock`'s state
  model) for no functional gain over seeding to `0`. Rejected unless implementation finds a concrete
  reason the `0` floor is unsafe.

## Plan

1. Preserve the completed read-only reviewer verification of this diagnosis and plan.
2. Apply reviewer corrections to this SOW before implementation if they find a real gap.
3. Implement Rust high-level seed API/startup behavior and tests.
4. Implement Go high-level parity seed API/startup behavior and tests.
5. Update specs and docs.
6. Run validation and same-failure searches. Recommend whole-SOW external review after local
   validation; when authorized, follow the system-wide `external-reviewers` skill.
7. Close the SOW only after validation, reviewer disposition, artifact gates, and status/directory
   consistency are recorded.

## Implementation And Review Plan

Implementation:

- The project manager implements this SOW after activation and completion of its pre-implementation
  gate. This SOW is self-contained on the SDK side; consumer wiring lives in the Netdata repository
  SOW.

Reviewers:

- Historical plan-review evidence is recorded below. Review of the future implementation change set
  requires authorization in the conversation where this SOW is activated; when authorized, follow
  the system-wide `external-reviewers` skill.

## Execution Log

### 2026-06-24

- SOW drafted from the Netdata netflow VPC SOW reconciliation. Root cause (fresh-journal clock seeds
  to `now()`, clamping past-dated event-time writes) verified in `journal-log-writer/src/log/startup.rs`
  and `journal-common/src/time.rs`. Fix scoped to a default-off `Config` seed reusing `with_initial`.
- Project-manager analysis refreshed before implementation. Correction recorded: Rust has the
  fresh-lazy functional gap; Go already adopts positive caller-supplied event realtime on fresh lazy
  chains because `lastRealtime` starts at zero, but still needs explicit parity API/tests/docs and
  non-zero fresh-floor support.
- External read-only reviewer pool completed. Durable disposition is recorded below; local full logs
  are under `.local/sow0123-reviews/`.

## Reviewer Verification - 2026-06-24

Reviewer pool: `glm`, `minimax`, `kimi`, `mimo`, `deepseek`, and `qwen`, run read-only against this
SOW and the cited Rust/Go code.

- `glm`: approved the Rust gap, Go correction, API plan, source compatibility, and eager-open caveat.
  Findings M1-M5 were wording/test-plan refinements and are incorporated.
- `minimax`: first run completed without a final verdict; rerun completed with `PROCEED TO
  IMPLEMENTATION` recommendation after small clarifications. Clarifications A-E are incorporated:
  exact validation sites, eager/lazy wording, seed-floor tests, and conformance/fixture search.
- `kimi`: approved the diagnosis and plan; suggested documenting maximum-seed behavior and pinning
  the spec file. Incorporated as maximum-seed validation and `.agents/sow/specs/product-scope.md`.
- `mimo`: approved the diagnosis and plan with no required corrections.
- `deepseek`: approved with refinements for conformance/interop validation and explicit Rust
  `&Config` startup plumbing. Incorporated.
- `qwen`: approved after one clarification for Go seed placement where tail state is preserved.
  Incorporated by applying the seed before `openExistingChain`, letting `applyChainTailState` override
  it when a tail exists.

Consensus: all usable reviewer verdicts confirmed the Rust fresh-lazy gap, confirmed Go fresh-lazy
already adopts positive caller-supplied realtime from zero, found no security issues, and judged the
plan source-compatible after the refinements above.

### 2026-11-01 - Implementation

Activated after SOW-0071 under the user's autonomous-run instruction. The plan above was
implemented without deviation:

- Rust: `Config::fresh_realtime_seed_usec: Option<u64>` (default `None` in `Config::new`),
  `Config::with_fresh_realtime_seed_usec`, `u64::MAX` rejected in `validate_config`, and
  `initial_log_clock(&chain, &config)` (tail first, then the seed, then `RealtimeClock::new()`).
- Go: `LogConfig.FreshRealtimeSeedUsec *uint64`, the `FreshRealtimeSeed(uint64)` pointer helper
  (the same pattern as `PublishEveryEntries` and `SyncOnArchive`), `math.MaxUint64` rejected in
  `validateNewLogConfig`, and the seed applied to `lastRealtime` before `openExistingChain`, so
  `applyChainTailState` overwrites it when a tail exists. `attachOpenedWriter` runs only for
  non-empty active files, so an empty reopened file cannot reset the seed.
- Agent-chosen details (pending user review in the PR): the Go helper name `FreshRealtimeSeed`;
  the Rust field and builder names follow the reviewed plan.

Construction-site search: no `journal_log_writer::Config { ... }` struct literal exists in the
repository (all sites use `Config::new`); in-repo Go `LogConfig` literals are keyed. The public
`systemd-journal-sdk` crate re-exports `journal_log_writer::Config`, so the option reaches it.

## Validation

Acceptance criteria:

- AC1: Rust `fresh_seed_zero_keeps_past_event_times` (past, increasing realtime kept verbatim).
- AC2: Rust `fresh_default_clamps_past_event_time_to_wall_clock`; the existing suite stays green.
- AC3: Rust `existing_tail_wins_over_fresh_seed`, Go `TestLogExistingTailWinsOverFreshSeed`.
- AC4: Rust `fresh_seed_keeps_duplicate_and_out_of_order_clamping`, Go
  `TestLogFreshSeedKeepsDuplicateAndOutOfOrderClamping`.
- AC5/AC6: the new public options in both languages; Go
  `TestLogFreshSeedZeroMatchesUnsetForPastEventTimes` (explicit zero equals unset) and
  `TestLogFreshSeedIsAFloor` (non-zero floor clamps a lower first event to seed `+ 1`); Rust
  `fresh_seed_is_a_floor`. Omitted realtime still uses the wall clock with seed `0` in both
  (`fresh_seed_zero_keeps_wall_clock_for_omitted_realtime`,
  `TestLogFreshSeedZeroKeepsWallClockForOmittedRealtime`).
- AC7: low-level direct-file writers are unchanged; the lazy-open requirement for event-time
  filenames is documented.
- AC8: Rust `fresh_seed_outside_systemd_realtime_range_is_rejected`, Go
  `TestLogFreshSeedOutsideSystemdRealtimeRangeIsRejected`. PR review tightened the bound from
  the maximum `u64` to `2^55 - 1`: systemd accepts realtime only in `(0, 2^55)`
  (`systemd/systemd @ c0a5a2516d28 src/libsystemd/sd-journal/journal-file.h:164`), and a seed
  just below the `u64` limit let a later clamp wrap (Go) or saturate (Rust). Writers that accept
  caller realtime at or above `2^55` are a separate gap, tracked in SOW-0156.

Tests: Rust `cargo test --workspace` (45 suites, 0 failures); Go `CGO_ENABLED=0 go test ./...`;
`python3 tests/docs/check_wiki_docs.py` and `tests/docs/verify_examples.py` pass; `gofmt`,
`rustfmt` and `git diff --check` are clean; clippy on the log-writer crate shows only the
pre-existing `rotate` argument-count warning. The new tests read realtime from journal headers
and do not need host journalctl.

Interoperability: no shared conformance or interoperability test writes fresh-chain past
realtime through the high-level writers (search of `tests/`), and the default paths are
unchanged, so none needed updating.

Self-review: behavior changes only when the option is set; the seed never overrides a chain tail;
the maximum seed cannot overflow `+ 1`; omitted realtime keeps the wall clock. Same-failure
search: both languages' clamp paths (`RealtimeClock::observe`/`now`, Go `entryOptionsForAppend`)
and all `lastRealtime` assignments were checked. One finding: with the option unset, fresh Rust
chains clamp past realtime and fresh Go chains keep it. That default difference predates this
SOW, which keeps both defaults unchanged by plan; it is documented and tracked as SOW-0165 for a
user decision.

Sensitive data: synthetic timestamps and identities only.

Artifacts: spec `product-scope.md` (realtime floor sources), `docs/Rust-API.md`,
`docs/Go-API.md`, `docs/Options-Reference.md`. `AGENTS.md` and project skills need no change: no
workflow rule changed.

## Outcome

Completed. Event-time writers in both languages can set a fresh-chain realtime floor (seed `0`
keeps past, increasing event times verbatim); defaults and restart behavior are unchanged.

## Lessons Extracted

- A shared option can still leave different defaults behind; check unset behavior in both
  languages, not only the new knob.

## Followup

- Netdata netflow VPC event-time lane wiring stays in the Netdata repository SOW
  (SOW-20260624-netflow-vpc-flow-logs); it needs no further SDK work.
- SOW-0165: decide one fresh-chain default for both languages.

## Regression Log

- 2026-12-02: an empty eager tail file overrode the fresh realtime seed in Go
  (PR #16 review); fixed. See `## Regression - 2026-12-02`.
- 2026-12-04: chain startup took clocks from an empty file that carries the
  copied tail seqnum (PR #16 and #30 follow-ups); fixed in SOW-0184. See
  `## Regression - 2026-12-04`.

## Regression - 2026-12-02

### What Broke

PR #16 review: with a fresh realtime seed, an eager `NewLog` closed without
appending leaves a zero-entry file. On the next open, Go took that file's tail
realtime (0) as the clock floor, so an event below the seed was stored as
given. Rust already ignores a zero tail (`chain.rs` `tail_realtime`,
`startup.rs` `initial_log_clock`) and stores seed+1. That broke the seed
contract in `go/journal/log.go` and the product spec, and Go/Rust parity.

### Why Validation Missed It

The seed tests covered fresh directories and chains whose tail has entries,
but not an empty tail file left by eager open.

### Fix

`go/journal/log.go`: `applyChainTailState` and `attachOpenedWriter` take the
tail realtime only when it is non-zero, matching Rust.

### Validation

- Go `TestFreshSeedSurvivesEmptyEagerFile`
  (`go/journal/log_fresh_seed_empty_tail_test.go`, the review reproducer)
  fails without the fix and passes with it. Go seed and log tests pass.
- Rust `empty_eager_file_keeps_fresh_seed` locks in the existing Rust
  behavior; all 8 Rust fresh-seed tests pass.
- Same-failure search: the other Go assignments of `lastRealtime` run after
  an append or are guarded by `nEntries > 0`.
- Sensitive data: synthetic identities only.
- Artifacts: the spec already states the seed contract this restores. Specs,
  docs, skills and `AGENTS.md` need no change, and the status ledger is
  unchanged because the SOW stays completed.

### Integration With PR #30 - 2026-12-03

PR #30 (SOW-0181) moved the Go tail clock into `setTailClock` and the Rust
startup monotonic floor into `tail_boot_clock`. The stack merge keeps this
SOW's rule inside `setTailClock`: a zero tail realtime (no tail entry) never
replaces the fresh realtime seed. Rust `initial_log_clock` keeps the seed
fallback. `TestFreshSeedSurvivesEmptyEagerFile` and
`empty_eager_file_keeps_fresh_seed` pass on the merged code.

## Regression - 2026-12-04

### What Broke

Follow-up review found that chain startup elected the newest file by tail
seqnum and took its clocks even when it had no entries. systemd copies the
previous tail seqnum into a new, empty file whose clocks are zero, so Go (no
tie-break on equal seqnums) and Rust (when the empty file was newer) could
lose the realtime and boot-clock floor. The fresh-seed tests also did not
assert that the eager close leaves an empty file. The "tail" wording in this
SOW's Execution Log and Validation, `docs/Options-Reference.md`, the API
pages and `product-scope.md` did not say which file supplies it.

### Why Validation Missed It

The tests built chains with the writer, which never leaves an empty file
with a copied seqnum next to a populated one.

### Fix

Implemented in SOW-0184: sequence identity still counts every file; clocks
come from the newest file with entries, tie-broken by head realtime in both
languages (Go `scanChainState`, Rust `tail_state`). A zero or out-of-range
tail realtime in that file is no floor, and the seed (Rust: else wall-clock
time) applies; older files are not consulted, because the boot ID and
monotonic floor come from the same file (SOW-0184 decision 8A). The
Execution Log above is left as written; this note supersedes its "tail"
wording.

### Validation

Go `TestChainClockComesFromFileWithEntries` fails without the fix on both a
seqnum tie and a newer empty file; Rust `chain_clock_comes_from_file_with_entries`
fails without it on the newer empty file (Rust already tie-broke). Both fresh-seed
tests now assert the empty file. Log-writer suites pass.

- Same-failure scan: the only other chain-state scan per language is the
  sequence-identity scan, which must keep counting empty files; both
  languages read tail state through one helper each (Go `scanChainState`,
  Rust `tail_state_of`).
- Sensitive data: none.
- Artifacts: `docs/Go-API.md`, `docs/Rust-API.md`,
  `docs/Options-Reference.md` and `.agents/sow/specs/product-scope.md` state
  the clock source and the out-of-range rule; no skill or `AGENTS.md`
  change.

### Lifecycle

Reopened for this regression and completed again in the same change
(SOW-0184, PR #31); the fix shipped with it, so the SOW stays completed in
`done/`.
