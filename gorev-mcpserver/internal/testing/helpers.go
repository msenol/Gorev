package testing

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io/fs"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/gorev"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestDatabaseConfig configures test database setup
type TestDatabaseConfig struct {
	// UseMemoryDB serves the test from a ":memory:" database. Every pooled connection
	// gets a database of its own, so a test that works from several goroutines needs a
	// file (UseTempFile or CustomPath) instead.
	UseMemoryDB     bool          // Use :memory: database
	UseTempFile     bool          // Use temporary file database
	CustomPath      string        // Use custom database path
	MigrationsPath  string        // Path to migration files (used if MigrationsFS is nil)
	MigrationsFS    fs.FS         // Embedded migrations filesystem (preferred over MigrationsPath)
	CreateTemplates bool          // Create default templates
	InitializeI18n  bool          // Initialize i18n system
	SeedTestData    bool          // Seed test data after database setup
	SeederConfig    *SeederConfig // Configuration for test data seeder (used if SeedTestData is true)
}

// DefaultTestDatabaseConfig returns default configuration for test databases
func DefaultTestDatabaseConfig() *TestDatabaseConfig {
	return &TestDatabaseConfig{
		UseMemoryDB:     true,
		MigrationsPath:  constants.TestMigrationsPathMCP, // internal/testing is same level as internal/gorev
		CreateTemplates: true,
		InitializeI18n:  true,
	}
}

// SetupTestDatabase creates a test database with the given configuration and returns
// the function that closes it, for t.Cleanup. t is the test or benchmark that owns
// the database.
func SetupTestDatabase(t testing.TB, config *TestDatabaseConfig) (*gorev.VeriYonetici, func()) {
	// Initialize i18n if requested
	if config.InitializeI18n {
		if !i18n.IsInitialized() {
			err := i18n.Initialize()
			if err != nil {
				t.Logf("Warning: i18n initialization failed: %v", err)
			}
		}
	}

	// The database lives in memory unless a file is asked for
	dbPath := constants.TestDatabaseURI
	if !config.UseMemoryDB {
		switch {
		case config.UseTempFile:
			// The directory goes away when the test or the benchmark ends
			dbPath = filepath.Join(t.TempDir(), "test.db")
		case config.CustomPath != "":
			dbPath = config.CustomPath
		}
	}

	// Use embedded migrations if available, otherwise use file path
	var veriYonetici *gorev.VeriYonetici
	var err error
	if config.MigrationsFS != nil {
		veriYonetici, err = gorev.YeniVeriYoneticiWithEmbeddedMigrations(dbPath, config.MigrationsFS)
	} else {
		veriYonetici, err = gorev.YeniVeriYonetici(dbPath, config.MigrationsPath)
	}
	require.NoError(t, err)

	// Create default templates if requested
	if config.CreateTemplates {
		require.NoError(t, veriYonetici.VarsayilanTemplateleriOlustur(context.Background()))
	}

	cleanup := func() {
		if err := veriYonetici.Kapat(); err != nil {
			t.Errorf("Failed to close the test database: %v", err)
		}
	}

	return veriYonetici, cleanup
}

// SetupTestEnvironmentBasic creates a basic test environment with database and business logic
func SetupTestEnvironmentBasic(t testing.TB) (*gorev.IsYonetici, func()) {
	veriYonetici, cleanup := SetupTestDatabase(t, DefaultTestDatabaseConfig())
	isYonetici := gorev.YeniIsYonetici(veriYonetici)
	return isYonetici, cleanup
}

// SetupTestEnvironmentWithConfig creates a test environment with custom database configuration
func SetupTestEnvironmentWithConfig(t testing.TB, config *TestDatabaseConfig) (*gorev.IsYonetici, func()) {
	veriYonetici, cleanup := SetupTestDatabase(t, config)
	isYonetici := gorev.YeniIsYonetici(veriYonetici)

	// Seed test data if requested
	if config.SeedTestData {
		seederConfig := config.SeederConfig
		if seederConfig == nil {
			seederConfig = DefaultSeederConfig()
		}
		seeder := NewTestDataSeeder(isYonetici, seederConfig)
		_, err := seeder.SeedAll()
		require.NoError(t, err, "failed to seed test data")
	}

	return isYonetici, cleanup
}

// UseTempHome puts what lives under the home directory, the lock file of the
// daemon for one, under a directory of the test: not under the real one
func UseTempHome(t testing.TB) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	return home
}

// Chdir changes the working directory to dir for the rest of the test and puts
// the previous one back when the test ends
func Chdir(t testing.TB, dir string) {
	t.Helper()
	origCwd, err := os.Getwd()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, os.Chdir(origCwd)) })
	require.NoError(t, os.Chdir(dir))
}

// FreePort is a port that was free a moment ago, for a server of the test
func FreePort(t testing.TB) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	port := strconv.Itoa(listener.Addr().(*net.TCPAddr).Port)
	require.NoError(t, listener.Close())
	return port
}

// HoldsTable says whether the database at dbPath holds a table
func HoldsTable(t testing.TB, dbPath, table string) bool {
	t.Helper()
	db, err := sql.Open("sqlite", dbPath)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	var tables int
	require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&tables))
	return tables > 0
}

// DaemonStandingIn starts a server that stands in for the daemon and answers
// its health check with status. It is closed when the test ends
func DaemonStandingIn(t testing.TB, status int) *httptest.Server {
	t.Helper()
	return daemonStandingIn(t, status, "")
}

// DaemonStandingInAs starts a server that stands in for the daemon and answers
// its health check with pid, the process it says to be. It is closed when the
// test ends
func DaemonStandingInAs(t testing.TB, pid int) *httptest.Server {
	t.Helper()
	body, err := json.Marshal(map[string]interface{}{"status": "healthy", "pid": pid})
	require.NoError(t, err)
	return DaemonStandingInWith(t, string(body))
}

// DaemonStandingInWith starts a server that stands in for the daemon and answers
// its health check, successfully, with the body given. It is closed when the test ends
func DaemonStandingInWith(t testing.TB, body string) *httptest.Server {
	t.Helper()
	return daemonStandingIn(t, http.StatusOK, body)
}

// daemonStandingIn starts a server that stands in for the daemon and answers every
// request with the status and the body given. It is closed when the test ends
func daemonStandingIn(t testing.TB, status int, body string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return server
}

// PortOfDaemonStandingIn is the port a server of DaemonStandingIn answers on
func PortOfDaemonStandingIn(t testing.TB, server *httptest.Server) string {
	t.Helper()
	_, port, found := strings.Cut(server.URL, "http://127.0.0.1:")
	require.True(t, found, server.URL)
	return port
}

// InTheLanguages runs a check once per language of the bundles, with that
// language as the one of the process: a message is checked in both
func InTheLanguages(t *testing.T, check func(t *testing.T)) {
	t.Helper()
	require.NoError(t, i18n.Initialize())
	t.Cleanup(func() { _ = i18n.SetLanguage("") })
	for _, lang := range i18n.SupportedLanguages() {
		t.Run(lang, func(t *testing.T) {
			require.NoError(t, i18n.SetLanguage(lang))
			check(t)
		})
	}
}

// CauseOf returns the cause behind a message: err must start with the message
// and its colon, and what the message wraps is given back. A code path puts the
// message, in the language of the process, in front of its cause; a test checks
// the one and that the other stays reachable
func CauseOf(t testing.TB, err error, message string) error {
	t.Helper()
	require.Error(t, err)
	assert.Truef(t, strings.HasPrefix(err.Error(), message+": "), "%q does not start with %q", err.Error(), message+": ")
	return errors.Unwrap(err)
}
