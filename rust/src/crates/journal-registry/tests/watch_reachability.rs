//! Watches and unwatches follow what a directory scan and notify watch can
//! reach: late index updates, symlinks, `..` paths and vanished directories.

use journal_common::Seconds;
use journal_registry::{File, Monitor, Registry};
use std::path::PathBuf;
use std::time::{Duration, Instant};

fn registered_paths(registry: &Registry) -> Vec<PathBuf> {
    registry
        .find_files_in_range(Seconds(0), Seconds(u32::MAX))
        .unwrap()
        .into_iter()
        .map(|info| info.file.as_path().to_path_buf())
        .collect()
}

#[test]
fn late_time_range_update_does_not_hide_rescanned_file() {
    let dir = tempfile::tempdir().unwrap();
    let path = dir.path().join("system.journal");
    std::fs::write(&path, b"").unwrap();
    let file = File::from_path(&path).unwrap();
    let (monitor, _events) = Monitor::new().unwrap();
    let registry = Registry::new(monitor);

    registry.update_time_range(&file, Seconds(1), Seconds(2), Seconds(3), false);
    registry
        .watch_directory(dir.path().to_str().unwrap())
        .unwrap();

    assert!(registered_paths(&registry).contains(&path));
}

#[cfg(unix)]
#[test]
fn parent_watch_keeps_files_of_watched_symlinked_child() {
    use std::os::unix::fs::symlink;

    let dir = tempfile::tempdir().unwrap();
    let root = dir.path().join("root");
    let target = dir.path().join("target");
    std::fs::create_dir(&root).unwrap();
    std::fs::create_dir(&target).unwrap();
    std::fs::write(target.join("system.journal"), b"").unwrap();
    let link = root.join("link");
    symlink(&target, &link).unwrap();
    let linked_file = link.join("system.journal");
    let (monitor, _events) = Monitor::new().unwrap();
    let registry = Registry::new(monitor);

    registry.watch_directory(link.to_str().unwrap()).unwrap();
    assert!(registered_paths(&registry).contains(&linked_file));
    registry.watch_directory(root.to_str().unwrap()).unwrap();

    assert!(registered_paths(&registry).contains(&linked_file));
}

#[test]
fn dotdot_sibling_watch_receives_new_files() {
    let dir = tempfile::tempdir().unwrap();
    let a = dir.path().join("a");
    let b = dir.path().join("b");
    std::fs::create_dir(&a).unwrap();
    std::fs::create_dir(&b).unwrap();
    let lexical_b = a.join("..").join("b");
    let (monitor, mut events) = Monitor::new().unwrap();
    let registry = Registry::new(monitor);

    registry.watch_directory(a.to_str().unwrap()).unwrap();
    registry
        .watch_directory(lexical_b.to_str().unwrap())
        .unwrap();
    let journal = lexical_b.join("system.journal");
    std::fs::write(&journal, b"").unwrap();

    let deadline = Instant::now() + Duration::from_secs(2);
    while Instant::now() < deadline && !registered_paths(&registry).contains(&journal) {
        if let Ok(event) = events.try_recv() {
            registry.process_event(event).unwrap();
        } else {
            std::thread::sleep(Duration::from_millis(10));
        }
    }
    assert!(registered_paths(&registry).contains(&journal));
}

#[cfg(unix)]
#[test]
fn unwatching_symlinked_child_keeps_files_its_parent_reaches() {
    use std::os::unix::fs::symlink;

    let dir = tempfile::tempdir().unwrap();
    let root = dir.path().join("root");
    let target = dir.path().join("target");
    std::fs::create_dir(&root).unwrap();
    std::fs::create_dir(&target).unwrap();
    std::fs::write(target.join("system.journal"), b"").unwrap();
    let link = root.join("link");
    symlink(&target, &link).unwrap();
    let (monitor, _events) = Monitor::new().unwrap();
    let registry = Registry::new(monitor);

    registry.watch_directory(root.to_str().unwrap()).unwrap();
    registry.watch_directory(link.to_str().unwrap()).unwrap();
    registry.unwatch_directory(link.to_str().unwrap()).unwrap();

    // The parent's scan follows the symlink, as the Netdata plugin does.
    assert!(registered_paths(&registry).contains(&link.join("system.journal")));
}

/// A watched child removed on disk must not make later watches and unwatches
/// of other directories fail.
#[test]
fn deleted_child_does_not_block_unrelated_watch() {
    let dir = tempfile::tempdir().unwrap();
    let a = dir.path().join("a");
    let c = a.join("c");
    let other = dir.path().join("other");
    std::fs::create_dir_all(&c).unwrap();
    std::fs::create_dir(&other).unwrap();
    let (monitor, _events) = Monitor::new().unwrap();
    let registry = Registry::new(monitor);
    registry.watch_directory(a.to_str().unwrap()).unwrap();
    registry.watch_directory(c.to_str().unwrap()).unwrap();
    std::fs::remove_dir(&c).unwrap();
    let watched = registry.watch_directory(other.to_str().unwrap());
    assert!(watched.is_ok(), "{:?}", watched.err());
    let unwatched = registry.unwatch_directory(other.to_str().unwrap());
    assert!(unwatched.is_ok(), "{:?}", unwatched.err());
    let unwatched = registry.unwatch_directory(c.to_str().unwrap());
    assert!(unwatched.is_ok(), "{:?}", unwatched.err());
}

fn wait_until(
    registry: &Registry,
    events: &mut tokio::sync::mpsc::UnboundedReceiver<notify::Event>,
    done: impl Fn(&[PathBuf]) -> bool,
) -> bool {
    let deadline = Instant::now() + Duration::from_secs(5);
    while Instant::now() < deadline {
        if done(&registered_paths(registry)) {
            return true;
        }
        if let Ok(event) = events.try_recv() {
            registry.process_event(event).unwrap();
        } else {
            std::thread::sleep(Duration::from_millis(10));
        }
    }
    done(&registered_paths(registry))
}

/// A watched child renamed out of the tree is not reached by its parent, so
/// its files are forgotten (PR #25 review).
#[test]
fn renamed_away_child_files_are_forgotten() {
    let dir = tempfile::tempdir().unwrap();
    let p = dir.path().join("p");
    let c = p.join("c");
    std::fs::create_dir_all(&c).unwrap();
    std::fs::write(c.join("system.journal"), b"").unwrap();
    let (monitor, _events) = Monitor::new().unwrap();
    let registry = Registry::new(monitor);
    registry.watch_directory(p.to_str().unwrap()).unwrap();
    registry.watch_directory(c.to_str().unwrap()).unwrap();
    std::fs::rename(&c, dir.path().join("moved")).unwrap();
    registry.unwatch_directory(c.to_str().unwrap()).unwrap();
    assert!(!registered_paths(&registry).contains(&c.join("system.journal")));
}

/// A `..` watch path stays armed even when a component before the `..`
/// briefly vanishes (PR #25 review).
#[test]
fn dotdot_watch_survives_transient_missing_component() {
    let dir = tempfile::tempdir().unwrap();
    let p = dir.path().join("p");
    let b = p.join("a").join("b");
    let t = dir.path().join("t");
    let q = dir.path().join("q");
    std::fs::create_dir_all(&b).unwrap();
    std::fs::create_dir(&t).unwrap();
    std::fs::create_dir(&q).unwrap();
    let lexical_t = b.join("..").join("..").join("..").join("t");
    let (monitor, mut events) = Monitor::new().unwrap();
    let registry = Registry::new(monitor);
    registry.watch_directory(p.to_str().unwrap()).unwrap();
    registry
        .watch_directory(lexical_t.to_str().unwrap())
        .unwrap();
    std::fs::remove_dir(&b).unwrap();
    registry.watch_directory(q.to_str().unwrap()).unwrap();
    std::fs::create_dir(&b).unwrap();
    let journal = lexical_t.join("system.journal");
    std::fs::write(&journal, b"").unwrap();
    assert!(wait_until(&registry, &mut events, |paths| paths.contains(&journal)));
}

/// Unwatching a parent keeps the notify watch of a separately armed `..`
/// child that notify keys under the parent's path (PR #25 review).
#[test]
fn parent_unwatch_keeps_dotdot_child_armed() {
    let dir = tempfile::tempdir().unwrap();
    let p = dir.path().join("p");
    let a = p.join("a");
    let t = dir.path().join("t");
    std::fs::create_dir_all(&a).unwrap();
    std::fs::create_dir(&t).unwrap();
    let lexical_t = a.join("..").join("..").join("t");
    let (monitor, mut events) = Monitor::new().unwrap();
    let registry = Registry::new(monitor);
    registry.watch_directory(p.to_str().unwrap()).unwrap();
    registry
        .watch_directory(lexical_t.to_str().unwrap())
        .unwrap();
    registry.unwatch_directory(p.to_str().unwrap()).unwrap();
    let journal = lexical_t.join("system.journal");
    std::fs::write(&journal, b"").unwrap();
    assert!(wait_until(&registry, &mut events, |paths| paths.contains(&journal)));
}

/// Symlinked journal directories and files are followed, as the Netdata
/// plugin does; files keep the path they were reached by, and new files in a
/// linked directory are reported under the same path.
#[cfg(unix)]
#[test]
fn symlinked_directories_and_files_are_followed() {
    use std::os::unix::fs::symlink;

    let dir = tempfile::tempdir().unwrap();
    let root = dir.path().join("root");
    let target = dir.path().join("target");
    std::fs::create_dir(&root).unwrap();
    std::fs::create_dir(&target).unwrap();
    std::fs::write(target.join("system.journal"), b"").unwrap();
    std::fs::write(target.join("other.journal"), b"").unwrap();
    symlink(&target, root.join("link")).unwrap();
    symlink(target.join("other.journal"), root.join("file.journal")).unwrap();
    // A loop back to the root and a dangling link must not stop the scan.
    symlink(&root, root.join("loop")).unwrap();
    symlink(dir.path().join("missing"), root.join("dangling")).unwrap();
    let (monitor, mut events) = Monitor::new().unwrap();
    let registry = Registry::new(monitor);
    registry.watch_directory(root.to_str().unwrap()).unwrap();

    let linked = root.join("link").join("system.journal");
    let paths = registered_paths(&registry);
    assert!(paths.contains(&linked), "{paths:?}");
    assert!(paths.contains(&root.join("file.journal")), "{paths:?}");

    let created = root.join("link").join("user-1000.journal");
    std::fs::write(target.join("user-1000.journal"), b"").unwrap();
    assert!(wait_until(&registry, &mut events, |paths| paths.contains(&created)));
}

/// The scan stops ten directory levels below a watched directory, as the
/// Netdata plugin does.
#[test]
fn scan_stops_below_maximum_depth() {
    let dir = tempfile::tempdir().unwrap();
    let mut deep = dir.path().to_path_buf();
    let mut at_limit = None;
    for level in 1..=11 {
        deep.push(format!("d{level}"));
        std::fs::create_dir(&deep).unwrap();
        std::fs::write(deep.join("system.journal"), b"").unwrap();
        if level == 10 {
            at_limit = Some(deep.join("system.journal"));
        }
    }
    let (monitor, _events) = Monitor::new().unwrap();
    let registry = Registry::new(monitor);
    registry
        .watch_directory(dir.path().to_str().unwrap())
        .unwrap();
    let paths = registered_paths(&registry);
    assert!(paths.contains(&at_limit.unwrap()), "{paths:?}");
    assert!(!paths.contains(&deep.join("system.journal")), "{paths:?}");
}

/// A separately armed watched directory that vanishes is dropped, and once
/// recreated it can be watched again and receives new files.
#[test]
fn vanished_armed_directory_can_be_watched_again() {
    let dir = tempfile::tempdir().unwrap();
    let c = dir.path().join("c");
    let other = dir.path().join("other");
    std::fs::create_dir(&c).unwrap();
    std::fs::create_dir(&other).unwrap();
    std::fs::write(c.join("system.journal"), b"").unwrap();
    let (monitor, mut events) = Monitor::new().unwrap();
    let registry = Registry::new(monitor);
    registry.watch_directory(c.to_str().unwrap()).unwrap();
    std::fs::remove_dir_all(&c).unwrap();
    registry.watch_directory(other.to_str().unwrap()).unwrap();
    assert!(!registered_paths(&registry).contains(&c.join("system.journal")));

    std::fs::create_dir(&c).unwrap();
    registry.watch_directory(c.to_str().unwrap()).unwrap();
    let journal = c.join("user-1000.journal");
    std::fs::write(&journal, b"").unwrap();
    assert!(wait_until(&registry, &mut events, |paths| paths.contains(&journal)));
}
