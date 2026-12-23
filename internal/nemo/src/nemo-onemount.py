#!/usr/bin/python3

import gi
gi.require_version('Nemo', '3.0')
from gi.repository import Nemo, GObject, Gio, GLib
import os
import time
from functools import partial
import dbus
import dbus.mainloop.glib

# Nemo loads provider classes found at module scope. Do not expose a bare
# interface alias here, since the loader will try to instantiate it.
class OneMountExtension(GObject.GObject, Nemo.InfoProvider, Nemo.MenuProvider):
    def __init__(self):
        # Initialize D-Bus main loop (best-effort)
        try:
            dbus.mainloop.glib.DBusGMainLoop(set_as_default=True)
        except Exception:
            pass

        # Connect to D-Bus (best-effort)
        try:
            self.bus = dbus.SessionBus()
        except Exception:
            self.bus = None
        self.dbus_proxy = None
        self._signals_connected = False
        self._retry_after = 0
        if self.bus is not None:
            try:
                self.bus.add_signal_receiver(
                    self._owner_changed, signal_name='NameOwnerChanged',
                    dbus_interface='org.freedesktop.DBus', bus_name='org.freedesktop.DBus'
                )
            except Exception:
                pass
        try:
            self.connect_to_dbus()
        except Exception:
            self.dbus_proxy = None

        # Set up signal handlers for file status changes
        self.file_status_cache = {}
        try:
            self.setup_dbus_signals()
        except Exception:
            pass

        # Get list of OneMount mount points
        self.onemount_mounts = self._get_onemount_mounts() or []

    def _owner_changed(self, name, old, new):
        if not name.startswith('org.onemount.FileStatus.'):
            return
        self.dbus_proxy = None
        self._retry_after = 0
        self._mounts_cache_ts = 0
        # The owner notification can precede publication of the discovery file.
        GLib.timeout_add(100, self._refresh_after_restart)

    def _refresh_after_restart(self):
        self.onemount_mounts = self._get_cached_onemount_mounts(ttl_s=0)
        self.connect_to_dbus()
        self.setup_dbus_signals()
        for path in list(self.file_status_cache):
            self._invalidate(Gio.File.new_for_path(path))
        return False

    def _discover_dbus_service_name(self):
        """Discover the D-Bus service name from the service name file"""
        service_name_file = '/tmp/onemount-dbus-service-name'
        try:
            with open(service_name_file, 'r') as f:
                service_name = f.read().strip()
                if service_name:
                    return service_name
        except (FileNotFoundError, IOError):
            # File doesn't exist or can't be read, fall back to base name
            pass
        # Fall back to base service name (without unique suffix)
        return 'org.onemount.FileStatus'

    def connect_to_dbus(self):
        """Connect to the OneMount D-Bus service"""
        if not getattr(self, 'bus', None):
            self.dbus_proxy = None
            return
        try:
            # Discover the actual service name (may include unique suffix)
            service_name = self._discover_dbus_service_name()
            self.dbus_proxy = self.bus.get_object(
                service_name,
                '/org/onemount/FileStatus'
            )
            print(f"Connected to OneMount D-Bus service: {service_name}")
        except Exception as e:
            # Silently handle the case when the D-Bus service is not available
            # This is expected when onemount is not running or D-Bus service is not registered
            print(f"Failed to connect to D-Bus service: {e}")
            self.dbus_proxy = None

    def setup_dbus_signals(self):
        """Set up D-Bus signal handlers for file status changes"""
        if self._signals_connected or self.dbus_proxy is None or not getattr(self, 'bus', None):
            return

        try:
            self.bus.add_signal_receiver(
                self._on_file_status_changed,
                dbus_interface='org.onemount.FileStatus',
                signal_name='FileStatusChanged'
            )
            self._signals_connected = True
        except Exception:
            # Silently handle the case when the D-Bus signal handler cannot be set up
            # This is expected when onemount is not running or D-Bus service is not registered
            pass

    def _on_file_status_changed(self, path, status):
        """Handle file status change signals from D-Bus"""
        # Signals carry paths relative to the sending filesystem. The shared
        # service-name file cannot identify a sender across multiple mounts.
        if len(self.onemount_mounts) > 1:
            return
        if self.onemount_mounts:
            path = os.path.join(self.onemount_mounts[0], path.lstrip("/"))
        self.file_status_cache[path] = status

        # Request Nemo to refresh the file's emblems
        try:
            location = Gio.File.new_for_path(path)
            self._invalidate(location)
        except Exception as e:
            print(f"Error refreshing file emblems: {e}")

    @staticmethod
    def _invalidate(location):
        info = Nemo.FileInfo.lookup(location)
        if info is not None:
            info.invalidate_extension_info()

    def _get_onemount_mounts(self):
        """Get list of OneMount mount points"""
        mounts = []
        try:
            # Check if there are any mounted onemount filesystems
            with open('/proc/mounts', 'r') as f:
                for line in f:
                    fields = line.split()
                    if len(fields) >= 3 and fields[2] == 'fuse.onemount':
                        mounts.append(fields[1].replace(r'\040', ' ').replace(r'\011', '\t')
                                      .replace(r'\012', '\n').replace(r'\134', '\\'))
        except Exception as e:
            print(f"Error getting OneMount mounts: {e}")
        return mounts

    def _get_cached_onemount_mounts(self, ttl_s: int = 5):
        """Return cached OneMount mounts, refreshing only if TTL expired."""
        try:
            now = time.time()
            last = getattr(self, '_mounts_cache_ts', 0)
            if not hasattr(self, '_mounts_cache') or (now - last) > ttl_s:
                self._mounts_cache = self._get_onemount_mounts()
                self._mounts_cache_ts = now
            return getattr(self, '_mounts_cache', []) or []
        except Exception as e:
            # Be defensive: on error, return current known list
            print(f"Error caching OneMount mounts: {e}")
            return getattr(self, 'onemount_mounts', [])

    def _is_in_onemount(self, path: str) -> bool:
        """Return True if path is inside any known OneMount mount point."""
        if not path:
            return False
        mounts = getattr(self, 'onemount_mounts', None) or []
        for mount in mounts:
            mount_normalized = mount.rstrip('/')
            if path == mount_normalized or path.startswith(mount_normalized + '/'):
                return True
        return False

    # ===== Context menu (Nemo.MenuProvider) =====
    def get_file_items(self, window, files):
        """Provide context menu items for selected files within OneMount mounts.

        Returns a list of Nemo.MenuItem or None.
        """
        try:
            paths = []
            for f in files or []:
                loc = f.get_location()
                if loc is None:
                    return None
                p = loc.get_path()
                if not self._is_in_onemount(p):
                    return None
                paths.append(p)

            if not paths:
                return None

            item = Nemo.MenuItem(
                name='OneMount::RefreshSelectedEmblems',
                label='OneMount: Refresh status emblems',
                tip='Refresh OneMount status emblems for selected items',
                icon='view-refresh'
            )
            # Pass the paths to the handler via functools.partial
            item.connect('activate', partial(self._action_refresh_emblems_for_paths, paths=paths))
            return [item]
        except Exception as e:
            # Be defensive: any errors should not break Nemo
            print(f"Error building file items: {e}")
            return None

    def get_background_items(self, window, current_folder):
        """Provide context menu items for the background of a folder within OneMount mounts."""
        try:
            loc = current_folder.get_location() if current_folder else None
            path = loc.get_path() if loc else None
            if not self._is_in_onemount(path):
                return None

            item = Nemo.MenuItem(
                name='OneMount::RefreshFolderEmblems',
                label='OneMount: Refresh folder emblems',
                tip='Refresh OneMount status emblems for items in this folder',
                icon='view-refresh'
            )
            item.connect('activate', partial(self._action_refresh_folder, folder_path=path))
            return [item]
        except Exception as e:
            print(f"Error building background items: {e}")
            return None

    def _action_refresh_emblems_for_paths(self, menu, paths):
        """Clear cached status and request emblem refresh for given file paths."""
        for p in paths:
            try:
                self.file_status_cache.pop(p, None)
                location = Gio.File.new_for_path(p)
                self._invalidate(location)
            except Exception as e:
                print(f"Error refreshing emblem for {p}: {e}")

    def _action_refresh_folder(self, menu, folder_path: str):
        """Refresh the folder itself (simple, non-recursive for safety)."""
        try:
            self.file_status_cache.pop(folder_path, None)
            location = Gio.File.new_for_path(folder_path)
            self._invalidate(location)
        except Exception as e:
            print(f"Error refreshing folder {folder_path}: {e}")

    def update_file_info(self, file, info=None, update_complete_callback=None):
        """Add emblems based on OneMount file status"""
        # Refresh the list of OneMount mounts (cached to avoid excessive /proc/mounts reads)
        self.onemount_mounts = self._get_cached_onemount_mounts(ttl_s=5) or []

        # Check if the file is within a OneMount mount
        path = file.get_location().get_path()
        if not path:
            if update_complete_callback:
                update_complete_callback()
            return Nemo.OperationResult.COMPLETE

        for mount in self.onemount_mounts:
            mount_normalized = mount.rstrip('/')
            if path == mount_normalized or path.startswith(mount_normalized + '/'):
                # Nemo's synchronous callback passes only the FileInfo object.
                if info is None:
                    info = file
                # A previous observation may predate a service restart. Always
                # recheck when Nemo explicitly asks to update a visible row.
                self.file_status_cache.pop(path, None)
                if self.dbus_proxy is None and time.monotonic() >= self._retry_after:
                    self._retry_after = time.monotonic() + 1
                    self.connect_to_dbus()
                    self.setup_dbus_signals()
                status = self._get_file_status(path)
                self.file_status_cache[path] = status

                if info is not None:
                    if status == "Cloud":
                        info.add_emblem("emblem-synchronizing-offline")
                    elif status == "Local":
                        info.add_emblem("emblem-default")
                    elif status == "LocalModified":
                        info.add_emblem("emblem-synchronizing-locally-modified")
                    elif status == "Syncing":
                        info.add_emblem("emblem-synchronizing")
                    elif status == "Downloading":
                        info.add_emblem("emblem-downloads")
                    elif status == "OutofSync":
                        info.add_emblem("emblem-important")
                    elif status == "Error":
                        info.add_emblem("emblem-error")
                    elif status == "Conflict":
                        info.add_emblem("emblem-warning")
                    elif status == "Unknown":
                        info.add_emblem("emblem-question")
                    else:
                        # Default emblem for any unrecognized status
                        print(f"Unrecognized status: {status}")
                        info.add_emblem("emblem-question")

                break

        if update_complete_callback:
            update_complete_callback()
        return Nemo.OperationResult.COMPLETE

    def _get_file_status(self, path):
        """Get the OneMount status via D-Bus or extended attributes as fallback"""
        # First check if we have a cached status
        if path in self.file_status_cache:
            return self.file_status_cache[path]

        # Try to get status via D-Bus
        # A global service proxy is ambiguous with several mounted accounts.
        # The xattr is always resolved by the filesystem owning the local path.
        if self.dbus_proxy is not None and len(self.onemount_mounts) <= 1:
            try:
                get_status = self.dbus_proxy.get_dbus_method(
                    'GetFileStatus',
                    'org.onemount.FileStatus'
                )
                remote_path = path
                if self._is_in_onemount(path):
                    remote_path = path[len(self.onemount_mounts[0].rstrip('/')):] or '/'
                status = get_status(remote_path)
                self.file_status_cache[path] = status
                return status
            except Exception:
                # Silently handle D-Bus errors and fall back to extended attributes
                # This is expected when onemount is not running or D-Bus service is not registered
                # Try to reconnect for next time
                try:
                    self.connect_to_dbus()
                except Exception:
                    pass
                # Fall back to extended attributes

        # Fallback: Get the status from extended attributes
        try:
            status = os.getxattr(path, "user.onemount.status")
            status_str = status.decode('utf-8')
            # Do not cache xattr-derived status to reflect external changes promptly
            return status_str
        except OSError as e:
            # Check if this is a filesystem limitation error (ENOTSUP, EOPNOTSUPP, ENOENT)
            # Errno 95 is ENOTSUP/EOPNOTSUPP (Operation not supported)
            # Errno 2 is ENOENT (No such file or directory)
            if e.errno in (95, 2):
                # Silently handle filesystem limitation errors
                return "Unknown"
            else:
                # Log other types of errors
                print(f"Error getting status for {path}: {e}")
                return "Unknown"
        except Exception as e:
            print(f"Error getting status for {path}: {e}")
            return "Unknown"

# Register the extension with Nemo
def module_init():
    return OneMountExtension()
