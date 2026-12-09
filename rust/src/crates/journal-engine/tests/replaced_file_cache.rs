//! A cached index describes the file it was built from; a different file
//! later at the same path must be indexed on its own (PR #31 review).

use journal_core::file::{JournalFile, JournalFileOptions, JournalWriter, MmapMut};
use journal_engine::{
    Facets, FileIndexCacheBuilder, FileIndexKey, IndexingLimits, QueryTimeRange,
    batch_compute_file_indexes,
};
use journal_registry::{File, Monitor, Registry};
use std::path::Path;
use std::time::{Duration, Instant};
use tokio_util::sync::CancellationToken;
use uuid::Uuid;

/// Writes an offline archived journal with `rows` entries to `path`.
fn write_journal(path: &Path, sequence: u128, rows: u64) {
    let file = File::from_path(path).unwrap();
    let machine = Uuid::from_u128(1);
    let mut journal = JournalFile::<MmapMut>::create(
        &file,
        JournalFileOptions::new(machine, Uuid::from_u128(2), Uuid::from_u128(sequence)),
    )
    .unwrap();
    let mut writer = JournalWriter::new(&mut journal, 1, Uuid::from_u128(2)).unwrap();
    for row in 1..=rows {
        writer
            .add_entry(&mut journal, &[b"MESSAGE=row"], row * 1_000_000, row)
            .unwrap();
    }
    journal.sync().unwrap();
    drop(writer);
    drop(journal);
    // Offline, so the cached index counts as fresh indefinitely.
    let mut bytes = std::fs::read(path).unwrap();
    bytes[16] = 0;
    std::fs::write(path, bytes).unwrap();
}

async fn entries(
    cache: &journal_engine::FileIndexCache,
    registry: &Registry,
    key: &FileIndexKey,
) -> usize {
    let responses = batch_compute_file_indexes(
        cache,
        registry,
        vec![key.clone()],
        &QueryTimeRange::new(0, 20).unwrap(),
        CancellationToken::new(),
        IndexingLimits::default(),
        None,
    )
    .await
    .unwrap();
    responses[0].1.total_entries()
}

#[tokio::test(flavor = "current_thread")]
async fn replaced_file_is_not_served_from_the_old_files_cached_index() {
    let temp = tempfile::tempdir().unwrap();
    let directory = temp.path().join(Uuid::from_u128(1).simple().to_string());
    std::fs::create_dir_all(&directory).unwrap();
    let path = directory.join(format!(
        "system@{}-0000000000000001-00000000000f4240.journal",
        Uuid::from_u128(3).simple()
    ));
    write_journal(&path, 3, 14);

    let (monitor, mut events) = Monitor::new().unwrap();
    let registry = Registry::new(monitor);
    registry
        .watch_directory(directory.to_str().unwrap())
        .unwrap();
    let file = File::from_path(&path).unwrap();
    let key = FileIndexKey::new(&file, &Facets::new(&["MESSAGE".to_owned()]), None);
    let cache = FileIndexCacheBuilder::new()
        .with_memory_capacity(4)
        .without_disk_cache()
        .build()
        .await
        .unwrap();
    assert_eq!(entries(&cache, &registry, &key).await, 14);
    let before = registry.file_identity(&file);

    // Replace the file atomically, as a copy or a rewrite would.
    // Staged next to it under another journal name, as rsync does; a file
    // moved in from outside the tree is a one-sided rename the registry
    // does not track yet (SOW-0186).
    let staging = directory.join(format!(
        "system@{}-0000000000000001-00000000000f4240.journal",
        Uuid::from_u128(4).simple()
    ));
    write_journal(&staging, 4, 3);
    std::fs::rename(&staging, &path).unwrap();
    let deadline = Instant::now() + Duration::from_secs(5);
    while registry.file_identity(&file) == before && Instant::now() < deadline {
        match events.try_recv() {
            Ok(event) => registry.process_event(event).unwrap(),
            Err(_) => std::thread::sleep(Duration::from_millis(10)),
        }
    }
    assert_ne!(
        registry.file_identity(&file),
        before,
        "replacement not registered"
    );

    assert_eq!(entries(&cache, &registry, &key).await, 3);
    cache.close().await.unwrap();
}
