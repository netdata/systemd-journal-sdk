# SOW-0186 - Registry Watch Loss In notify

## Status

Status: open

Sub-state: tracked 2026-12-05 from the PR #31 review round (SOW-0184
decision 12A).

## Requirements

### Purpose

Keep the Rust journal registry's view of every watched tree current when
notify does not report a change the registry can act on: notify removes a
kernel watch that two watched paths share, cannot arm a recursive watch
because one subdirectory is unreadable, reports a rename with only one of
its paths (a journal file moved out of or into the tree), or does not follow
a symlink to a directory created after the watch was armed, or a directory
symlink is removed (its files are not reported).

### User Request

The user decided on 2026-12-05 to track this limit as a pending SOW instead
of fixing it in PR #31, and to state the limit in the product spec.

### Assistant Understanding

Facts:

- inotify returns one watch descriptor per inode. A symlink path and a
  separately watched target share it; removing either removes it for both.
- notify 8.2.0 removes the watch of a deleted symlink inside a recursive
  watch on its own (`notify-rs/notify @ a1d7c2d8f8`
  `notify/src/inotify.rs:292-303`), without the
  registry seeing a removal it could react to. A separately armed target
  directory then stops reporting.
- systemd keeps the first path and ignores the second
  (`systemd/systemd @ v262` `src/libsystemd/sd-journal/sd-journal.c:2095-2099`).
- Found while testing SOW-0184 (2026-12-06): notify's recursive
  `watch_directory` fails as a whole with EACCES when any subdirectory
  cannot be read, so a rebuild cannot re-arm that watched directory and it
  stops reporting. The Netdata plugin watches each directory separately: a
  failed watch is logged and counted, the others keep working, and the
  watcher restarts to retry (`netdata/netdata @ 97c551f829`
  `src/collectors/systemd-journal.plugin/systemd-journal-watcher.c:112-135,586-591`).
- Found in the PR #31 review (2026-12-08): a journal file moved into a
  watched tree from outside arrives as a rename with only its new path
  (`RenameMode::To`), which `process_event` ignores like the move-out case
  (`rust/src/crates/journal-registry/src/registry/mod.rs`), so it is not
  registered until a rescan. Removing a directory symlink inside a watched
  tree reports only the symlink, whose name is not a journal file
  (`remove_event_path` returns early), so the files registered through it
  stay registered until a rescan. A move-in that replaces a registered file
  leaves its old identity recorded, so the old file's cached index still
  matches it and is served while that cache entry is fresh: for an archived
  file, until the entry is evicted. Since the PR #31 maintainer review, an
  index built for the new file (once the old entry expires or is evicted)
  records the new identity, so it is not rebuilt on every query; the stale
  window itself is only closed by fixing the move-in event.
- Found in the PR #31 maintainer review (2026-12-07): a symlink to a
  directory created inside a watched tree after its watch was armed is not
  followed. notify adds watches on create or move only for events flagged
  as directories (`notify-rs/notify @ a1d7c2d8f8` `notify/src/inotify.rs:61-75`),
  which a symlink is not, and the registry only re-checks registered routes
  on a symlink creation, so files behind the new symlink are neither
  watched nor scanned until the directory is watched explicitly or the
  parent is rescanned.
- Found in the PR #31 review (2026-12-06): a journal file moved out of the
  watched tree arrives as a rename with only its old path
  (`RenameMode::From`), which the registry ignores
  (`rust/src/crates/journal-registry/src/registry/mod.rs`, `process_event`),
  so the file stays registered until a rescan.
- The Netdata plugin stores both and relies on a full rescan every 5 minutes
  (`netdata/netdata @ 97c551f829`
  `src/collectors/systemd-journal.plugin/systemd-internals.h:18`,
  `systemd-main.c:478-488`).

Inferences:

- Two fixes exist: detect shared inodes in the registry and re-arm after
  such removals, or add a periodic full rescan as a safety net (Netdata's
  approach), which also covers other missed events whose result persists
  until the next scan (a file created and removed between two scans is never
  seen, which only matters for a file that is gone anyway).

Unknowns:

- None that investigation cannot resolve; the choice between the two fixes
  is a user decision at activation.

### Acceptance Criteria

- A test with a separately watched directory and a symlink to it inside a
  recursive watch shows that deleting the symlink does not stop new files in
  the target from being reported.
- A watched directory with one unreadable subdirectory still reports new
  files in its readable subdirectories, shown by a test.
- A journal file renamed out of the watched tree is unregistered within a
  defined bound and without an externally triggered rescan: on the rename
  event itself, or by a scheduled rescan with a stated period. A test shows
  it on an idle registry.
- A symlink to a directory created later inside a watched tree has its
  existing and new journal files registered within a defined bound and
  without an externally triggered rescan, shown by a test.
- A journal file moved into a watched tree from outside (a rename reported
  with only its new path) is registered within a defined bound and without
  an externally triggered rescan, shown by a test.
- Removing a directory symlink inside a watched tree unregisters the files
  registered through it within a defined bound, and a remaining route to
  each takes over, shown by a test.
- The product spec no longer needs the limit notes.

## Analysis

Sources checked:

- `rust/src/crates/journal-registry/src/registry/mod.rs`
- `rust/src/crates/journal-registry/src/registry/monitor.rs`
- notify 8.2.0 `src/inotify.rs`

Current state:

- Registry-initiated removals rebuild the watcher (SOW-0184); notify-initiated
  removals do not reach the registry.

Risks:

- A periodic rescan costs a full scan of every watched tree per period.

## Pre-Implementation Gate

Status: needs-user-decision

Problem / root-cause model:

- See Facts.

Evidence reviewed:

- The sources above.

Affected contracts and surfaces:

- Rust registry only; Go has no registry.

Existing patterns to reuse:

- `Registry::rebuild` and `reconcile` from SOW-0184.

Risk and blast radius:

- Registry watch lifecycle only.

Sensitive data handling plan:

- None involved.

Implementation plan:

1. Present the two fixes with costs and get the user's choice.
2. Implement it with the acceptance test.
3. Remove the spec limit note.

Validation plan:

- The acceptance criteria and the registry suites.

Artifact impact plan:

- AGENTS.md: none.
- Runtime project skills: none.
- Specs: `product-scope.md` registry bullet.
- End-user/operator docs: none expected.
- End-user/operator skills: none.
- SOW lifecycle: move to done when complete.
- SOW-status.md: updated whenever this SOW changes state.

Open-source reference evidence:

- Listed under Facts.

Open decisions:

- Fix choice for shared inodes:
  1. Detect paths sharing an inode and re-arm the registry when one of
     them is removed. notify gives no signal for its own watch removal, so
     the registry must infer it: on each removal event, look the removed
     path up in an inode map of watched paths, and re-arm when it shares an
     inode with another watched path. Cost: an inode map kept in sync with
     every watch change, and a lookup per removal event. Risk: covers only
     this cause of watch loss.
  2. Add a periodic full rescan of watched trees as a safety net (Netdata:
     every 5 minutes). Cost: one scan per period per watched tree. Risk:
     changes are seen up to one period late; it also covers the move-out
     renames and other missed events whose result persists until the next
     scan; a file created and removed between two scans is never seen.
  Recommendation (to confirm at activation): 2, possibly with 1 later,
  because it closes every missed event whose result persists until the next
  scan with one mechanism, as the plugin it replaces does; files that come
  and go between two scans stay unseen.
- Fix choice for unreadable subdirectories:
  1. Arm per-directory (non-recursive) watches as Netdata does. Cost: the
     registry tracks every directory's watch itself. Risk: a larger change
     to the watcher.
  2. Keep the recursive watch but skip unreadable subdirectories, if notify
     allows it. Cost: small if notify exposes it; otherwise not possible.
  Recommendation (to confirm at activation): check 2 first, else 1.
- Fix choice for one-sided renames: treat a rename reported with only its
  old path as a removal and one with only its new path as a creation, or
  rely on the periodic rescan above.
- Fix choice for removed directory symlinks: unregister the files recorded
  under the removed path and rescan, or rely on the periodic rescan above.
- Fix choice for symlinks created later: on a symlink creation inside a
  watched tree, scan its target and arm a watch for it, or rely on the
  periodic rescan above (which finds existing files but arms no watch).

## Implications And Decisions

1. 2026-12-05 (user, SOW-0184 decision 12A): track notify-initiated
   shared-inode watch loss in this pending SOW instead of fixing it in PR
   #31, and state the limit in the product spec. The unreadable-subdirectory
   and move-out rename limits were added under the same decision on
   2026-12-06, the later-symlink limit from the maintainer review on
   2026-12-07, and the move-in and directory-symlink removal limits from the
   PR #31 review on 2026-12-08, all as cases where notify does not report a
   change the registry can act on.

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

- A failing test, audit or activation check stops the work; the failure and
  its fix are recorded in the Execution Log.

## Execution Log

### 2026-12-05

- Created from SOW-0184 decision 12A.

### 2026-12-06

- Added the unreadable-subdirectory limit found while testing SOW-0184.
- Added the move-out rename limit from the PR #31 review, the option
  trade-offs, pinned citations and the decision record.

### 2026-12-07

- Added the later-symlink limit from the PR #31 maintainer review, with its
  acceptance criterion and fix options.

### 2026-12-09

- Renumbered from SOW-0185 to SOW-0186 when PR #31 merged master: PR #32
  had completed a different SOW under SOW-0185 (observed-time paging). PR
  #31 review replies written before the merge cite this SOW as SOW-0185.

### 2026-12-08

- Widened the Purpose to every case where notify reports no change the
  registry can act on, added the move-in and directory-symlink removal
  limits found in the PR #31 review, and gave the later-symlink criterion a
  defined bound.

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
