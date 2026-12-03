//! Watches and unwatches follow what a directory scan and notify watch can
//! reach: late index updates, nested symlinks and `..` paths.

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
fn unwatching_symlinked_child_forgets_its_files_under_watched_parent() {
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

    // The parent's scan does not follow the symlink, so nothing covers it.
    assert!(!registered_paths(&registry).contains(&link.join("system.journal")));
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
