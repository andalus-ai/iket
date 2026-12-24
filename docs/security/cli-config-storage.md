# CLI configuration file safety

The Iket CLI stores context profiles in `~/.iket/cli-config.yaml`.

## Write behavior

CLI configuration updates are published atomically:

1. Serialize the complete YAML document in memory.
2. Create a temporary file in the same directory as the destination.
3. Restrict the temporary file to mode `0600`, write all bytes, and sync it.
4. Close the temporary file and rename it over the destination.
5. Sync the containing directory where supported by the operating system/filesystem.

The config directory is created with mode `0700` and its permissions are restricted to `0700` on save. The final config file is always published with mode `0600`, including when replacing a file that previously had broader permissions.

## Path validation

- The `.iket` config directory must be a real directory, not a symlink.
- The `cli-config.yaml` destination must be a regular file, not a symlink or special file.
- Loading reports filesystem read errors rather than silently treating them as an absent configuration.
- A missing config file remains a supported first-run state.

## Guarantees and limitations

A process interruption before the final rename leaves the previous config file intact; an interruption after rename leaves the new complete file visible. A same-directory rename avoids exposing a partially written YAML document.

This does not provide cross-process read/modify/write serialization or compare-and-swap. Two CLI processes that load the same version and then save independently can still overwrite each other's logical changes, even though each published file is complete. Avoid concurrent context mutations from separate CLI processes. A future revision/locking contract can address that separately.

Directory syncing depends on filesystem and operating-system support. Errors are returned rather than silently ignored.
