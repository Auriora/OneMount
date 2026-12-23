# 3. Specific Requirements

This section details the specific functional and non-functional requirements of the OneMount system.

## 3.1 Functional Requirements

### 3.1.1 Filesystem Operations

| ID                                  | Requirement                                                | Priority    | Rationale                                   |
|-------------------------------------|------------------------------------------------------------|-------------|---------------------------------------------|
| <a id="frFs001">**FR-FS-001**</a> | The system shall mount OneDrive as a native Linux filesystem using FUSE. | Must-have | Essential for providing filesystem access to OneDrive content. |
| <a id="frFs002">**FR-FS-002**</a> | The system shall support standard file operations (read, write, create, delete, rename). | Must-have | Basic functionality required for any filesystem. |
| <a id="frFs003">**FR-FS-003**</a> | The system shall support standard directory operations (list, create, delete, rename). | Must-have | Basic functionality required for any filesystem. |
| <a id="frFs004">**FR-FS-004**</a> | The system shall download files on-demand when accessed rather than syncing all files. | Must-have | Core feature that differentiates OneMount from traditional sync clients. |
| <a id="frFs005">**FR-FS-005**</a> | The system shall cache file metadata to improve performance. | Must-have | Necessary for acceptable performance with remote storage. |
| <a id="frFs006">**FR-FS-006**</a> | The system shall handle file conflicts between local and remote changes. | Should-have | Prevents data loss when conflicts occur. |
| <a id="frFs007">**FR-FS-007**</a> | The system shall cache thumbnails for quick file previews. | Should-have | Improves user experience by providing fast access to file previews without downloading the entire file. |
| <a id="frFs008">**FR-FS-008**</a> | The system shall use Microsoft Graph API's direct thumbnail endpoint to retrieve thumbnails without downloading the original file. | Should-have | Optimizes performance and reduces bandwidth usage by retrieving thumbnails directly from the API. |
| <a id="frFs009">**FR-FS-009**</a> | The system shall use subscription-based change notifications to receive real-time updates from OneDrive. | Should-have | Improves performance and reduces API calls by receiving push notifications instead of polling for changes. |

#### Document save acceptance

The following criteria refine FR-FS-002, FR-FS-006, FR-OFF-004 and NFR-REL-002/003 for regular documents. Maintainers must update the [journal design](../../2-architecture/software-design-specification.md#document-save-journal) and [recovery checks](../../4-testing/manual-crash-recovery-testing.md) when changing this contract.

| ID | Required behavior |
|---|---|
| FR-SAVE-001 | Surface write, short write, sync, journal admission and close failures to the caller. A subsequent resize or successful close must not conceal a failed write. |
| FR-SAVE-002 | Acknowledge a dirty flush or fsync only after committing recoverable bytes and replay intent locally, online or offline. After process exit, restore the latest acknowledged revision unless explicitly discarded or superseded. |
| FR-SAVE-003 | Keep later edits pending when an earlier upload completes. Only verified completion of the current revision may mark the file synchronized. |
| FR-SAVE-004 | Preserve the original or committed successor across interrupted temporary-file replacement. Keep an unconfirmed remote operation visible and recoverable. |
| FR-SAVE-005 | Reopen and copy the latest local edit despite stale metadata, conflicting changes or cache pressure. Protect pending bytes from hydration and eviction. Preserve a competing remote version separately. |
| FR-SAVE-006 | Qualify document editing with real DOCX and XLSX saves, editor close and reopen, external copies and independent cloud downloads. Verify the unique edit and compare full bytes. On injected failure, inspect the editor response and verify the prior recoverable version. |

A successful write accepts bytes for staging. Local acknowledgement and cloud confirmation are separate events. The [qualification record](../../updates/2026-12-23-save-review.md) identifies which paths were exercised.

#### Save recovery acceptance

These requirements extend the [document save contract](#document-save-acceptance) and [UC-FS-003](4-use-cases.md#L57). The [recovery guide](../../4-testing/manual-crash-recovery-testing.md#inspect-a-stopped-cache) describes operator actions.

| ID | Required behavior |
|---|---|
| FR-REC-001 | Keep the failed generation and verified bytes after bounded retries. Resume a transfer only after checking owner, generation, expiry, remote base and accepted range. |
| FR-REC-002 | Reconcile interrupted publication. Preserve ambiguous work for recovery. Quarantine legacy checkpoints without issuing remote operations and refuse unknown journal versions. |
| FR-REC-003 | Isolate authentication errors to the affected account. Respect server retry delays and preserve concurrent edits on reconnect. |
| FR-REC-004 | Expose pending, offline, failed, conflicting and confirmed saves across restart. Notify the user and offer private export, retry and explicit conflict resolution. Preserve the local name and a verified timestamped remote copy until resolution. |
| FR-REC-005 | Detect active workers without progress, cancel affected requests and preserve diagnostics and pending bytes. Idle mounts must stay healthy. |
| FR-REC-006 | Keep optional history disabled by default. Rotate confirmed snapshots within quota and restore by account and generation as a new save. Never displace pending work. |

#### Resource pressure acceptance

Queue document references and bound transfer buffers per mount and process. Preserve foreground capacity. Refuse unsafe writes with ENOSPC before consuming the cache reserve. Keep the last acknowledged revision recoverable through eviction, interruption and restart. Distinguish observed exits from suspected causes. Bound mutation admission and report stalled shutdown. See the [local evidence](../../updates/2026-12-23-resource-pressure.md).

Production writing requires the [live qualification](../../4-testing/resource-pressure-qualification.md) across supported account types, reviewed R004 findings and a signed rollback and release disposition. This gate remains open.

### 3.1.2 Authentication

| ID                                  | Requirement                                                | Priority    | Rationale                                   |
|-------------------------------------|------------------------------------------------------------|-------------|---------------------------------------------|
| <a id="frAuth001">**FR-AUTH-001**</a> | The system shall authenticate with Microsoft accounts using OAuth 2.0. | Must-have | Required for secure access to OneDrive resources. |
| <a id="frAuth002">**FR-AUTH-002**</a> | The system shall securely store authentication tokens. | Must-have | Prevents unauthorized access to user data. |
| <a id="frAuth003">**FR-AUTH-003**</a> | The system shall automatically refresh authentication tokens when they expire. | Must-have | Ensures uninterrupted service without requiring frequent re-authentication. |
| <a id="frAuth004">**FR-AUTH-004**</a> | The system shall support re-authentication when refresh tokens are invalid. | Must-have | Necessary for handling token revocation or expiration. |

### 3.1.3 Offline Functionality

| ID                                  | Requirement                                                | Priority    | Rationale                                   |
|-------------------------------------|------------------------------------------------------------|-------------|---------------------------------------------|
| <a id="frOff001">**FR-OFF-001**</a> | The system shall provide access to previously accessed files when offline. | Must-have | Essential for usability when network connectivity is unavailable. |
| <a id="frOff002">**FR-OFF-002**</a> | The system shall cache file content for offline access. | Must-have | Required to enable offline functionality. |
| <a id="frOff003">**FR-OFF-003**</a> | The system shall automatically detect network connectivity changes. | Should-have | Improves user experience by adapting to connectivity changes. |
| <a id="frOff004">**FR-OFF-004**</a> | The system shall synchronize changes made offline when connectivity is restored. | Should-have | Ensures data consistency after offline operations. |

### 3.1.4 User Interface

| ID                                  | Requirement                                                | Priority    | Rationale                                   |
|-------------------------------------|------------------------------------------------------------|-------------|---------------------------------------------|
| <a id="frUi001">**FR-UI-001**</a> | The system shall provide a command-line interface for mounting and configuration. | Must-have | Essential for basic operation and scripting. |
| <a id="frUi002">**FR-UI-002**</a> | The system shall provide a graphical user interface for mounting and configuration. | Should-have | Improves usability for non-technical users. |
| <a id="frUi003">**FR-UI-003**</a> | The system shall display file status and synchronization information. | Should-have | Helps users understand the state of their files. |
| <a id="frUi004">**FR-UI-004**</a> | The system shall provide system tray integration for status indication. | Could-have | Provides convenient access to status information. |

### 3.1.5 Statistics and Analysis

| ID                                  | Requirement                                                | Priority    | Rationale                                   |
|-------------------------------------|------------------------------------------------------------|-------------|---------------------------------------------|
| <a id="frStat001">**FR-STAT-001**</a> | The system shall provide a statistics command to analyze OneDrive content metadata. | Should-have | Enables users to understand their OneDrive content without mounting. |
| <a id="frStat002">**FR-STAT-002**</a> | The system shall analyze file type distribution in the statistics command. | Should-have | Helps users understand what types of files are stored in OneDrive. |
| <a id="frStat003">**FR-STAT-003**</a> | The system shall analyze directory depth statistics in the statistics command. | Should-have | Provides insights into the folder structure complexity. |
| <a id="frStat004">**FR-STAT-004**</a> | The system shall analyze file size distribution in the statistics command. | Should-have | Helps users identify large files consuming storage space. |
| <a id="frStat005">**FR-STAT-005**</a> | The system shall analyze file age information in the statistics command. | Should-have | Enables users to identify old files that may be candidates for archiving or deletion. |

### 3.1.6 Integration with External Systems

| ID                                  | Requirement                                                | Priority    | Rationale                                   |
|-------------------------------------|------------------------------------------------------------|-------------|---------------------------------------------|
| <a id="frInt001">**FR-INT-001**</a> | The system shall provide a D-Bus interface for file status updates. | Should-have | Enables real-time status updates without polling. |
| <a id="frInt002">**FR-INT-002**</a> | The system shall expose methods for getting file status through the D-Bus interface. | Should-have | Allows applications to query file status efficiently. |
| <a id="frInt003">**FR-INT-003**</a> | The system shall emit signals for file status changes through the D-Bus interface. | Should-have | Enables applications to receive real-time notifications. |
| <a id="frInt004">**FR-INT-004**</a> | The system shall integrate with the Nemo file manager to display OneDrive in the sidebar. | Could-have | Improves user experience for Nemo file manager users. |
| <a id="frInt005">**FR-INT-005**</a> | The system shall display file status icons in the Nemo file manager. | Could-have | Helps users understand file status visually. |
| <a id="frInt006">**FR-INT-006**</a> | The system shall fall back to extended attributes if D-Bus is not available. | Should-have | Ensures compatibility with existing applications. |

### 3.1.7 Developer Tools

| ID                                  | Requirement                                                | Priority    | Rationale                                   |
|-------------------------------------|------------------------------------------------------------|-------------|---------------------------------------------|
| <a id="frDev001">**FR-DEV-001**</a> | The system shall provide a method logging framework for debugging. | Should-have | Improves debugging capabilities for developers. |
| <a id="frDev002">**FR-DEV-002**</a> | The system shall log method entry and exit with parameters and return values. | Should-have | Enables detailed analysis of method execution. |
| <a id="frDev003">**FR-DEV-003**</a> | The system shall include execution duration in method logs. | Should-have | Helps identify performance bottlenecks. |

## 3.2 Non-Functional Requirements

### 3.2.1 Performance

| ID                                  | Requirement                      | Priority    | Rationale                                   |
|-------------------------------------|----------------------------------|-------------|---------------------------------------------|
| <a id="nfrPerf001">**NFR-PERF-001**</a> | The system shall minimize network requests to improve performance. | Must-have | Reduces latency and bandwidth usage. |
| <a id="nfrPerf002">**NFR-PERF-002**</a> | The system shall use concurrent operations where appropriate. | Should-have | Improves performance for multiple file operations. |
| <a id="nfrPerf003">**NFR-PERF-003**</a> | The system shall implement efficient caching to reduce API calls. | Must-have | Reduces latency and improves user experience. |
| <a id="nfrPerf004">**NFR-PERF-004**</a> | The system shall support chunked downloads for large files. | Must-have | Enables handling of large files efficiently. |

### 3.2.2 Security

| ID                                  | Requirement                    | Priority    | Rationale                                   |
|-------------------------------------|--------------------------------|-------------|---------------------------------------------|
| <a id="nfrSec001">**NFR-SEC-001**</a> | The system shall store authentication tokens with appropriate file permissions. | Must-have | Prevents unauthorized access to tokens. |
| <a id="nfrSec002">**NFR-SEC-002**</a> | The system shall use HTTPS for all API communications. | Must-have | Ensures secure transmission of data. |
| <a id="nfrSec003">**NFR-SEC-003**</a> | The system shall not expose authentication tokens to non-privileged users. | Must-have | Prevents token theft and unauthorized access. |

### 3.2.3 Usability

| ID                                  | Requirement                    | Priority    | Rationale                                   |
|-------------------------------------|--------------------------------|-------------|---------------------------------------------|
| <a id="nfrUse001">**NFR-USE-001**</a> | The system shall provide clear error messages. | Should-have | Helps users understand and resolve issues. |
| <a id="nfrUse002">**NFR-USE-002**</a> | The system shall integrate with the Linux desktop environment. | Should-have | Provides a seamless user experience. |
| <a id="nfrUse003">**NFR-USE-003**</a> | The system shall provide documentation for installation and usage. | Must-have | Enables users to effectively use the system. |

### 3.2.4 Reliability

| ID                                  | Requirement                      | Priority    | Rationale                                   |
|-------------------------------------|----------------------------------|-------------|---------------------------------------------|
| <a id="nfrRel001">**NFR-REL-001**</a> | The system shall handle network errors and retry operations. | Must-have | Ensures robustness in unreliable network conditions. |
| <a id="nfrRel002">**NFR-REL-002**</a> | The system shall recover gracefully from crashes. | Should-have | Prevents data loss and improves user experience. |
| <a id="nfrRel003">**NFR-REL-003**</a> | The system shall maintain data integrity during synchronization. | Must-have | Prevents corruption or loss of user data. |
| <a id="nfrRel004">**NFR-REL-004**</a> | The system shall handle API rate limiting gracefully. | Should-have | Prevents service disruption due to API limitations. |
| <a id="nfrRel005">**NFR-REL-005**</a> | The system shall use QuickXORHash for file integrity verification. | Must-have | Ensures file integrity by using Microsoft's recommended hashing algorithm for OneDrive. |

### 3.2.5 Maintainability

| ID                                  | Requirement                          | Priority    | Rationale                                   |
|-------------------------------------|------------------------------------|-------------|---------------------------------------------|
| <a id="nfrMnt001">**NFR-MNT-001**</a> | The system shall follow Go's standard project layout. | Should-have | Improves code organization and maintainability. |
| <a id="nfrMnt002">**NFR-MNT-002**</a> | The system shall include comprehensive test coverage. | Should-have | Ensures code quality and facilitates future changes. |
| <a id="nfrMnt003">**NFR-MNT-003**</a> | The system shall use structured logging for debugging. | Should-have | Facilitates troubleshooting and monitoring. |
| <a id="nfrMnt004">**NFR-MNT-004**</a> | The system shall document public APIs with godoc-compatible comments. | Should-have | Improves code understanding and maintainability. |
