# SOW Status

Last updated: 2026-12-03

This root file is a short convenience index. The canonical detailed SOW ledger
is `.agents/sow/SOW-status.md`; if summaries differ, the canonical ledger wins.

## Current

- `SOW-0045-20260528-go-reader-alignment-optimization.md` - reopened and paused
  for a separately reproduced healthy empty/EOF refresh positioning regression.
  Unique-triggered refresh shares the failure; related pre-existing directory
  seek/getter state and unfiltered time-probe error suppression are recorded.
  SDK-then-journalctl execution remains unchanged;
  no positioning implementation is mixed in.

- `SOW-0071-20260530-runtime-purity-and-optional-platform-services.md` -
  regression reopened and paused for static guard coverage. No SDK process
  launch is demonstrated; scanner changes remain unapproved and do not alter
  the active repair, SDK and journalctl sequence.

## Pending

- SOW-0161 - File Indexer Source Posting Membership: open source-analysis
  lead, not activated. Investigate inherited source-map target membership and
  captured-tail handling before selecting any behavior/performance change.
- SOW-0160 - Go XZ Reader Dictionary Allocation: open, not activated. Tracks
  unchanged decoder allocation measured during SOW-0108; no redesign is
  authorized and no dependency is added to the current execution chain.
- SOW-0156 - Fixed-Header Consistency Audit: separate follow-up agreed in
  PR #9. Define invariants, audit both SDKs, then implement/test missing rules.
  Not activated by the current array-count repair.
- SOW-0155 - Writer Tail Offset Representability: source-analysis lead from PR #9.
  Investigate regular writers' unchecked tail-offset narrowing; no implementation
  or public behavior decision is authorized.
- `SOW-0153-20261007-consumer-docs-release-clarity.md` - open. Tracks stale Go
  consumable-version prose and Rust writer-state method discoverability;
  documentation design and implementation remain unapproved.
- `SOW-0137-20260726-rust-writer-residual-array-open-performance.md` - open.
  Tracks measurement and design decisions for remaining canonical Rust writer
  global ENTRY-array and regular/fallback DATA array reopens.
- `SOW-0125-20260625-netdata-filter-operators-gap-analysis.md` - open, parked
  by user decision on 2026-06-25. Preserves string/numeric operator support
  matrix and semantic decisions; not executable until explicitly resumed.
- `SOW-0123-20260624-event-time-lane-fresh-clock-seed.md` - open. Fresh-journal
  event-time realtime-clock seed gap analysis and implementation plan are
  complete. External read-only reviewer verification returned ready-to-implement
  votes from glm, minimax, kimi, mimo, deepseek, and qwen; Rust/Go
  implementation remains pending.
- `SOW-0122-20260621-journalctl-performance-followups.md` - open. Tracks
  non-blocking SOW-0121 broader performance follow-up for
  `--list-invocations`, portable `--follow` scalability, and large-fixture
  performance evidence. It does not replace the mandatory no-regression gates
  in the requested SDK and journalctl workstreams.
- `SOW-0066-20260530-v1-release-and-registry-publication.md` - open. Publish the final stable Rust/Go `v1.0.0` SDK with Rust registry publication where applicable, Go module tags, and clean consumer install validation after compatibility, portability, real-corpus validation, parity closure, and release checks pass.
- `SOW-0048-20260528-netdata-otel-writer-sdk-integration.md` - open. Integrate the SDK compact-default structured writer into Netdata OTEL logs ingestion after the inventory and writer gates are accepted.
- `SOW-0049-20260528-netdata-reader-plugin-sdk-integration.md` - open. Integrate SDK reader/facade paths into Netdata OTEL signal viewer, no-libsystemd systemd-journal plugin mode, and static packaging after reader gates are accepted.
- `SOW-0050-20260528-netdata-vendored-journal-removal.md` - open. Remove old Netdata vendored journal code only after all Netdata component integrations are complete and fresh searches prove no production references remain.
- `SOW-0097-20260607-go-codacy-metric-debt-refactor.md` - open. Follow-up from the Codacy Rust/Go metrics audit for Go production file-size/ownership and duplication reduction.
- `SOW-0098-20260607-rust-legacy-core-duplication-debt.md` - open. Follow-up from the Codacy Rust/Go metrics audit for real Rust `jf`/`journal-core` duplication reduction.

## Done

- SOW-0181 - Boot-relative directory writer clocks: Go and Rust preserve the
  configured boot after recovery and scope monotonic clamping to the effective
  entry boot. The PR #30 follow-up recovered the boot floor when tail
  metadata is missing, enabled Go's mmap-first lookup, and gated compact
  verification on tool support. The Go crash regression also keeps the
  stock check separate and meets the Codacy test metric limits.

- SOW-0180 - Journal writer failed-constructor cleanup: completed.
  Ports the Go fix to the SDK default-branch base and verifies both SDKs release resources.

- SOW-0121 - File-Backed Journalctl Full Parity And Ship Decision: completed.
  Directional cursor integration and PR12 fixes pass three internal reviews,
  3,514 native comparisons and146 portable controls. Pushed-head native CI is
  pending; historical qualification follows.
  The vacuum regression is repaired under approved deterministic history-head
  ordering. Both languages pass independent 10,000-set models; native CI passes
  Linux/macOS/Windows/FreeBSD with 130 portable controls. Existing 78 utility
  oracle observations pass. Final internal review passes the repair; lifecycle
  impact review and normal final-commit CI complete publication. Upstream
  Codacy configuration retry and coverage upload fail remotely; native tests,
  coverage generation and CodeQL pass. These CI limitations stay explicit.
  Broader scalability remains SOW-0122; PR #12 is draft, not merged/released.

- `SOW-0159-20261014-rust-go-sdk-hardening-and-reader-compatibility.md` - completed; directional cursor APIs validated and reviewed in both SDKs; CLI integration is completed in SOW-0121.
  Both SDKs provide default intact-prefix recovery/status, complete streams,
  native filtering and approved position/time/error retry behavior. Go floor
  amd64/386/race checks pass 1,995/1,996/1,995 events, excluding only the unchanged
  live-stock stress test with a retained isolated pass and earlier deadline
  failure. Rust floor workspace/allocative checks pass, including 200 SDK tests.
  Final tools pass 552 shared observations and 63/34/42 v262 verifier/directory/
  mixed checks; 35 documentation examples and 16 pages pass. Performance is
  accepted under representative evidence and careful review, with uncertain
  intervals and adverse history retained. The fresh whole-SOW review has one
  positive verdict, five coverage gaps and no verified unresolved blocker.
  The complete-and-clean closing audit passes; signed commit 25accee keeps
  implementation and completed lifecycle together. Journalctl SOW-0121 later reopened for CLI review findings; its vacuum repair remains accepted.
- `SOW-0108-20260614-cross-language-reader-window-accessor.md` - completed
  again: Go indexed value lifetimes, bounded hybrid headers, native opener and
  initial statistics are repaired. Full local checks and adjudicated review
  pass; Qwen/Kimi coverage gaps and Mimo's disproven claim are retained. The
  118 timing cases have 79 improvements, 39 inconclusive results and no flag;
  uncertainty remains explicit. All 1,176 measured allocation pairs avoid
  increases. Signed commit `4c49205` keeps repair/lifecycle together.
- `SOW-0158-20261011-v0-10-0-publication.md` - completed. Release CI
  published and verified eight Rust `0.10.0` crates; paired annotated tags
  target `288efe015c45`, and fresh exact Rust/Go consumers pass.
- `SOW-0157-20261011-v0-10-0-release.md` - completed in the release PR.
  Prepared paired `0.10.0` versions, install guidance, root retention release
  notes and the Rust migration note; publication completed in SOW-0158.

- SOW-0152-20261008 - Root History Retention: completed. Review 5475871638
  is repaired locally in both SDKs; Go race, Rust suites and all 18 retention
  parity groups pass. Earlier repairs were published through 907389e. Broader
  header auditing is separate pending SOW-0156; writer-offset lead is SOW-0155.

- `SOW-0154-20261007-project-release-skill.md` - completed. Adds the team
  release skill, parity and publication/recovery gates, operator routing and
  a scoped audit correction. Validation/review pass; coverage gaps disclosed.
- `SOW-0151-20261006-v0-9-0-publication.md` - completed. Successful Release CI
  published and verified eight Rust `0.9.0` crates; paired signed annotated
  tags target `fba9d45d...`, and fresh exact Rust/Go consumers pass.
- `SOW-0152-20261006-paired-ci-release.md` - completed and merged in PR #7.
  Manual Rust Trusted Publishing CI validates both languages and verifies
  exact artifacts; maintainers push paired tags using existing access.
- `SOW-0150-20261006-v0-9-0-release.md` - completed and merged in PR #6.
  Prepared paired versions, install guidance and Rust migration notes;
  actual publication is verified in completed SOW-0151.
- `SOW-0149-20261006-snapshot-payload-header-cost.md` - completed. Avoids
  unnecessary Go DATA header parsing during snapshot payload traversal.
- `SOW-0148-20261006-indexed-snapshot-archive-state.md` - completed. Rust and
  Go expose the snapshot's frozen archived-state metadata.
- `SOW-0147-20261006-indexed-snapshots.md` - completed again.
  Paired indexed snapshots, strict verification and writer-failure behavior
  are validated; Codacy findings are addressed or dispositioned.
- `SOW-0145-20261003-rust-close-without-retention-v0-8-2.md` - completed and
  published. All eight Rust `0.8.2` crates are indexed and non-yanked from
  merged PR #3 commit `8ad648a7b4d36bf2d75ee6ee98b42446ff64a276`;
  package verification and the Rust `1.91.0` exact registry consumer pass
  in both naming modes. Existing root/Go tags retain the Go release commit.
- `SOW-0144-20261003-go-v0-8-2-publication.md` - completed in PR #2 under the
  user's explicit close-out instruction. The completed record specifies paired
  tag publication and downloaded-module verification after merge.
- `SOW-0143-20261003-go-v0-8-2-release.md` - completed. Release-preparation
  docs, Go `1.26.2` race tests, a CGO-disabled retention-reload consumer,
  17 Go documentation examples, and wiki/SOW checks pass. Tag publication
  follows the procedure in completed SOW-0144 after PR merge.
- `SOW-0142-20261003-go-close-without-retention.md` - completed and merged
  through PR #1 at `777ca98f40eeb3289673ae6d069aba6c372c50b7`. The new Go
  API passed full race/vet, documentation validation, and independent review.
  SDK release preparation/publication are tracked by SOW-0143 and SOW-0144.
- `SOW-0093-20260605-netdata-function-boundary-reader-comparison.md` -
  completed again after correcting the Rust/Go synthetic timestamp filter.
  Coordinated `0.8.1` is public from
  `9d5e3e19cf53179aaec3af67ac409d844a44c15f`: all eight Rust crates are
  non-yanked, paired annotated root/Go tags peel to that commit, and clean Rust
  `1.91.0` plus Go `1.26.2` registry consumption passes. Five SOW-only Codacy
  duplicate-heading warnings are explicitly accepted by user disposition.
- `SOW-0141-20260727-v0-8-0-dependency-refresh.md` - completed. Released Rust
  and Go `0.8.0` from commit
  `4619776b74311338b1689b2ab1fb0936b7746e49`; both tags resolve to that commit,
  all eight Rust crates are published and non-yanked, and clean Go `1.26.2`
  and Rust `1.91.0` registry-consumer checks pass.
- `SOW-0115-20260616-portable-writer-identity-helpers.md` - completed after a
  2026-07-27 regression repair supplied deterministic synthetic identity to
  two missed internal Rust executable paths; all affected directory,
  conformance, compact, compression, live, and stock-systemd gates pass.
- `SOW-0136-20260726-rust-directory-harness-explicit-identity.md` - closed
  without implementation. Its evidence is merged into the reopened regression
  trail of originating SOW-0115.
- `SOW-0140-20260726-v0-7-9-release-readiness.md` - completed. Pushed release
  commit `453148e512b7312f3f1481a5d82a1ed58950e370`, passed all required GitHub
  workflows, and published and registry-verified all eight Rust `0.7.9`
  crates. No Git or Go module tag was created.
- `SOW-0139-20260726-go-live-journalctl-boot-selector-compatibility.md` -
  completed. Repairs every equivalent stock follow invocation using explicit
  `--boot=all`; the complete Go suite and 21/21 stock/Go/Rust follow
  combinations pass on systemd 255 and tagged 260.1 without production SDK
  changes.
- `SOW-0138-20260726-go-writer-entry-link-state-reuse.md` - completed.
  Reuses current-entry resolved DATA link state and a validated compact-tail
  mapped mutation path in the Go writer; the focused median improved 10.705%
  with byte-identical output, identical inverted indexes, passing
  compatibility/portability gates, and six valid production-grade external
  reviews.
- `SOW-0135-20260726-rust-writer-entry-link-state-reuse.md` - completed.
  Reuses entry-local resolved DATA link state and one compact-tail mutable guard
  in the canonical Rust writer; the focused median improved 21.656% with
  byte-identical output and seven production-grade external reviews.
- `SOW-0134-20260726-rust-writer-data-link-performance.md` - completed.
  Added the exact Rust-only repeating-256 writer workload, preserved historical
  defaults and compact/regular raw/structured bytes, and isolated repeated DATA
  lookup/link/mmap-validation work for the selected production follow-up.
- `SOW-0131-20260706-directory-unique-cache-and-go-parity.md` - completed.
  Rust and Go directory readers now keep an exact 8-entry per-open-reader LRU
  cache of directory-wide unique payloads built from per-file FIELD/DATA
  chains. Go stateful unique facade enumeration delegates to reader state,
  live-append invalidation is tested, Go unique refresh preserves entry
  iteration invariants, docs/specs record the cache memory model, and repeat
  reviewers found the implementation production-grade.
- `SOW-0130-20260706-log-writer-sync-on-archive-optout.md` - completed.
  Rust and Go directory writers now expose explicit sync-on-archive opt-out
  while preserving default archive sync behavior; repeat-review repair added
  Drop/startup coverage and release semver workflow notes.
- `SOW-0129-20260706-facade-unique-values-streaming.md` - completed.
  Rust facade stateful unique enumeration now streams over FIELD/DATA chains
  and deduplicates multi-file results without pre-materializing all payloads;
  repeat-review repair fixed legacy `jf` restart and compressed/direct-reader
  coverage gaps.
- `SOW-0128-20260706-engine-cache-version-discipline.md` - completed.
  Rust `journal-engine` cache keys now include cache version 3 and optional
  consumer namespace control; repeat-review repair added project skill cache
  version discipline.
- `SOW-0127-20260706-journal-host-container-machine-id.md` - completed.
  Rust and Go host helpers now support explicit host filesystem prefix
  machine-id lookup while preserving container-local defaults; repeat-review
  repair tightened invalid-host, empty-prefix, and all-zero ID handling.
- `SOW-0120-20260619-v0-7-4-release-and-netdata-sow-update.md` - completed.
  Rust crates were published to crates.io at `0.7.4`, `master` was pushed
  through release commit `536224b531655d1f5ed80723b1e9de7882e01431`, and
  annotated tags `v0.7.4` plus `go/v0.7.4` were pushed; both peel to the same
  release commit. Go module lookup resolved
  `github.com/netdata/systemd-journal-sdk/go v0.7.4`, all eight Rust crates
  were visible through `cargo info`, and the Netdata host-helper SOW was
  updated to point at the release.
- `SOW-0119-20260618-codacy-severe-findings-except-go-version.md` - completed after regression repair. Codacy reanalysis after the repair reports 23 issue rows, all in `go/go.mod`; the 14 Critical/High rows are also all in `go/go.mod`. These are the accepted historical SCA cluster for the previous `go 1.26` directive; SOW-0141 refreshes that directive to `go 1.26.2` and requires the rewritten module graph to pass the current security/release gates.
- `SOW-0117-20260617-v0-7-2-release.md` - completed. Rust crates were published to crates.io at `0.7.2`, `master` was pushed through release commit `400bddde36d1e41a2b17943076752567a0826407`, and annotated tags `v0.7.2` plus `go/v0.7.2` were pushed; both peel to the same release commit. Full Rust/Go tests, wiki validation, verified examples, `git diff --check`, SOW audit, six read-only reviewer votes, crates.io search, and Go module lookup passed.
- `SOW-0116-20260616-retire-python-node-targets.md` - completed. Python and Node.js tracked implementations were moved under `experiments/` as non-product retired experiments; active product docs, specs, CI, validation defaults, project skills, and pending/current SOW scope now target Rust and Go only. Validation included docs checks, verified examples, runtime purity, Netdata function tests, coverage script checks, SOW audit, `git diff --check`, and end-to-end interoperability matrices for query, compact, compression, mixed-directory, lock, verify, directory, binary, live, and byte identity paths. Final external review returned 6/7 `READY TO COMPLETE`; the remaining reviewer finding was explicit staging of new files, resolved during close.
- `SOW-0113-20260615-nodejs-optional-native-mmap-reader.md` - closed without implementation on 2026-06-16. Superseded by SOW-0116, which retired the Node.js implementation to `experiments/` and removed it from product SDK scope.
- `SOW-0114-20260615-v0-7-1-release.md` - completed. Rust crates were published to crates.io at `0.7.1`, `master` was pushed through release commit `1df0eae1a31f80459453e0ca6a696282372b609c`, and annotated tags `v0.7.1` plus `go/v0.7.1` were pushed; both peel to the same release commit. Full Rust/Go tests, reader/writer benchmark comparison against `v0.7.0`, wiki validation, verified examples, Rust package dry-runs, `git diff --check`, SOW audit, crates.io search, and Go module lookup passed.
- `SOW-0106-20260611-python-node-docs-and-verified-examples.md` - completed. Added Python-API and Node-API wiki pages with 17 verified examples each, updated shared wiki pages and navigation for all four languages, extended the verified-examples harness/CI to Python and JavaScript, corrected Node package entry-point/type gaps found by verified docs and reviewers, and passed local validation plus two production-grade whole-SOW reviewer batches.
- `SOW-0111-20260614-cross-language-reader-api-parity.md` - completed. Rust whole-file mmap is hidden from normal public reader APIs; Go and Python read-at paths are retained only for internal/test/diagnostic or controlled fallback evidence with non-production wording; Node.js default package no longer advertises or exports mmap selection; the optional native Node.js mmap follow-up was later closed by SOW-0116. Local validation and repeat reviewers that returned final verdicts passed production-grade review.
- `SOW-0112-20260615-netdata-sampling-contract-clarification.md` - completed. Records the SDK sampling and slice contract: data-only non-delta requests stay exact and unsampled, data-only delta analysis may use sampling while returned rows remain exact, `slice:false` fallback semantics are outside the SDK contract, and current Rust/Go implementation needs no change.
- `SOW-0047-20260528-netdata-netflow-sdk-integration.md` - completed. Read-only verification of `ktsaou/netdata @ 36050079cfa9` showed the NetFlow plugin uses published `systemd-journal-sdk-*` crates at `0.7.0` for writer, reader/query, and facet paths; no Netdata build/test was run in this SDK closeout because that would write outside this repository.
- `SOW-0110-20260614-v0-7-0-release.md` - completed. Rust crates were published to crates.io at `0.7.0`, `master` was pushed through release commit `556e79e1e9eabab84becb5f6d0658b6f39ba7075`, and annotated tags `v0.7.0` plus `go/v0.7.0` were pushed; both peel to the same release commit. Go tests, wiki validation, verified examples, Rust package dry-runs, `git diff --check`, and SOW audit passed.
- `SOW-0109-20260614-python-node-netdata-edge-parity.md` - completed. Python and Node now match the Rust reference for the remaining scoped Netdata edge parity gaps discovered after SOW-0107: Python `data_only && delta` keeps analysis enabled, Python/Node expose and wire candidate-row callbacks, and Node no longer drops Explorer rows only because `commitRealtime` is zero. Focused tests, full Python/Node suites, Netdata function comparators, `git diff --check`, SOW audit, and all six reviewer votes passed.
- `SOW-0105-20260611-node-explorer-netdata-parity.md` - completed after reconciliation. The Node Explorer API, Netdata function API, stdin wrapper, source selector labels, facade unique-values visitor, and TypeScript definitions landed in SOW-0105; the remaining review-discovered parity gaps were completed by SOW-0107 and SOW-0109 before closure.
- `SOW-0107-20260613-python-node-explorer-sampling-engine.md` - completed. Python and Node now match the Rust Explorer/Netdata behavior for the scoped parity gaps: row-level sampling decision/estimation, Python Netdata FTS, Python `PRIORITY` facet sorting, Python/Node Index Compare validation, and O(1) indexed row collection. Local validation, four-peer high-row comparator evidence, `git diff --check`, and six production-grade reviewer votes passed; remaining reviewer-discovered edge parity items are tracked by SOW-0109.
- `SOW-0104-20260611-python-explorer-netdata-parity.md` - completed. The Python SDK carries the full Rust feature surface (Explorer, Netdata logs function API with source selector labels and the complete tail/delta/sampling contract, stdin wrapper, `python/pyproject.toml` metadata, facade unique-values visitor). Parity proven by three-peer content comparison against the Rust wrapper and the installed Netdata plugin: 10/10 one-shot fixtures on the live journal and 5/5 stateful sequences on a frozen fixture; 5/5 `PRODUCTION GRADE: YES` reviewer verdicts in one round.
- `SOW-0103-20260611-docs-api-perception-and-verified-examples.md` - completed. Consumer wiki restructured around API-perception decision paths with a new `Journalctl-CLI` page; all 31 Rust/Go wiki examples are machine-verified against synthetic fixtures by `tests/docs/verify_examples.py`, enforced by the extended wiki validator and the new `docs-examples.yml` workflow; new `project-docs-authoring` skill; reviewer round 3 returned 5/5 `PRODUCTION GRADE: YES`.
- `SOW-0065-20260530-parallel-language-parity-closure.md` - closed without implementation on 2026-06-11, superseded by the docs-and-parity program SOW-0103 through SOW-0106 after all prerequisites completed and Go parity was already delivered by SOW-0095/SOW-0102; the user chose sequential SOWs with external implementer `llm-netdata-cloud/minimax-m3-coder` and the other `llm-netdata-cloud` pool models as read-only reviewers.
- `SOW-0102-20260611-netdata-function-source-selector-labels.md` - completed. Rust and Go Netdata function configs now expose source selector name/help metadata for the stable `__logs_sources` wire id, preserving `Journal Sources` defaults while allowing consumers such as SNMP traps to show domain wording like `Trap Jobs`; focused tests passed, docs/specs were updated, all six approved reviewers returned `PRODUCTION GRADE`, Rust crates were published to crates.io at `0.6.4`, and release tags are `v0.6.4` plus `go/v0.6.4`.
- `SOW-0101-20260609-netdata-function-stateful-equivalence.md` - completed. Added stateful SDK-wrapper versus installed Netdata `systemd-journal.plugin` side-by-side tests for anchors, forward/backward paging, tail 304 behavior, filtered tail empty-200 behavior, and delta facets/histograms; final validation passed 10/10 one-shot request fixtures plus all five stateful sequences. Rust crates were published to crates.io at `0.6.3`, and release tags are `v0.6.3` plus `go/v0.6.3`.
- `SOW-0100-20260608-consumer-docs-github-wiki.md` - completed after regression repair. GitHub wiki navigation now uses `[[Target|Label]]` wiki links, the wiki has professional API overview plus Rust and Go language guides with examples, and the docs validator rejects production `*.md` wiki links while allowing fenced anti-pattern examples.
- `SOW-0099-20260608-rust-crates-io-publication.md` - completed. Rust SDK packages were published to crates.io at `0.6.0` under `systemd-journal-sdk` plus project-prefixed internal package names; release tags are created on the SOW close commit.
- `SOW-0096-20260607-codacy-metrics-and-coverage-hygiene.md` - completed. Go and Rust coverage reports now remove test/test-harness paths before Codacy upload, the Rust/Go Codacy metrics audit is committed, GitHub code scanning has zero open alerts on final implementation commit `7e3d3e5d`, Codacy reports `issuesCount = 0`, coverage `73%`, complexity `46%`, and duplication `30%`; remaining production metric debt is tracked by SOW-0097 and SOW-0098.
- `SOW-0084-20260602-code-scanning-and-codacy-gate.md` - completed after regression repair. GitHub CodeQL alert `3341` is closed on head `1d7006ae`; GitHub code scanning has zero open alerts; Codacy Cloud reports `issuesCount = 0` and `codacy issues` returns zero issues on the same head.
- `SOW-0095-20260607-go-explorer-netdata-parity.md`
- `SOW-0075-20260601-vm-historical-systemd-validation.md`
- `SOW-0076-20260601-independent-selective-real-corpus-verification.md`
- `SOW-0064-20260530-real-world-journal-corpus-evaluation.md`
- `SOW-0055-20260529-rust-seek-cursor-systemd-parity.md`
- `SOW-0026-20260526-netdata-sdk-integration.md`
- `SOW-0063-20260530-cross-platform-portability.md`
- `SOW-0067-20260530-go-cross-platform-portability.md`
- `SOW-0068-20260530-rust-cross-platform-portability.md`
- `SOW-0069-20260530-python-cross-platform-portability.md`
- `SOW-0070-20260530-node-cross-platform-portability.md`
- `SOW-0072-20260530-dependency-and-package-hygiene.md`
- `SOW-0062-20260530-rust-go-writer-absolute-performance.md`
- `SOW-0061-20260529-cross-language-row-scoped-facade-lifetime.md`
- `SOW-0060-20260529-rust-reader-absolute-hot-path-profiling.md`
- `SOW-0059-20260529-standard-benchmark-reporting.md`
- `SOW-0058-20260529-rust-data-header-fast-path.md`
- `SOW-0057-20260529-rust-live-whole-file-mmap-reader-option.md`
- `SOW-0035-20260527-derived-rotation-policy.md`
- `SOW-0034-20260526-file-backed-journalctl-query-parity.md`
- `SOW-0033-20260526-full-verification-parity.md`
- `SOW-0032-20260526-live-feature-compatibility-matrix.md`
- `SOW-0031-20260526-compressed-compact-structural-parity.md`
- `SOW-0030-20260526-monotonic-writer-validity.md`
- `SOW-0029-20260526-compression-threshold-parity.md`
- `SOW-0001-20260523-project-bootstrap-and-orchestration.md`
- `SOW-0002-20260523-repo-scaffold-and-rust-source-import.md`
- `SOW-0003-20260523-systemd-test-inventory-and-shared-harness.md`
- `SOW-0004-20260523-rust-sdk-and-journalctl.md`
- `SOW-0005-20260523-go-sdk-and-journalctl.md`
- `SOW-0006-20260523-node-sdk-and-journalctl.md`
- `SOW-0007-20260523-python-sdk-and-journalctl.md`
- `SOW-0008-20260523-interoperability-and-full-writer-features.md`
- `SOW-0010-20260523-go-reader-and-journalctl-completion.md`
- `SOW-0011-20260523-live-concurrency-compatibility-gate.md`
- `SOW-0012-20260523-go-writer-binary-fields.md`
- `SOW-0013-20260523-go-directory-writer-rotation-retention.md`
- `SOW-0014-20260524-deterministic-ingestion-dataset.md`
- `SOW-0015-20260524-deterministic-ingesters.md`
- `SOW-0016-20260524-byte-identical-writer-compatibility.md`
- `SOW-0017-20260524-xz-lz4-data-writing.md`
- `SOW-0018-20260524-compact-journal-format.md`
- `SOW-0019-20260524-forward-secure-sealing.md`
- `SOW-0020-20260524-directory-traversal-parity.md`
- `SOW-0021-20260524-nodejs-xz-data-compression.md`
- `SOW-0022-20260525-compatibility-test-gap-audit.md`
- `SOW-0023-20260525-netdata-ingestion-writer-api.md`
- `SOW-0024-20260526-mixed-format-directory-readers.md`
- `SOW-0025-20260526-retention-enforcement-on-open.md`
- `SOW-0027-20260526-netdata-reader-api-and-jf-facade.md`
- `SOW-0028-20260526-historical-header-parsing-parity.md`

## Notes

- The deterministic dataset must separate accepted rows from expected rejection cases.
- SOW-0015 produced deterministic ingesters for systemd C, Rust, Go, Node.js, and Python.
- SOW-0016 consumed the deterministic ingester outputs and is completed.
- SOW-0016 validation shows byte-for-byte identity for the accepted uncompressed corpus across online, offline, and archived final states, including exact DATA hash-chain depth parity, plus passing closed-file, binary, live, and zstd compression interoperability matrices.
- SOW-0017 completed xz/lz4 DATA writing for Rust/Go/Python and lz4 DATA writing for Node.js, with Node.js xz split to SOW-0021.
- SOW-0021 completed Node.js xz DATA reader/writer support through `node-liblzma@5.0.1` using the WASM-only runtime path accepted by user decision option B.
- SOW-0018 completed compact journal support. Every writer exposes explicit regular/compact output selection while regular remains the default. `run_compact_matrix.py` passes 56/56 for each compression mode (`none`, `zstd`, `xz`, `lz4`) across Go, Rust, Node.js, Python, stock journalctl, and stock libsystemd on systemd 260.1-2-manjaro.
- SOW-0019 Phase 2A added pure FSPRG primitives and vector tests in Rust, Go, Node.js, and Python. The primitives match committed systemd v260.1 vectors.
- SOW-0019 Phase 2B added unsealed journal verification APIs (`VerifyFile`, `verify_file`, etc.) in all four languages with controlled error types (`VerificationError`). The conformance case `journal-verify-corruption-detection` now produces real PASS/FAIL behavior instead of adapter skips.
- SOW-0019 Phase 3 added file-backed journalctl `--verify`, existing `--verify-only`, and `--verify-key` behavior in Rust, Go, Node.js, and Python. The rewrites parse `--verify-key` before verification, match stock invalid-key behavior on repo-local files, verify unsealed files through Phase 2B APIs, and follow symlinks to regular journal files during directory verification.
- SOW-0019 Phase 4 added sealed journal writers in Rust, Go, Node.js, and Python with deterministic test keys and configurable sealing intervals. Stock `journalctl --verify --verify-key` validates generated sealed files.
- SOW-0019 Phase 5 added sealed TAG/HMAC verification APIs and file-backed journalctl `--verify-key` validation in Rust, Go, Node.js, and Python. The shared `journal-verify-sealed` adapter case now runs real behavior in every language.
- SOW-0009 was originally sequenced last. The 2026-05-26 SNMP traps performance report made it a critical Netdata integration gate. Later focused writer and reader performance SOWs completed the hot-path work, and SOW-0026 completed the Netdata integration inventory/cut plan.
- SOW-0025 completed open-time retention enforcement for Rust, Go, Node.js, and Python high-level directory writers. Eager/existing-active open enforces during construction; lazy archived-only construction remains side-effect-free until first append opens the active file, then retention runs before the first entry is written.
- SOW-0027 completed the accepted file-backed Netdata `jf`/libsystemd-like reader facade across Rust, Go, Node.js, and Python, including open file/directory/files, close, seek head/tail/realtime/cursor, next/previous/skip, match groups, current-entry data enumeration, field enumeration, unique enumeration, realtime/monotonic/seqnum/cursor metadata, boot listing, and binary/repeated value support. SOW-0026 completed the Netdata integration inventory and cut plan; component integrations remain tracked by SOW-0047 through SOW-0050.
- SOW-0020 completed directory traversal parity for SDK readers and file-backed `journalctl --directory` across Rust, Go, Node.js, and Python. `run_directory_matrix.py` passes against stock `journalctl` from systemd 260.1 and all repository rewrites for root files, one machine-id subdirectory level, interleaved ordering, matching, fields, boots, corrupt-skip, verify-skip, empty directories, and the repository `.journal.zst` directory extension.
- SOW-0024 completed mixed-format directory reader validation across stock journalctl plus Rust, Go, Node.js, and Python file-backed rewrites. `run_mixed_directory_matrix.py` passes 72/72 for mixed regular/compact files, uncompressed and zstd/xz/lz4 DATA-compressed files, sealed/unsealed files, active/archive names, directory verification key behavior, and repository whole-file `.journal.zst` / `.journal~.zst` extension discovery. No reader implementation changes were required.
- SOW-0022 was completed as a compatibility planning/triage SOW on 2026-05-26. Its stale gaps were closed by SOW-0019, SOW-0020, and SOW-0024 where applicable; the remaining executable work was split into SOW-0028 through SOW-0034.
- SOW-0028 completed historical header parsing parity. Rust, Go, Node.js, and Python now expose historical extension fields according to each field's on-disk `header_size` containment boundary, with added intermediate/future/truncated-prefix validation and matching Rust coverage in both `journal-core` and `jf/journal_file`.
- SOW-0032 completed live feature compatibility validation. `run_live_matrix.py` now validates regular, zstd/xz/lz4 DATA-compressed, compact, compact plus DATA-compressed, and sealed/FSS active journal files across Go, Rust, Node.js, and Python writers; stock `journalctl --file`; stock libsystemd; Go/Rust/Node.js/Python readers; final `journalctl --verify --file`; sealed `--verify-key`; and structural feature checks. The default run passed 36/36 on `systemd 260 (260.1-2-manjaro)`.
- SOW-0033 completed full verification parity for the supported fixture envelope. `run_verify_matrix.py` passes against stock `journalctl --verify --file` and Rust, Go, Node.js, and Python verification paths for 9 positive files and 12 negative corruption classes on `systemd 260 (260.1-2-manjaro)`.
- SOW-0063 tracks mandatory cross-platform SDK support for Linux, FreeBSD, macOS, and Windows. Stock systemd validation remains Linux-based; files generated on non-Linux targets must be validated on Linux with stock systemd tooling after transfer.
- SOW-0064 is closed. SOW-0076 independently repeated selective real-corpus verification after SOW-0064 and is also closed.
- SOW-0065 is closed and superseded by the completed sequential
  docs-and-parity program. Any future language parity or performance work must
  be activated through the current SOW rules.
- SOW-0066 tracks the final `v1.0.0` release and language registry publication. Registry credentials must never be written to durable artifacts.
- Byte-for-byte writer identity is the target for deterministic uncompressed journals. Any feature slice that cannot be made byte-identical must return with evidence before the acceptance condition is changed.
- The external systemd source checkout is read-only for this project. Build outputs and generated files must remain inside this repository or `/tmp`.
