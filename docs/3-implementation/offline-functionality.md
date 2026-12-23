# Offline Functionality Documentation

## Overview

A successful dirty flush or fsync commits the local document and its replay record. OneDrive may still have the previous version. Keep an independent copy of important edits until a separate download confirms the change. If an editor reports a save error, save under a different name outside the mount before closing it.

For missing edits or a failed restart, [preserve the stopped instance cache](../4-testing/manual-crash-recovery-testing.md#protect-the-original). The [journal design](../2-architecture/software-design-specification.md#document-save-journal) defines the current regular-file path. The diagrams below summarize connectivity and legacy processing. Maintainers should review this guide whenever acknowledgement, conflict handling or replay changes.

## State Transition Diagrams

### Network Connectivity States

```mermaid
graph TD
    A[Online] -->|Network Lost| B[Offline]
    B -->|Network Restored| A
    A -->|Manual Offline| C[Manual Offline]
    C -->|Manual Online| A
    B -->|Manual Online| A
    
    A --> A1[Normal Operations]
    B --> B1[Cached Operations]
    C --> C1[Cached Operations]
    
    A1 --> A2[Real-time Sync]
    B1 --> B2[Local Cache]
    C1 --> C2[Local Cache]
```

### Filesystem Operation States

```mermaid
stateDiagram-v2
    [*] --> Online
    Online --> Offline : Network Lost
    Offline --> Online : Network Restored
    
    state Online {
        [*] --> ReadWrite
        ReadWrite --> Syncing : File Modified
        Syncing --> ReadWrite : Sync Complete
        Syncing --> Error : Sync Failed
        Error --> ReadWrite : Retry Success
    }
    
    state Offline {
        [*] --> CachedReadWrite
        CachedReadWrite --> PendingSync : File Modified
        PendingSync --> CachedReadWrite : Change Cached
    }
    
    Offline --> Synchronizing : Network Restored
    Synchronizing --> Online : Sync Complete
    Synchronizing --> ConflictResolution : Conflicts Detected
    ConflictResolution --> Online : Conflicts Resolved
```

## Offline Mode Behavior

### File Operations in Offline Mode

When the filesystem is in offline mode, the following behaviors apply:

1. **Read Operations**: Files are served from the local cache if available
2. **Write Operations**: Changes are cached locally and marked for synchronization
3. **Create Operations**: New files/directories are created locally and marked for upload
4. **Delete operations** can cancel a newly created local file before transfer. Pending remote-backed files, replacements, conflicts and active uploads can return EBUSY. Offline removal of a clean file does not establish that it was deleted remotely.
5. **File replacement** records the destination name and recovery intent before changing the local mapping. Directory moves use separate tracking.

### Cache management

A dirty file takes precedence over remote cache validation. Cleanup skips protected content. If working bytes disappear, the journal can restore a matching committed edit. A newer unsaved edit cannot safely be reconstructed from an older snapshot. A read may fail in that situation. Preserve the cache for recovery.

The instance database, working content and immutable snapshots need space together. Never remove individual files to clear a pending status. A successful local commit does not guarantee storage for the next save.

## Network Connectivity Detection

### Detection Mechanisms

1. **Passive Detection**: Monitors API call failures for network error patterns
2. **Active Detection**: Periodic connectivity checks to Microsoft Graph endpoints
3. **Error Pattern Analysis**: Enhanced error pattern matching for offline conditions

### Detection Process

```mermaid
sequenceDiagram
    participant App as Application
    participant Monitor as NetworkStateMonitor
    participant Checker as ConnectivityChecker
    participant Feedback as FeedbackManager
    
    App->>Monitor: StartMonitoring()
    Monitor->>Checker: ForceCheck()
    Checker->>Checker: HTTP Request to Graph
    Checker-->>Monitor: Connection Status
    
    alt Network State Changed
        Monitor->>Feedback: NotifyConnected/Disconnected()
        Feedback->>App: User Notification
        Monitor->>App: Callback(newState, oldState)
    end
    
    Monitor->>Monitor: Schedule Next Check
```

### Network Error Patterns

The system recognizes the following patterns as offline conditions:

- `no such host`
- `network is unreachable`
- `connection refused`
- `connection timed out`
- `dial tcp`
- `context deadline exceeded`
- `no route to host`
- `network is down`
- `temporary failure in name resolution`
- `operation timed out`

## Synchronization Process

### Offline to Online Transition

When online, the upload manager scans journal heads. The current head remains pending through transfer. A late completion cannot clear a newer generation. A failed transfer can leave a local edit pending after the editor has closed. A verified current upload clears its journal record. Legacy offline changes and directory mutations follow separate paths.

### Recovery after an error

An upload stops after three failed attempts. A rejected request, stalled worker or authentication failure can stop sooner. Transient errors back off. A server retry delay takes precedence over a shorter local delay. An authentication failure pauses the affected mount. Restore access for that account before retrying and remounting. Confirmed means that the service acknowledged that generation. Check for any later pending entry.

Existing status clients continue to receive LocalModified, Syncing, Error, Conflict or Local. Desktop warnings use the session notification service when available. They omit paths and document contents. The stopped-cache listing distinguishes offline, interrupted and pending saves even without desktop integration. See the [recovery runbook](../4-testing/manual-crash-recovery-testing.md#inspect-a-stopped-cache).

| Mount environment variable | Default | Effect |
|---|---|---|
| `ONEMOUNT_STALL_TIMEOUT` | `5m` | Maximum interval without worker progress. A timeout cancels the request and records a private `last-stall.txt`. Investigate before manually restarting. |
| `ONEMOUNT_HISTORY_BYTES` | `0` | Optional per-instance confirmed history quota in bytes. Zero stops adding versions and preserves existing history. New eligible confirmations rotate older history. Pending snapshots, conflict copies and backups require separate space. |
| `ONEMOUNT_TRANSFER_MIB` | `64` | Per-mount transfer allowance in MiB, at least 24 and at most the process ceiling. |
| `ONEMOUNT_PROCESS_TRANSFER_MIB` | `128` | Shared ceiling in MiB. Mounts within a process must agree. |
| `ONEMOUNT_RESERVE_MIB` | `64` | Positive free space floor in MiB on the cache device. |
| `ONEMOUNT_MUTATION_WORKERS` | `2` | From 1 to 64 workers with a 128-entry queue. |
| `ONEMOUNT_WORKER_SHUTDOWN` | existing component timeouts | Positive duration such as `2s` for worker drain. |

The limits are provisional. They do not cap total RSS. On ENOSPC, save the open edit to another device, preserve the stopped cache, free unrelated storage and verify a new save. Never clear pending snapshots to make room. See [pressure qualification](../4-testing/resource-pressure-qualification.md).

### Synchronization sequence

```mermaid
sequenceDiagram
    participant App as Editor
    participant FS as OneMount
    participant Cache as Local journal
    participant Graph as OneDrive
    App->>FS: Dirty flush or fsync
    FS->>Cache: Sync snapshot and commit generation
    alt Local failure
        FS-->>App: Return error
    else Committed
        FS-->>App: Local save acknowledged
        FS->>Graph: Conditional transfer when online
        alt Confirmed current generation
            FS->>Cache: Clear committed head
        else Newer edit or failed transfer
            FS->>Cache: Retain pending generation
        else Competing revision
            FS->>Cache: Record conflict and pause
        end
    end
```

## Conflict Resolution

### Conflict Types

1. **Content Conflicts**: Local and server versions of a file have different content
2. **Metadata Conflicts**: File properties (name, location) differ between local and server
3. **Existence Conflicts**: File exists locally but was deleted on server, or vice versa
4. **Parent Conflicts**: Parent directory was moved or deleted on server

### Resolution Strategies

For journalled saves, remote changes pause publication. If the remote file can be verified, OneMount records a timestamped conflict copy in the private recovery store. The working document keeps its original name. Use [the recovery commands](../4-testing/manual-crash-recovery-testing.md#inspect-a-stopped-cache) to export and compare both versions. If the remote item was deleted or cannot be verified, preserve the local export and investigate before reconnecting.

For legacy changes, the [resolver](../../internal/fs/conflict_resolution.go#L141) supports last-writer-wins and keep-both. Rename delegates to keep-both. The sync manager defaults to keep-both.

### Conflict Resolution Process

When remote metadata and its parent are available, keep-both creates a conflict inode in memory before retaining local changes. This step alone cannot prove that both versions have durable content. Compare local and remote bytes independently. The resolver does not present an interactive choice or automatically merge document contents.

## User Feedback Mechanisms

A locally modified or syncing file still needs confirmation. An error or conflict requires attention. Desktop notifications vary by integration. The following channels are informational and cannot establish that the current generation reached OneDrive.

### Feedback Levels

1. **None**: No user notifications
2. **Basic**: Simple connectivity status messages
3. **Detailed**: Comprehensive network and sync information

### Feedback Channels

1. **Logging**: All network state changes are logged
2. **Callbacks**: Application can register for network state callbacks
3. **Status Updates**: Periodic status information for monitoring tools

### Notification Types

- **Network Connected**: Connectivity restored notification
- **Network Disconnected**: Connectivity lost notification  
- **Sync Started**: Synchronization process initiated
- **Sync Completed**: All changes successfully synchronized
- **Conflicts Detected**: Manual intervention required
- **Sync Failed**: Synchronization errors occurred

## Configuration Options

See [Config](../../cmd/common/config.go) for supported YAML fields. Cache expiration and the cleanup interval use `cacheExpiration` (days) and `cacheCleanupInterval` (hours). The sync manager selects the conflict strategy internally. The application does not expose an offline queue limit or conflict policy in this configuration.

## API Reference

### Network State Monitoring

```go
// Create and start network monitoring
monitor := graph.NewNetworkStateMonitor()
monitor.AddCallback(func(connected bool, previousState bool) {
    if connected {
        log.Println("Network restored")
    } else {
        log.Println("Network lost")
    }
})
monitor.StartMonitoring()

// Check current state
isConnected := monitor.GetCurrentState()
```

### Feedback Management

```go
// Add custom feedback handler
feedbackManager := graph.GetGlobalFeedbackManager()
feedbackManager.AddHandler(&MyCustomHandler{})

// Create logging handler with detailed feedback
handler := graph.NewLoggingFeedbackHandler(graph.FeedbackLevelDetailed)
feedbackManager.AddHandler(handler)
```

### Offline Operations

```go
// Set filesystem to offline mode
filesystem.SetOfflineMode(fs.OfflineModeReadWrite)

// Check if filesystem is offline
isOffline := filesystem.IsOffline()

// Process pending offline changes
filesystem.ProcessOfflineChanges()

// Get file status
status := filesystem.GetFileStatus(fileID)
```
