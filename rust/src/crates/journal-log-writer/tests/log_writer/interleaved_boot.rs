use super::*;
use journal_core::file::{Direction, EntryWriteOptions};

#[test]
fn log_preserves_monotonic_floor_for_interleaved_boots() {
    let boot_a = uuid::Uuid::from_bytes([0xa; 16]);
    let boot_b = uuid::Uuid::from_bytes([0xb; 16]);
    for (max_entries, reopen) in [(None, false), (Some(1), false), (Some(1), true)] {
        let dir = TempDir::new().unwrap();
        let mut config = test_config()
            .with_boot_id(boot_a)
            .with_strict_systemd_naming(true)
            .with_root_retention(true);
        if let Some(max_entries) = max_entries {
            config = config.with_rotation_policy(
                RotationPolicy::default().with_number_of_entries(max_entries),
            );
        }
        let mut log = Log::new(dir.path(), config.clone()).unwrap();
        append_boot(&mut log, Some(boot_a), 100, 1);
        append_boot(&mut log, Some(boot_b), 1, 2);
        if reopen {
            log.close().unwrap();
            log = Log::new(dir.path(), config).unwrap();
        }
        append_boot(&mut log, None, 20, 3);
        log.close().unwrap();

        let boot_payload = format!("_BOOT_ID={}", boot_a.simple());
        let mut found = false;
        for path in journal_file_paths(&dir) {
            verify_journalctl_file(&path);
            let file = JournalFile::<Mmap>::open(&File::from_path(&path).unwrap(), 4096).unwrap();
            let bytes = boot_payload.as_bytes();
            let Some(data) = file.find_data_offset(file.hash(bytes), bytes).unwrap() else {
                continue;
            };
            let entry = file
                .data_object_directed_partition_point(
                    data,
                    |offset| Ok(file.entry_ref(offset)?.header.monotonic < 101),
                    Direction::Forward,
                )
                .unwrap();
            if let Some(offset) = entry {
                let header = file.entry_ref(offset).unwrap().header;
                assert_eq!(
                    (header.seqnum, header.monotonic, header.boot_id),
                    (3, 101, *boot_a.as_bytes()),
                );
                found = true;
            }
        }
        assert!(
            found,
            "boot A seek after interleaving, limit={max_entries:?}, reopen={reopen}"
        );
    }
}

fn append_boot(log: &mut Log, boot: Option<uuid::Uuid>, monotonic: u64, sequence: u64) {
    let fields = [StructuredField::new(b"MESSAGE", b"boot ordering")];
    let timestamps = EntryTimestamps::default()
        .with_entry_realtime_usec(1_700_003_100_000_000 + sequence)
        .with_entry_monotonic_usec(monotonic);
    let options = EntryWriteOptions {
        boot_id: boot,
        ..EntryWriteOptions::default()
    };
    log.write_fields_with_options(&fields, timestamps, options)
        .unwrap();
}
