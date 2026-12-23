package fs

import (
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/auriora/onemount/internal/logging"
	"github.com/coreos/go-systemd/v22/unit"
	dbus "github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/introspect"
)

const (
	// DBusInterface is the D-Bus interface name for onemount
	DBusInterface = "org.onemount.FileStatus"
	// DBusObjectPath is the D-Bus object path for onemount
	DBusObjectPath = "/org/onemount/FileStatus"
	// DBusServiceNameBase is the base D-Bus service name for onemount
	DBusServiceNameBase = "org.onemount.FileStatus"
	// DBusServiceNameFile is the file where the D-Bus service name is written for discovery
	DBusServiceNameFile = "/tmp/onemount-dbus-service-name"
)

// DBusServiceName returns the D-Bus service name, which may be unique in test environments
var DBusServiceName string

// SetDBusServiceNamePrefix sets DBusServiceName with the given suffix component (no randomness).
// Tests can supply custom prefixes, and production code can use this helper via higher-level functions.
func SetDBusServiceNamePrefix(prefix string) {
	if prefix == "" {
		prefix = "instance"
	}
	DBusServiceName = fmt.Sprintf("%s.%s", DBusServiceNameBase, prefix)
	logging.Debug().Str("dbusName", DBusServiceName).Msg("Using deterministic D-Bus service name")
}

// SetDBusServiceNameForMount derives a deterministic D-Bus service name from the mount path.
// D-Bus names can only contain [A-Za-z0-9_.] so we sanitize the path accordingly.
func SetDBusServiceNameForMount(mountPath string) {
	// Use systemd escaping as a base, then sanitize for D-Bus
	escaped := unit.UnitNamePathEscape(mountPath)
	if escaped == "" {
		escaped = "root"
	}
	// D-Bus names can only contain alphanumeric, underscore, and dot
	// Replace any invalid characters (including backslash escapes) with underscores
	sanitized := ""
	for _, ch := range escaped {
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '_' || ch == '.' {
			sanitized += string(ch)
		} else {
			sanitized += "_"
		}
	}
	SetDBusServiceNamePrefix("mnt_" + sanitized)
}

func init() {
	// Initialize the DBusServiceName variable with the default prefix
	SetDBusServiceNamePrefix("instance")
}

// FileStatusDBusServer implements a D-Bus server for file status updates
type FileStatusDBusServer struct {
	fs          FilesystemInterface
	conn        *dbus.Conn
	serviceName string
	mutex       sync.RWMutex
	started     bool
}

// NewFileStatusDBusServer creates a new D-Bus server for file status updates
func NewFileStatusDBusServer(fs FilesystemInterface) *FileStatusDBusServer {
	return &FileStatusDBusServer{
		fs: fs,
	}
}

// StartForTesting starts the D-Bus server in test mode
// This method is used for testing purposes only and doesn't try to register a service name
func (s *FileStatusDBusServer) StartForTesting() error {
	return s.start(false)
}

func (s *FileStatusDBusServer) Start() error {
	return s.start(true)
}

func (s *FileStatusDBusServer) start(register bool) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.started {
		return nil
	}

	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		logging.Error().Err(err).Msg("Failed to connect to D-Bus session bus")
		return err
	}
	// Each filesystem owns its connection. Closing a shared session bus
	// would also disconnect unrelated mounts and clients.
	defer func() {
		if !s.started {
			_ = conn.Close()
		}
	}()
	// Export the FileStatusDBusServer object
	err = conn.Export(s, DBusObjectPath, DBusInterface)
	if err != nil {
		logging.Error().Err(err).Msg("Failed to export D-Bus object")
		return err
	}

	// Export the introspection data
	node := &introspect.Node{
		Name: DBusObjectPath,
		Interfaces: []introspect.Interface{
			{
				Name: DBusInterface,
				Methods: []introspect.Method{
					{
						Name: "GetFileStatus",
						Args: []introspect.Arg{
							{Name: "path", Type: "s", Direction: "in"},
							{Name: "status", Type: "s", Direction: "out"},
						},
					},
				},
				Signals: []introspect.Signal{
					{
						Name: "FileStatusChanged",
						Args: []introspect.Arg{
							{Name: "path", Type: "s"},
							{Name: "status", Type: "s"},
						},
					},
				},
			},
		},
	}
	err = conn.Export(introspect.NewIntrospectable(node), DBusObjectPath, "org.freedesktop.DBus.Introspectable")
	if err != nil {
		logging.Error().Err(err).Msg("Failed to export introspection data")
		return err
	}

	if register {
		// Publish only after exporting the object. Keep this identity across restarts.
		if s.serviceName == "" {
			s.serviceName = DBusServiceName
		}
		reply, err := conn.RequestName(s.serviceName, dbus.NameFlagDoNotQueue)
		if err != nil {
			return err
		}
		if reply != dbus.RequestNameReplyPrimaryOwner {
			return fmt.Errorf("D-Bus name %s already owned", s.serviceName)
		}
		if err := s.writeServiceNameFile(); err != nil {
			logging.Warn().Err(err).Msg("Failed to write D-Bus service name file")
		}
	}
	s.conn = conn
	s.started = true
	logging.Info().Msg("D-Bus server started")
	return nil
}

// Stop stops the D-Bus server and cleans up all resources
func (s *FileStatusDBusServer) Stop() {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if !s.started {
		return
	}

	if s.conn != nil {
		if s.serviceName != "" {
			if err := s.removeServiceNameFile(); err != nil {
				logging.Warn().Err(err).Msg("Failed to remove D-Bus service name file")
			}
		}
		// Closing this private connection releases the name.
		// Unexport the objects to clean up resources
		if err := s.conn.Export(nil, DBusObjectPath, DBusInterface); err != nil {
			logging.Warn().Err(err).Msg("Failed to unexport D-Bus object")
		}
		if err := s.conn.Export(nil, DBusObjectPath, "org.freedesktop.DBus.Introspectable"); err != nil {
			logging.Warn().Err(err).Msg("Failed to unexport introspection data")
		}

		// Close the connection
		if err := s.conn.Close(); err != nil {
			logging.Error().Err(err).Msg("Failed to close D-Bus connection")
		}
		s.conn = nil
	}

	s.started = false
	logging.Info().Msg("D-Bus server stopped and resources cleaned up")
}

// GetFileStatus returns the status of a file by path
func (s *FileStatusDBusServer) GetFileStatus(path string) (string, *dbus.Error) {
	// Use the filesystem's GetIDByPath method to find the ID for this path
	id := s.fs.GetIDByPath(path)
	if id == "" {
		logging.Debug().Str("path", path).Msg("File not found in filesystem")
		return "Unknown", nil
	}

	// Get the file status for this ID
	status := s.fs.GetFileStatus(id)

	// Convert FileStatusInfo to string representation
	statusStr := status.Status.String()

	logging.Debug().
		Str("path", path).
		Str("id", id).
		Str("status", statusStr).
		Msg("Retrieved file status via D-Bus method")

	return statusStr, nil
}

// SendFileStatusUpdate sends a D-Bus signal with the updated file status
func (s *FileStatusDBusServer) SendFileStatusUpdate(path string, status string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if !s.started || s.conn == nil {
		return
	}

	err := s.conn.Emit(
		DBusObjectPath,
		DBusInterface+".FileStatusChanged",
		path,
		status,
	)
	if err != nil {
		logging.Error().Err(err).Str("path", path).Str("status", status).Msg("Failed to emit D-Bus signal")
	}
}

// writeServiceNameFile writes the D-Bus service name to a file for discovery by clients
func (s *FileStatusDBusServer) writeServiceNameFile() error {
	// Write the service name to a temporary file first, then rename atomically
	f, err := os.CreateTemp("/tmp", "onemount-dbus-service-name-*")
	if err != nil {
		return fmt.Errorf("failed to create service name file: %w", err)
	}
	tempFile := f.Name()
	defer os.Remove(tempFile)
	defer f.Close()

	// Write the service name
	if _, err := f.WriteString(s.serviceName + "\n"); err != nil {
		return fmt.Errorf("failed to write service name: %w", err)
	}

	// Sync to ensure data is written to disk
	if err := f.Sync(); err != nil {
		return fmt.Errorf("failed to sync service name file: %w", err)
	}

	// Close the file before renaming
	if err := f.Close(); err != nil {
		return fmt.Errorf("failed to close service name file: %w", err)
	}

	// Atomically rename the temp file to the final location
	if err := os.Rename(tempFile, DBusServiceNameFile); err != nil {
		return fmt.Errorf("failed to rename service name file: %w", err)
	}

	logging.Debug().
		Str("file", DBusServiceNameFile).
		Str("serviceName", s.serviceName).
		Msg("Wrote D-Bus service name to file for client discovery")

	return nil
}

// removeServiceNameFile removes the D-Bus service name file
func (s *FileStatusDBusServer) removeServiceNameFile() error {
	// Only remove the file if it contains our service name
	// This prevents removing a file written by another instance
	data, err := os.ReadFile(DBusServiceNameFile)
	if err != nil {
		if os.IsNotExist(err) {
			// File doesn't exist, nothing to do
			return nil
		}
		return fmt.Errorf("failed to read service name file: %w", err)
	}

	// Check if the file contains our service name
	storedName := strings.TrimSpace(string(data))
	if storedName != s.serviceName {
		// File contains a different service name, don't remove it
		logging.Debug().
			Str("file", DBusServiceNameFile).
			Str("storedName", storedName).
			Str("ourName", s.serviceName).
			Msg("Service name file contains different name, not removing")
		return nil
	}

	// Remove the file
	if err := os.Remove(DBusServiceNameFile); err != nil {
		if os.IsNotExist(err) {
			// File was already removed, nothing to do
			return nil
		}
		return fmt.Errorf("failed to remove service name file: %w", err)
	}

	logging.Debug().
		Str("file", DBusServiceNameFile).
		Msg("Removed D-Bus service name file")

	return nil
}
