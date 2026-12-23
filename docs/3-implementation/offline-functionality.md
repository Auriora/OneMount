# Offline Functionality Documentation

## Overview

Cached content can remain available for reading and writing offline. A successful local operation can precede remote synchronization. The diagrams describe the intended flow. Recovery after interruption, repeated saves and concurrent edits still requires [verification](../specs/000-save-integrity/requirements.md).

Keep an independent copy of important edits until verified through OneDrive. If edits are missing, follow [emergency recovery](../guides/user/troubleshooting-guide.md#emergency-recovery).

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
4. **Delete Operations**: [Unlink](../../internal/fs/file_operations.go#L408) removes the local entry and cached content. It queues a remote deletion only for an online remote item.
5. **Move/Rename Operations**: OneMount attempts to record pending renames for later synchronization

### Cache Management

- **Content Cache**: File contents are stored in the local cache directory
- **Metadata Cache**: File and directory metadata is stored in the database
- **Change Tracking**: The upload queue and offline records track changes. Persistence errors can leave incomplete records.
- **Conflict Detection**: Checksums and timestamps are used to detect conflicts
- **Sync Manager**: Comprehensive synchronization with retry mechanisms
- **Conflict Resolver**: The [sync manager](../../internal/fs/sync_manager.go#L46) selects keep-both by default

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

When network connectivity is restored, the synchronization process follows these steps:

1. **Change Detection**: Identify all pending offline changes
2. **Conflict Analysis**: Check for server-side changes that conflict with local changes
3. **Upload Queue**: Queue local changes for upload to the server
4. **Batch Processing**: Process changes in batches to avoid overwhelming the server
5. **Verification**: Verify that all changes were successfully synchronized
6. **Cleanup**: Remove successfully synchronized changes from the pending queue

### Synchronization Sequence

```mermaid
sequenceDiagram
    participant FS as Filesystem
    participant DB as Database
    participant Queue as UploadQueue
    participant Graph as Microsoft Graph
    
    FS->>FS: Network Restored
    FS->>DB: GetOfflineChanges()
    DB-->>FS: List of Changes
    
    loop For Each Change
        FS->>Graph: Check Server State
        Graph-->>FS: Current Item State
        
        alt No Conflict
            FS->>Queue: QueueUpload(change)
            Queue->>Graph: Upload Change
            Graph-->>Queue: Success
            Queue->>DB: RemoveOfflineChange(change)
        else Conflict Detected
            FS->>FS: TriggerConflictResolution(change)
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

The [resolver](../../internal/fs/conflict_resolution.go#L141) supports last-writer-wins and keep-both. Rename delegates to keep-both. The sync manager defaults to keep-both.

### Conflict Resolution Process

When remote metadata and its parent are available, keep-both creates a conflict inode in memory before retaining local changes. This step alone cannot prove that both versions have durable content. Compare local and remote bytes independently. The resolver does not present an interactive choice or automatically merge document contents.

## User Feedback Mechanisms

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
