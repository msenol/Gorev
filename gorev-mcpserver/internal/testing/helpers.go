package testing

import (
	"context"
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/gorev"
	"github.com/msenol/gorev/internal/i18n"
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
			err := i18n.Initialize(constants.DefaultTestLanguage)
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
