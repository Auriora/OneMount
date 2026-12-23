# Nemo Extension for OneMount

This directory contains the Nemo file manager extension and related integration code for OneMount. It enables enhanced file manager support and D-Bus integration for OneDrive mounts.

# OneMount Nemo Extension

This extension adds file status indicators (emblems) to files and folders managed by OneMount in the Nemo file manager.

## Status Indicators

The extension shows the following status indicators:

- **Cloud** (emblem-synchronizing-offline): File exists in the cloud but not in local cache
- **Local** (emblem-default): File exists in the local cache
- **LocalModified** (emblem-synchronizing-locally-modified): File has been modified locally but not synced
- **Syncing** (emblem-synchronizing): File is currently being synchronized
- **Downloading** (emblem-downloads): File is currently being downloaded
- **OutOfSync** (emblem-important): File needs to be updated from OneDrive cloud
- **Error** (emblem-error): There was an error synchronizing the file
- **Conflict** (emblem-warning): There is a conflict between local and remote versions

## Mount and service discovery

Nemo supplies a local path. For a single mount the extension sends the path inside the mount to D-Bus and maps signals back to the local path. With multiple mounts it reads the file status xattr on each mount because the discovery file identifies just one service. A later file update retries discovery when the service starts late. See the [isolated desktop check](../../docs/4-testing/release-readiness.md#nemo-desktop-rehearsal).

## Installation

1. Make sure you have the required dependencies:
   ```
   sudo apt install nemo-python python3-gi python3-dbus
   ```

2. Copy the extension to the Nemo extensions directory:
   ```
   mkdir -p ~/.local/share/nemo-python/extensions/
   cp internal/nemo/src/nemo-onemount.py ~/.local/share/nemo-python/extensions/
   chmod +x ~/.local/share/nemo-python/extensions/nemo-onemount.py
   ```

3. Restart Nemo:
   ```
   nemo -q
   nemo
   ```

## Troubleshooting

If the extension doesn't work:

1. Check if the extension is loaded:
   ```
   nemo --quit
   nemo --debug
   ```
   Look for messages related to "nemo-onemount" in the output.

2. Verify that the extension has execute permissions:
   ```
   chmod +x ~/.local/share/nemo-python/extensions/nemo-onemount.py
   ```

3. Make sure you have the required dependencies installed:
   ```
   sudo apt install nemo-python python3-gi python3-dbus
   ```

4. Check if OneMount is properly mounted:
   ```
   mount | grep onemount
   ```

## Uninstallation

To remove the extension:
```
rm ~/.local/share/nemo-python/extensions/nemo-onemount.py
nemo -q
nemo
```