package gorev

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/msenol/gorev/internal/secret"
	_ "modernc.org/sqlite"
)

// EventEmitter interface for emitting database change events
// Import from websocket package to avoid circular dependency
type EventEmitter interface {
	EmitTaskCreated(workspaceID, taskID string, data map[string]interface{})
	EmitTaskUpdated(workspaceID, taskID string, data map[string]interface{})
	EmitTaskDeleted(workspaceID, taskID string)
	EmitProjectCreated(workspaceID, projectID string, data map[string]interface{})
	EmitProjectUpdated(workspaceID, projectID string, data map[string]interface{})
	EmitProjectDeleted(workspaceID, projectID string)
	EmitTemplateChanged(workspaceID string)
	EmitWorkspaceSync(workspaceID string)
}

type VeriYonetici struct {
	db           *sql.DB
	eventEmitter EventEmitter
	workspaceID  string // Workspace ID for event emission

	// tx is the transaction this manager writes in, when it is the copy an
	// import runs on (see TransaksiyonBaslat): nil writes on the pool, and
	// every read and write of the manager goes through executor() so the
	// two are never mixed
	tx *sql.Tx

	// keysInClear holds the records of AI providers which hold their key in
	// clear and could not be sealed, once that was said in the log: once is
	// enough for a record. A pointer, so the copy TransaksiyonBaslat makes
	// shares the record instead of copying the map
	keysInClear *sync.Map
}

// dbExecutor is what the data layer reads and writes with: the connection
// pool, or the transaction an import runs in. Both answer the same calls.
type dbExecutor interface {
	Exec(query string, args ...any) (sql.Result, error)
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// executor answers where this manager reads and writes: its transaction
// when it runs in one, else the pool
func (vy *VeriYonetici) executor() dbExecutor {
	if vy.tx != nil {
		return vy.tx
	}
	return vy.db
}

// txHandle is a transaction a data method writes in: the one it began, or
// the import's when the method runs inside it. Committing or rolling back a
// joined handle is a no-op in the method: the import decides, once, for
// every step it runs.
type txHandle struct {
	tx     *sql.Tx
	joined bool
}

func (h *txHandle) Exec(query string, args ...any) (sql.Result, error) {
	return h.tx.Exec(query, args...)
}

func (h *txHandle) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return h.tx.ExecContext(ctx, query, args...)
}

func (h *txHandle) Query(query string, args ...any) (*sql.Rows, error) {
	return h.tx.Query(query, args...)
}

func (h *txHandle) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return h.tx.QueryContext(ctx, query, args...)
}

func (h *txHandle) QueryRow(query string, args ...any) *sql.Row {
	return h.tx.QueryRow(query, args...)
}

func (h *txHandle) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return h.tx.QueryRowContext(ctx, query, args...)
}

func (h *txHandle) Prepare(query string) (*sql.Stmt, error) {
	return h.tx.Prepare(query)
}

func (h *txHandle) Commit() error {
	if h.joined {
		return nil
	}
	return h.tx.Commit()
}

func (h *txHandle) Rollback() error {
	if h.joined {
		return nil
	}
	return h.tx.Rollback()
}

// begin starts the transaction a data method writes in: a new one on the
// pool, or the manager's own when it already runs in one, joined so the
// method neither commits nor rolls back what the caller owns
func (vy *VeriYonetici) begin() (*txHandle, error) {
	if vy.tx != nil {
		return &txHandle{tx: vy.tx, joined: true}, nil
	}
	tx, err := vy.db.Begin()
	if err != nil {
		return nil, err
	}
	return &txHandle{tx: tx}, nil
}

// TransaksiyonBaslat begins a transaction and answers a copy of this manager
// which reads and writes in it, with the functions which commit and roll it
// back. The copy shares the pool, the emitter and the record of unsealed
// keys with this manager; only the transaction is its own. An import runs
// on the copy so that a step which fails leaves nothing behind. A manager
// which already runs in a transaction cannot begin another.
func (vy *VeriYonetici) TransaksiyonBaslat(ctx context.Context) (VeriYoneticiInterface, func() error, func() error, error) {
	if vy.tx != nil {
		return nil, nil, nil, errors.New("a transaction is already running on this data manager")
	}
	tx, err := vy.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("begin the transaction: %w", err)
	}
	clone := &VeriYonetici{
		db:           vy.db,
		eventEmitter: vy.eventEmitter,
		workspaceID:  vy.workspaceID,
		tx:           tx,
		keysInClear:  vy.keysInClear,
	}
	return clone, tx.Commit, tx.Rollback, nil
}

// maxOpenConns is the size of the connection pool that every query shares
const maxOpenConns = 5

// configureSQLiteForConcurrency configures SQLite for better concurrent access
func configureSQLiteForConcurrency(db *sql.DB) error {
	// Enable WAL mode for better concurrent access
	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		return errors.New(i18n.T("error.walModeFailed", map[string]interface{}{"Error": err}))
	}

	// Set busy timeout to avoid immediate failures (10 seconds)
	if _, err := db.Exec("PRAGMA busy_timeout=10000"); err != nil {
		return errors.New(i18n.T("error.busyTimeoutFailed", map[string]interface{}{"Error": err}))
	}

	// Set connection pooling for better concurrency
	// Lower max open connections to reduce contention
	db.SetMaxOpenConns(maxOpenConns)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(time.Hour)

	return nil
}

// retryOnBusy retries a database operation if it fails with SQLITE_BUSY error
func retryOnBusy(ctx context.Context, operation func() error, maxRetries int) error {
	var err error
	for i := 0; i <= maxRetries; i++ {
		err = operation()
		if err == nil {
			return nil
		}

		// Check if error is SQLITE_BUSY
		if strings.Contains(err.Error(), "database is locked") ||
			strings.Contains(err.Error(), "SQLITE_BUSY") {
			// Exponential backoff with cap: 10ms, 20ms, 40ms, 80ms, 160ms, 320ms, 640ms, 1000ms (capped)
			backoff := time.Duration(10<<uint(i)) * time.Millisecond
			if backoff > time.Second {
				backoff = time.Second // Cap at 1 second
			}
			time.Sleep(backoff)
			continue
		}

		// Not a busy error, return immediately
		return err
	}
	return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.operationRetryFailed", map[string]interface{}{"Retries": maxRetries, "Error": err}))
}

func YeniVeriYonetici(dbYolu string, migrationsYolu string) (*VeriYonetici, error) {
	return YeniVeriYoneticiWithEventEmitter(dbYolu, migrationsYolu, nil, "")
}

// YeniVeriYoneticiWithEventEmitter creates a new VeriYonetici with optional event emitter
func YeniVeriYoneticiWithEventEmitter(dbYolu string, migrationsYolu string, eventEmitter EventEmitter, workspaceID string) (*VeriYonetici, error) {
	return newVeriYonetici(dbYolu, eventEmitter, workspaceID, func(vy *VeriYonetici) error {
		return vy.migrateDB(migrationsYolu)
	})
}

// YeniVeriYoneticiWithEmbeddedMigrations creates a new VeriYonetici with embedded migrations
func YeniVeriYoneticiWithEmbeddedMigrations(dbYolu string, migrationsFS fs.FS) (*VeriYonetici, error) {
	return YeniVeriYoneticiWithEmbeddedMigrationsAndEventEmitter(dbYolu, migrationsFS, nil, "")
}

// YeniVeriYoneticiWithEmbeddedMigrationsAndEventEmitter creates a new VeriYonetici with embedded migrations and optional event emitter
func YeniVeriYoneticiWithEmbeddedMigrationsAndEventEmitter(dbYolu string, migrationsFS fs.FS, eventEmitter EventEmitter, workspaceID string) (*VeriYonetici, error) {
	return newVeriYonetici(dbYolu, eventEmitter, workspaceID, func(vy *VeriYonetici) error {
		return vy.migrateDBWithFS(migrationsFS)
	})
}

// newVeriYonetici opens the database at dbYolu, configures it for concurrent access,
// migrates it and seals the keys of the AI providers which it holds in clear. When
// the database cannot be opened, configured or migrated, it is closed again.
func newVeriYonetici(dbYolu string, eventEmitter EventEmitter, workspaceID string, migrate func(*VeriYonetici) error) (*VeriYonetici, error) {
	db, err := sql.Open("sqlite", dbYolu)
	if err != nil {
		return nil, errors.New(i18n.T("error.dbOpenFailed", map[string]interface{}{"Error": err}))
	}
	vy := &VeriYonetici{
		db:           db,
		eventEmitter: eventEmitter,
		workspaceID:  workspaceID,
		keysInClear:  &sync.Map{},
	}

	ready := false
	defer func() {
		if !ready {
			// The cause of the failure is returned; closing must not replace it
			if err := vy.Kapat(); err != nil {
				log.Printf("ERROR: Failed to close the database %s after it could not be set up: %v", dbYolu, err)
			}
		}
	}()

	// Configure SQLite for better concurrent access
	if err := configureSQLiteForConcurrency(db); err != nil {
		return nil, errors.New(i18n.T("error.dbConfigureFailed", map[string]interface{}{"Error": err}))
	}
	if err := migrate(vy); err != nil {
		return nil, errors.New(i18n.T("error.migrationFailed", map[string]interface{}{"Error": err}))
	}
	vy.sealClearAPIKeys(context.Background())

	ready = true
	return vy, nil
}

func (vy *VeriYonetici) migrateDB(migrationsYolu string) error {
	log.Printf("DEBUG: migrateDB called with path: %s", migrationsYolu)

	// Parse migration path and remove file:// prefix if present
	migrationsPath := migrationsYolu
	if strings.HasPrefix(migrationsPath, "file://") {
		migrationsPath = strings.TrimPrefix(migrationsPath, "file://")
		// Make relative paths absolute
		if !filepath.IsAbs(migrationsPath) {
			if abs, err := filepath.Abs(migrationsPath); err == nil {
				migrationsPath = abs
			}
		}
	}
	log.Printf("DEBUG: Using filesystem path: %s", migrationsPath)

	// Read migration files from directory
	migrationFiles, err := filepath.Glob(filepath.Join(migrationsPath, "*.up.sql"))
	if err != nil {
		log.Printf("ERROR: Failed to read migration files from %s: %v", migrationsYolu, err)
		return errors.New(i18n.T("error.migrationFileReadFailed", map[string]interface{}{"Error": err}))
	}
	log.Printf("DEBUG: Found %d migration files", len(migrationFiles))

	// Nothing is written to a database which has no migration to run: it would
	// be opened without its tables
	if len(migrationFiles) == 0 {
		return errors.New(i18n.T("error.migrationFilesNotFound", map[string]interface{}{"Path": migrationsPath}))
	}

	// Create schema_migrations table if it doesn't exist
	_, err = vy.executor().Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version INTEGER PRIMARY KEY,
			dirty INTEGER NOT NULL DEFAULT 0
		)
	`)
	if err != nil {
		log.Printf("ERROR: Failed to create schema_migrations table: %v", err)
		return errors.New(i18n.T("error.migrationTableFailed", map[string]interface{}{"Error": err}))
	}
	log.Printf("DEBUG: Schema migrations table ready")

	// Check if database needs migration state repair
	if err := vy.repairMigrationStateIfNeeded(); err != nil {
		log.Printf("WARNING: Migration state repair failed: %v", err)
		// Continue with normal migration process
	}

	for _, migrationFile := range migrationFiles {
		// Extract version from filename (e.g., 000001_initial_schema.up.sql -> 1)
		filename := filepath.Base(migrationFile)
		parts := strings.Split(filename, "_")
		if len(parts) < 2 {
			continue
		}
		versionStr := parts[0]
		version := 0
		if _, parseErr := fmt.Sscanf(versionStr, "%d", &version); parseErr != nil {
			log.Printf("WARNING: Could not parse version from %s: %v", filename, parseErr)
			continue
		}

		// Check if migration is already applied
		var exists int
		err = vy.executor().QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE version = ?", version).Scan(&exists)
		if err != nil {
			log.Printf("ERROR: Failed to check migration status for version %d: %v", version, err)
			return errors.New(i18n.T("error.migrationCheckFailed", map[string]interface{}{"Version": version, "Error": err}))
		}

		if exists > 0 {
			log.Printf("DEBUG: Migration %d already applied, skipping", version)
			continue
		}

		// Read and execute migration file
		migrationSQL, err := os.ReadFile(migrationFile)
		if err != nil {
			log.Printf("ERROR: Failed to read migration file %s: %v", migrationFile, err)
			return errors.New(i18n.T("error.migrationFileReadFailed", map[string]interface{}{"File": migrationFile, "Error": err}))
		}

		log.Printf("DEBUG: Applying migration %d from %s", version, filename)
		if err := vy.migrationCalistir(version, string(migrationSQL)); err != nil {
			log.Printf("ERROR: Failed to execute migration %d: %v", version, err)
			return errors.New(i18n.T("error.migrationExecuteFailed", map[string]interface{}{"Version": version, "Error": err}))
		}

		log.Printf("DEBUG: Migration %d applied successfully", version)
	}

	log.Println("SUCCESS: Database migrated successfully")

	// Varsayılan template'leri oluştur
	if err := vy.VarsayilanTemplateleriOlustur(context.Background()); err != nil {
		log.Printf("WARNING: Failed to create default templates: %v", err)
		// Hata durumunda devam et, kritik değil
	}

	return nil
}

// SemaSurumu answers the version of the schema of the database: the highest
// migration applied to it, as its text ("19" when the migrations up to 19 ran).
// A database with no migration applied answers "0"
func (vy *VeriYonetici) SemaSurumu(ctx context.Context) (string, error) {
	var version int
	if err := vy.executor().QueryRowContext(ctx, "SELECT COALESCE(MAX(version), 0) FROM schema_migrations").Scan(&version); err != nil {
		return "", fmt.Errorf("schema version: %w", err)
	}
	return strconv.Itoa(version), nil
}

// migrationCalistir runs the statements of a migration and writes its record in one
// transaction. A migration which fails halfway, or whose process ends before it is done,
// leaves nothing behind: the database stays at the version it was at, and the next start
// runs the migration again
func (vy *VeriYonetici) migrationCalistir(version int, migrationSQL string) error {
	tx, err := vy.begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }() // Has nothing to undo once the migration is committed

	if _, err := tx.Exec(migrationSQL); err != nil {
		return err
	}
	if _, err := tx.Exec("INSERT INTO schema_migrations (version) VALUES (?)", version); err != nil {
		return fmt.Errorf("record migration %d: %w", version, err)
	}
	return tx.Commit()
}

// migrateDBWithFS migrates database using embedded filesystem
func (vy *VeriYonetici) migrateDBWithFS(migrationsFS fs.FS) error {
	log.Printf("DEBUG: migrateDBWithFS called for platform: %s", runtime.GOOS)

	// Extract embedded migrations to temporary directory
	tempDir, err := os.MkdirTemp("", "gorev-migrations-*")
	if err != nil {
		log.Printf("ERROR: Failed to create temp dir: %v", err)
		return errors.New(i18n.T("error.migrationDirCreateFailed", map[string]interface{}{"Error": err}))
	}
	log.Printf("DEBUG: Created temp dir: %s", tempDir)
	defer func() {
		// The migrations have run by now; a directory left behind is worth a log line, not an error
		if err := os.RemoveAll(tempDir); err != nil {
			log.Printf("WARNING: Failed to remove the temporary migration directory %s: %v", tempDir, err)
		}
	}()

	// Copy all migration files from embedded FS to temp directory
	fileCount := 0
	err = fs.WalkDir(migrationsFS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			log.Printf("ERROR: WalkDir error for %s: %v", path, err)
			return err
		}
		if d.IsDir() {
			log.Printf("DEBUG: Skipping directory: %s", path)
			return nil
		}

		// Read file from embedded FS
		content, err := fs.ReadFile(migrationsFS, path)
		if err != nil {
			log.Printf("ERROR: Failed to read embedded file %s: %v", path, err)
			return err
		}

		// Write to temp directory
		destPath := filepath.Join(tempDir, path)
		log.Printf("DEBUG: Writing file %s to %s", path, destPath)
		if err := os.WriteFile(destPath, content, 0644); err != nil {
			log.Printf("ERROR: Failed to write file %s: %v", destPath, err)
			return errors.New(i18n.T("error.migrationFileWriteFailed", map[string]interface{}{"Error": err}))
		}
		fileCount++
		return nil
	})
	if err != nil {
		log.Printf("ERROR: Failed to extract migrations: %v", err)
		return errors.New(i18n.T("error.migrationExtractFailed", map[string]interface{}{"Error": err}))
	}
	log.Printf("DEBUG: Extracted %d migration files to %s", fileCount, tempDir)

	// Now use regular file-based migration with the temp directory
	log.Printf("DEBUG: Using temp directory for migrations: %s", tempDir)
	return vy.migrateDB(tempDir)
}

// GorevListele retrieves tasks based on filters
func (vy *VeriYonetici) GorevListele(ctx context.Context, filters map[string]interface{}) ([]*Gorev, error) {
	// Filters that the query itself can apply
	status := stringFilter(filters, "status")
	sirala := stringFilter(filters, "sirala")
	filtre := stringFilter(filters, "filtre")
	workspaceID := stringFilter(filters, "workspace_id")

	gorevler, err := vy.GorevleriGetirWithWorkspace(ctx, status, sirala, filtre, workspaceID)
	if err != nil {
		return nil, err
	}

	// The remaining filters have no place in the query and narrow the loaded tasks
	return filterGorevler(gorevler, filters), nil
}

// stringFilter returns the filter stored under key as a string, or "" when the
// filter is absent or is not a string
func stringFilter(filters map[string]interface{}, key string) string {
	value, _ := filters[key].(string)
	return value
}

// filterGorevler keeps the tasks that match the priority, project, tag and search
// filters. The search filter matches part of the title or the description.
func filterGorevler(gorevler []*Gorev, filters map[string]interface{}) []*Gorev {
	priority := stringFilter(filters, "priority")
	projeID := stringFilter(filters, "proje_id")
	tag := stringFilter(filters, "tag")
	search := strings.ToLower(stringFilter(filters, "search"))
	if priority == "" && projeID == "" && tag == "" && search == "" {
		return gorevler
	}

	kept := make([]*Gorev, 0, len(gorevler))
	for _, gorev := range gorevler {
		if priority != "" && gorev.Priority != priority {
			continue
		}
		if projeID != "" && gorev.ProjeID != projeID {
			continue
		}
		if tag != "" && !hasEtiket(gorev, tag) {
			continue
		}
		if search != "" && !strings.Contains(strings.ToLower(gorev.Title), search) &&
			!strings.Contains(strings.ToLower(gorev.Description), search) {
			continue
		}
		kept = append(kept, gorev)
	}
	return kept
}

// hasEtiket reports whether the task carries the tag
func hasEtiket(gorev *Gorev, tag string) bool {
	for _, etiket := range gorev.Tags {
		if etiket.Name == tag {
			return true
		}
	}
	return false
}

// GorevDetay retrieves detailed task information
func (vy *VeriYonetici) GorevDetay(ctx context.Context, taskID string) (*Gorev, error) {
	return vy.GorevGetir(ctx, taskID)
}

// GorevBagimlilikGetir lists the tasks a task waits for: the sources of the links that
// have it as their target and hold it back. A relation holds nothing back.
func (vy *VeriYonetici) GorevBagimlilikGetir(ctx context.Context, taskID string) ([]*Gorev, error) {
	kosul, kosulArgs := engelleyenBaglantiKosulu()
	sorgu := `SELECT ` + onekliGorevSutunlari("g.") + `
		FROM baglantilar b
		INNER JOIN gorevler g ON g.id = b.source_id
		WHERE b.target_id = ? AND ` + kosul

	rows, err := vy.executor().Query(sorgu, append([]interface{}{taskID}, kosulArgs...)...)
	if err != nil {
		return nil, fmt.Errorf("the tasks task %s waits for: %w", taskID, err)
	}
	defer releaseCursor(rows)

	var bagimliGorevler []*Gorev
	for rows.Next() {
		gorev, err := gorevTara(rows)
		if err != nil {
			return nil, err
		}
		bagimliGorevler = append(bagimliGorevler, gorev)
	}

	return bagimliGorevler, rows.Err()
}

// AltGorevOlustur creates a subtask under a parent task
func (vy *VeriYonetici) AltGorevOlustur(ctx context.Context, parentID, title, description, priority, sonTarihStr string, etiketIsimleri []string) (*Gorev, error) {
	var sonTarih *time.Time
	if sonTarihStr != "" {
		t, err := time.Parse("2006-01-02", sonTarihStr)
		if err != nil {
			return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.invalidDateFormat", map[string]interface{}{"Error": err}))
		}
		sonTarih = &t
	}

	gorev := &Gorev{
		ID:          uuid.New().String(),
		Title:       title,
		Description: description,
		Priority:    priority,
		Status:      constants.TaskStatusPending,
		ParentID:    parentID,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		DueDate:     sonTarih,
	}

	if err := vy.GorevKaydet(ctx, gorev); err != nil {
		return nil, errors.New(i18n.TSaveFailed(i18n.FromContext(ctx), "task", err))
	}

	if len(etiketIsimleri) > 0 {
		etiketler, err := vy.EtiketleriGetirVeyaOlustur(ctx, etiketIsimleri)
		if err != nil {
			return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.tagsProcessFailed", map[string]interface{}{"Error": err}))
		}
		if err := vy.GorevEtiketleriniAyarla(ctx, gorev.ID, etiketler); err != nil {
			return nil, errors.New(i18n.TSetFailed(i18n.FromContext(ctx), "task_tags", err))
		}
		gorev.Tags = etiketler
	}

	return gorev, nil
}

func (vy *VeriYonetici) Kapat() error {
	return vy.db.Close()
}

// GetDB returns the underlying database connection for advanced operations
func (vy *VeriYonetici) GetDB() (*sql.DB, error) {
	if vy.db == nil {
		return nil, errors.New(i18n.T("error.dbConnectionClosed"))
	}
	return vy.db, nil
}

// ProjeOlustur creates a new project with minimal data for testing
func (vy *VeriYonetici) ProjeOlustur(ctx context.Context, name, description string, etiketler ...string) (*Proje, error) {
	proje := &Proje{
		ID:         fmt.Sprintf("proj_%d", time.Now().UnixNano()),
		Name:       name,
		Definition: description,
		CreatedAt:  time.Now(),
	}

	err := vy.ProjeKaydet(ctx, proje)
	if err != nil {
		return nil, err
	}

	return proje, nil
}

// GorevOlusturBasit creates a task with individual parameters for testing
func (vy *VeriYonetici) GorevOlusturBasit(ctx context.Context, title, description, projeID, priority, sonTarih, parentID, etiketler string) (*Gorev, error) {
	gorev := &Gorev{
		ID:          fmt.Sprintf("task_%d", time.Now().UnixNano()),
		Title:       title,
		Description: description,
		Status:      "beklemede",
		Priority:    priority,
		ProjeID:     projeID,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if sonTarih != "" {
		if tarih, err := time.Parse("2006-01-02", sonTarih); err == nil {
			gorev.DueDate = &tarih
		}
	}

	if parentID != "" {
		gorev.ParentID = parentID
	}

	err := vy.GorevKaydet(ctx, gorev)
	if err != nil {
		return nil, err
	}

	return gorev, nil
}

func (vy *VeriYonetici) GorevKaydet(ctx context.Context, gorev *Gorev) error {
	sorgu := `INSERT INTO gorevler (id, title, description, status, priority, project_id, parent_id, workspace_id, created_at, updated_at, due_date)
	          VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	// The task is stored under the workspace it names, or the default one
	workspaceID := storedWorkspaceID(gorev.WorkspaceID)

	// Use retry logic for better concurrent write handling
	err := retryOnBusy(ctx, func() error {
		_, err := vy.executor().Exec(sorgu,
			gorev.ID,
			gorev.Title,
			gorev.Description,
			gorev.Status,
			gorev.Priority,
			sql.NullString{String: gorev.ProjeID, Valid: gorev.ProjeID != ""},
			sql.NullString{String: gorev.ParentID, Valid: gorev.ParentID != ""},
			workspaceID,
			gorev.CreatedAt,
			gorev.UpdatedAt,
			gorev.DueDate,
		)
		return err
	}, 10) // Retry up to 10 times with exponential backoff (capped at 1s)

	// Emit task created event if operation succeeded
	if err == nil && vy.eventEmitter != nil {
		vy.eventEmitter.EmitTaskCreated(vy.workspaceID, gorev.ID, map[string]interface{}{
			"title":    gorev.Title,
			"status":   gorev.Status,
			"priority": gorev.Priority,
		})
	}

	return err
}

// gorevSutunlari are the columns of a task, in the order gorevTara reads them
const gorevSutunlari = "id, title, description, status, priority, project_id, parent_id, workspace_id, created_at, updated_at, due_date"

// onekliGorevSutunlari names the columns of a task with the table in front of each, for a
// query that joins gorevler with another table
func onekliGorevSutunlari(onek string) string {
	sutunlar := strings.Split(gorevSutunlari, ", ")
	for i, sutun := range sutunlar {
		sutunlar[i] = onek + sutun
	}
	return strings.Join(sutunlar, ", ")
}

// satirTara is what the row of a query of one task and the rows of a query of many have
// in common
type satirTara interface {
	Scan(dest ...interface{}) error
}

// gorevDegerleri holds the columns of a task row as a query hands them out. Every one
// of them is nullable, since the task of a LEFT JOIN is a row of NULLs when it is gone
type gorevDegerleri struct {
	id, title, description, status, priority, projeID, parentID, workspaceID sql.NullString
	createdAt, updatedAt, dueDate                                            sql.NullTime
}

// taramaHedefleri is where the columns of a task row are read, in the order of
// gorevSutunlari
func (d *gorevDegerleri) taramaHedefleri() []interface{} {
	return []interface{}{
		&d.id, &d.title, &d.description, &d.status, &d.priority,
		&d.projeID, &d.parentID, &d.workspaceID, &d.createdAt, &d.updatedAt, &d.dueDate,
	}
}

// gorev is the task of the row, or nil when the row holds no task: its ID is NULL, as
// the task of a LEFT JOIN is when it is gone. The tags and the name of the project are
// not read here
func (d gorevDegerleri) gorev() *Gorev {
	if !d.id.Valid {
		return nil
	}

	gorev := &Gorev{
		ID:          d.id.String,
		Title:       d.title.String,
		Description: d.description.String,
		Status:      d.status.String,
		Priority:    d.priority.String,
		CreatedAt:   d.createdAt.Time,
		UpdatedAt:   d.updatedAt.Time,
	}
	if d.projeID.Valid {
		gorev.ProjeID = d.projeID.String
	}
	if d.parentID.Valid {
		gorev.ParentID = d.parentID.String
	}
	if d.workspaceID.Valid {
		gorev.WorkspaceID = d.workspaceID.String
	}
	if d.dueDate.Valid {
		sonTarih := d.dueDate.Time
		gorev.DueDate = &sonTarih
	}

	return gorev
}

// gorevTara reads the task from a row that holds gorevSutunlari, as a query of tasks
// answers it. The tags and the name of the project are not read here
func gorevTara(satir satirTara) (*Gorev, error) {
	var degerler gorevDegerleri
	if err := satir.Scan(degerler.taramaHedefleri()...); err != nil {
		return nil, err
	}
	return degerler.gorev(), nil
}

// GorevGetir answers the task that id names, as GorevTamIDGetir does, with its tags and
// the name of its project. A full ID is one read: the read of the task is the search
// for one with exactly that ID, and only when there is none is the start of an ID
// looked for. No such task is a *NotFoundError and a start that more than one task has
// is an *InvalidInputError
func (vy *VeriYonetici) GorevGetir(ctx context.Context, id string) (*Gorev, error) {
	return vy.GorevGetirWithWorkspace(ctx, id, "")
}

// GorevGetirWithWorkspace answers the task that id names among the tasks of the
// workspace it is given, as GorevGetir does: an empty workspace looks among every
// task. The start of an ID is looked for only among those tasks, so a start another
// workspace also has is not ambiguous here and the answer of an ambiguous start
// names the tasks of this workspace only
func (vy *VeriYonetici) GorevGetirWithWorkspace(ctx context.Context, id, workspaceID string) (*Gorev, error) {
	kosul := "id = ?"
	args := []interface{}{id}
	if workspaceID != "" {
		kosul += " AND workspace_id = ?"
		args = append(args, workspaceID)
	}
	oku := `SELECT ` + gorevSutunlari + ` FROM gorevler WHERE ` + kosul
	gorev, err := gorevTara(vy.executor().QueryRow(oku, args...))
	if errors.Is(err, sql.ErrNoRows) {
		// No task has exactly this ID: the task may be named by the start of its ID
		var tamID string
		if tamID, err = vy.GorevTamIDGetirWithWorkspace(ctx, id, workspaceID); err != nil {
			return nil, err
		}
		args[0] = tamID
		gorev, err = gorevTara(vy.executor().QueryRow(oku, args...))
	}
	if err != nil {
		return nil, fmt.Errorf("task %s: %w", id, err)
	}

	// Etiketleri getir
	etiketler, err := vy.gorevEtiketleriniGetir(gorev.ID)
	if err != nil {
		//log.Printf("görev etiketleri getirilemedi: %v", err)
		// Etiket getirme başarısız olsa bile görevi döndür
		gorev.Tags = []*Etiket{}
	} else {
		gorev.Tags = etiketler
	}

	// Proje adını getir (Web UI ve VS Code için)
	if gorev.ProjeID != "" {
		proje, err := vy.ProjeGetir(ctx, gorev.ProjeID)
		if err == nil && proje != nil {
			gorev.ProjeName = proje.Name
		}
	}

	return gorev, nil
}

// GorevTamIDGetir answers the full ID of the task that id names: the task whose ID is
// exactly id, or, when id has at least constants.ShortIDLength characters, the only task
// whose ID starts with them. The listings of tasks show the first characters of an ID,
// and so few name a task only when exactly one task has them: a shorter text that is no
// ID names none. It is the read of a caller that needs the ID alone; GorevGetir reads
// the task. No task is a *NotFoundError, which is sql.ErrNoRows too and names the ID as
// the caller gave it; more than one is a *InvalidInputError, the mistake of the caller
func (vy *VeriYonetici) GorevTamIDGetir(ctx context.Context, id string) (string, error) {
	return vy.GorevTamIDGetirWithWorkspace(ctx, id, "")
}

// GorevTamIDGetirWithWorkspace answers the full ID of the task that id names among
// the tasks of the workspace it is given, as GorevTamIDGetir does: an empty
// workspace looks among every task
func (vy *VeriYonetici) GorevTamIDGetirWithWorkspace(ctx context.Context, id, workspaceID string) (string, error) {
	kosul := "id = ?"
	args := []interface{}{id}
	if workspaceID != "" {
		kosul += " AND workspace_id = ?"
		args = append(args, workspaceID)
	}
	var tamID string
	err := vy.executor().QueryRow(`SELECT id FROM gorevler WHERE `+kosul, args...).Scan(&tamID)
	if err == nil {
		return tamID, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("the full ID of task %s: %w", id, err)
	}
	if len(id) < constants.ShortIDLength {
		return "", gorevYok(ctx, id)
	}

	eslesenler, err := vy.onekEslesenleri(id, workspaceID)
	if err != nil {
		return "", err
	}

	switch len(eslesenler) {
	case 0:
		return "", gorevYok(ctx, id)
	case 1:
		return eslesenler[0], nil
	}
	return "", invalidInput(ctx, "error.ambiguousTaskId", map[string]interface{}{
		"Id":      id,
		"Matches": strings.Join(eslesenler, ", "),
	})
}

// gorevYok is the error of a read that names no task: the task with the ID the caller
// gave is not there
func gorevYok(ctx context.Context, id string) error {
	return &NotFoundError{Message: i18n.TEntityNotFoundByID(i18n.FromContext(ctx), "task", id)}
}

// onekEslesenleri answers the IDs of the tasks whose ID starts with the text, in the
// order of their IDs, among the tasks of the workspace it is given; an empty
// workspace looks among every task
func (vy *VeriYonetici) onekEslesenleri(onek, workspaceID string) ([]string, error) {
	kosul, args := onekAraligi(onek)
	sorgu := `SELECT id FROM gorevler WHERE ` + kosul
	if workspaceID != "" {
		sorgu += " AND workspace_id = ?"
		args = append(args, workspaceID)
	}
	rows, err := vy.executor().Query(sorgu+` ORDER BY id`, args...)
	if err != nil {
		return nil, fmt.Errorf("the tasks whose ID starts with %s: %w", onek, err)
	}
	defer releaseCursor(rows)

	var eslesenler []string
	for rows.Next() {
		var eslesen string
		if err := rows.Scan(&eslesen); err != nil {
			return nil, err
		}
		eslesenler = append(eslesenler, eslesen)
	}
	return eslesenler, rows.Err()
}

// onekAraligi is the condition, with its arguments, that holds every ID that starts
// with the text: the IDs from the text itself up to the first text after the ones that
// begin with it, a range the index of the IDs answers without reading the table. A
// text with no text after it, every byte of it the last one a text can hold, is the
// lower end alone
func onekAraligi(onek string) (string, []interface{}) {
	ust := []byte(onek)
	for i := len(ust) - 1; i >= 0; i-- {
		if ust[i] < 0xff {
			ust[i]++
			return "id >= ? AND id < ?", []interface{}{onek, string(ust[:i+1])}
		}
	}
	return "id >= ?", []interface{}{onek}
}

func (vy *VeriYonetici) GorevleriGetir(ctx context.Context, status, sirala, filtre string) ([]*Gorev, error) {
	return vy.GorevleriGetirWithWorkspace(ctx, status, sirala, filtre, "")
}

// GorevleriGetirWithWorkspace retrieves tasks with optional workspace filtering
func (vy *VeriYonetici) GorevleriGetirWithWorkspace(ctx context.Context, status, sirala, filtre, workspaceID string) ([]*Gorev, error) {
	sorgu := `SELECT id, title, description, status, priority, project_id, parent_id, workspace_id, created_at, updated_at, due_date
	          FROM gorevler`
	args := []interface{}{}
	whereClauses := []string{}

	// Add workspace filter if provided (centralized mode)
	if workspaceID != "" {
		whereClauses = append(whereClauses, "workspace_id = ?")
		args = append(args, workspaceID)
	}

	if status != "" {
		whereClauses = append(whereClauses, "status = ?")
		args = append(args, status)
	}

	switch filtre {
	case "acil":
		whereClauses = append(whereClauses, "due_date IS NOT NULL AND due_date >= date('now') AND due_date < date('now', '+7 days')")
	case "gecmis":
		whereClauses = append(whereClauses, "due_date IS NOT NULL AND due_date < date('now')")
	}

	if len(whereClauses) > 0 {
		sorgu += " WHERE " + strings.Join(whereClauses, " AND ")
	}

	switch sirala {
	case "son_tarih_asc":
		sorgu += " ORDER BY due_date ASC"
	case "son_tarih_desc":
		sorgu += " ORDER BY due_date DESC"
	default:
		sorgu += " ORDER BY created_at DESC"
	}

	rows, err := vy.executor().Query(sorgu, args...)
	if err != nil {
		return nil, err
	}
	defer releaseCursor(rows)

	var gorevler []*Gorev
	for rows.Next() {
		gorev := &Gorev{}
		var projeID, parentID, wsID sql.NullString

		err := rows.Scan(
			&gorev.ID,
			&gorev.Title,
			&gorev.Description,
			&gorev.Status,
			&gorev.Priority,
			&projeID,
			&parentID,
			&wsID,
			&gorev.CreatedAt,
			&gorev.UpdatedAt,
			&gorev.DueDate,
		)
		if err != nil {
			return nil, err
		}

		if projeID.Valid {
			gorev.ProjeID = projeID.String
		}

		if parentID.Valid {
			gorev.ParentID = parentID.String
		}

		if wsID.Valid {
			gorev.WorkspaceID = wsID.String
		}

		gorevler = append(gorevler, gorev)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	releaseCursor(rows)

	for _, gorev := range gorevler {
		vy.gorevEtiketleriniYukle(gorev)
		vy.gorevProjeAdiniYukle(ctx, gorev)
	}

	return gorevler, nil
}

func (vy *VeriYonetici) gorevEtiketleriniGetir(gorevID string) ([]*Etiket, error) {
	sorgu := `SELECT e.id, e.name FROM etiketler e
	          JOIN gorev_etiketleri ge ON e.id = ge.tag_id
	          WHERE ge.task_id = ?`
	rows, err := vy.executor().Query(sorgu, gorevID)
	if err != nil {
		// Muhtemelen tablo yok, boş dön
		return []*Etiket{}, nil
	}
	defer releaseCursor(rows)

	var etiketler []*Etiket
	for rows.Next() {
		e := &Etiket{}
		if err := rows.Scan(&e.ID, &e.Name); err != nil {
			return nil, err
		}
		etiketler = append(etiketler, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return etiketler, nil
}

// releaseCursor closes the cursor of a query and gives back the pooled connection it
// holds. It is the deferred cleanup of a query, and it is called before per-task
// lookups: each of them needs a connection of its own, and nested under open cursors
// on every connection they wait for a free one forever.
//
// A query only reads, so the error of closing its cursor is dropped: an error of the
// read itself is reported by rows.Err after the loop.
func releaseCursor(rows *sql.Rows) {
	_ = rows.Close()
}

// gorevEtiketleriniYukle attaches the tags of a task. The lookup is best effort:
// the task is handed out without tags when it fails.
func (vy *VeriYonetici) gorevEtiketleriniYukle(gorev *Gorev) {
	etiketler, _ := vy.gorevEtiketleriniGetir(gorev.ID)
	gorev.Tags = etiketler
}

// gorevProjeAdiniYukle attaches the name of the task's project (Web UI ve VS Code için)
func (vy *VeriYonetici) gorevProjeAdiniYukle(ctx context.Context, gorev *Gorev) {
	if gorev.ProjeID == "" {
		return
	}
	proje, err := vy.ProjeGetir(ctx, gorev.ProjeID)
	if err == nil && proje != nil {
		gorev.ProjeName = proje.Name
	}
}

func (vy *VeriYonetici) EtiketleriGetirVeyaOlustur(ctx context.Context, isimler []string) ([]*Etiket, error) {
	etiketler := make([]*Etiket, 0, len(isimler))
	tx, err := vy.begin()
	if err != nil {
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.transactionFailed", map[string]interface{}{"Error": err}))
	}
	defer func() { _ = tx.Rollback() }() // Hata durumunda geri al

	stmtSelect, err := tx.Prepare("SELECT id, name FROM etiketler WHERE name = ?")
	if err != nil {
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.selectPrepFailed", map[string]interface{}{"Error": err}))
	}
	defer func() { _ = stmtSelect.Close() }()

	stmtInsert, err := tx.Prepare("INSERT INTO etiketler (id, name) VALUES (?, ?)")
	if err != nil {
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.insertPrepFailed", map[string]interface{}{"Error": err}))
	}
	defer func() { _ = stmtInsert.Close() }()

	for _, name := range isimler {
		if strings.TrimSpace(name) == "" {
			continue
		}
		etiket := &Etiket{Name: strings.TrimSpace(name)}
		err := stmtSelect.QueryRow(etiket.Name).Scan(&etiket.ID, &etiket.Name)
		if err == sql.ErrNoRows {
			// Etiket yok, oluştur
			etiket.ID = uuid.New().String()
			if _, err := stmtInsert.Exec(etiket.ID, etiket.Name); err != nil {
				return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.tagCreateFailed", map[string]interface{}{"Tag": etiket.Name, "Error": err}))
			}
		} else if err != nil {
			return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.tagQueryFailed", map[string]interface{}{"Tag": etiket.Name, "Error": err}))
		}
		etiketler = append(etiketler, etiket)
	}

	return etiketler, tx.Commit()
}

// GorevEtiketleriniAyarla replaces the tags of a task with the given ones. A link that
// stays is left as it is: every link that is inserted or deleted refreshes the row of
// the task in the full-text index (migration 000015), so only what changed is written.
func (vy *VeriYonetici) GorevEtiketleriniAyarla(ctx context.Context, gorevID string, etiketler []*Etiket) error {
	// Use retry logic for the entire transaction
	return retryOnBusy(ctx, func() error {
		tx, err := vy.begin()
		if err != nil {
			return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.transactionFailed", map[string]interface{}{"Error": err}))
		}
		defer func() {
			// Silently ignore rollback errors as transaction may already be committed
			_ = tx.Rollback()
		}()

		// Eksik olan bağlantıları ekle; olan bir bağlantı OR IGNORE ile olduğu gibi kalır
		kalacak := make([]string, 0, len(etiketler))
		for _, etiket := range etiketler {
			if _, err := tx.Exec("INSERT OR IGNORE INTO gorev_etiketleri (task_id, tag_id) VALUES (?, ?)", gorevID, etiket.ID); err != nil {
				return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.taskTagAddFailed", map[string]interface{}{"Tag": etiket.Name, "Error": err}))
			}
			kalacak = append(kalacak, etiket.ID)
		}

		// İstenmeyen bağlantıları sil
		sorgu := "DELETE FROM gorev_etiketleri WHERE task_id = ?"
		args := []interface{}{gorevID}
		if len(kalacak) > 0 {
			isaretler, kalanDegerler := degerListesi(kalacak)
			sorgu += " AND tag_id NOT IN (" + isaretler + ")"
			args = append(args, kalanDegerler...)
		}
		if _, err := tx.Exec(sorgu, args...); err != nil {
			return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.currentTagsRemoveFailed", map[string]interface{}{"Error": err}))
		}

		return tx.Commit()
	}, 10) // Retry up to 10 times with exponential backoff (capped at 1s)
}

// altGorevlerSorgusu lists the ids of the tasks below a task, at any depth. The
// recursive queries of the hierarchy join with UNION, not UNION ALL: a file imported
// with its IDs kept can write a circle into the table, which UNION ALL would walk
// forever
const altGorevlerSorgusu = `WITH RECURSIVE alt_gorevler AS (
		SELECT id FROM gorevler WHERE parent_id = ?
		UNION
		SELECT g.id FROM gorevler g INNER JOIN alt_gorevler ag ON g.parent_id = ag.id
	)`

// altGorevleriTasi moves every task below a task to a project, inside the given
// transaction, and returns the ids of the tasks it moved: those that were in another
// project (a project that is not set counts as another one).
func altGorevleriTasi(tx dbExecutor, gorevID string, projeID interface{}, simdi time.Time) ([]string, error) {
	rows, err := tx.Query(altGorevlerSorgusu+
		` UPDATE gorevler SET project_id = ?, updated_at = ?
		  WHERE id IN (SELECT id FROM alt_gorevler) AND project_id IS NOT ?
		  RETURNING id`, gorevID, projeID, simdi, projeID)
	if err != nil {
		return nil, err
	}
	defer releaseCursor(rows)

	var tasinan []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		tasinan = append(tasinan, id)
	}
	return tasinan, rows.Err()
}

// GorevGuncelle updates the columns of a task. When the update names a project, every
// task below it moves to that project in the same transaction: a task and the tasks
// below it belong to one project.
func (vy *VeriYonetici) GorevGuncelle(ctx context.Context, taskID string, params interface{}) error {
	paramsMap, ok := params.(map[string]interface{})
	if !ok {
		return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.invalidParamsType"))
	}

	if len(paramsMap) == 0 {
		return nil // No updates to perform
	}

	// A status and a priority have to be ones a task can have, whichever way the
	// update comes in: a tool of the MCP server checks them before it calls, and a
	// route of the REST API writes what its client sends
	if deger, verilmis := paramsMap["status"]; verilmis {
		if err := durumHatasi(ctx, fmt.Sprint(deger)); err != nil {
			return err
		}
	}
	if deger, verilmis := paramsMap["priority"]; verilmis {
		if err := oncelikHatasi(ctx, fmt.Sprint(deger)); err != nil {
			return err
		}
	}

	// Build dynamic UPDATE query
	var setParts []string
	var args []interface{}

	for key, value := range paramsMap {
		setParts = append(setParts, key+" = ?")
		args = append(args, value)
	}

	sorgu := fmt.Sprintf("UPDATE gorevler SET %s WHERE id = ?", strings.Join(setParts, ", "))
	args = append(args, taskID)

	projeID, projeDegisiyor := paramsMap["project_id"]
	simdi := time.Now()
	var tasinan []string

	err := retryOnBusy(ctx, func() error {
		tx, err := vy.begin()
		if err != nil {
			return err
		}
		defer func() { _ = tx.Rollback() }()

		if _, err := tx.Exec(sorgu, args...); err != nil {
			return err
		}
		if projeDegisiyor {
			if tasinan, err = altGorevleriTasi(tx, taskID, projeID, simdi); err != nil {
				return err
			}
		}
		return tx.Commit()
	}, 10) // Retry up to 10 times with exponential backoff (capped at 1s)

	// Emit task updated events if operation succeeded
	if err == nil && vy.eventEmitter != nil {
		vy.eventEmitter.EmitTaskUpdated(vy.workspaceID, taskID, paramsMap)
		for _, id := range tasinan {
			vy.eventEmitter.EmitTaskUpdated(vy.workspaceID, id, map[string]interface{}{
				"project_id": projeID,
				"updated_at": simdi,
			})
		}
	}

	return err
}

func (vy *VeriYonetici) ProjeKaydet(ctx context.Context, proje *Proje) error {
	sorgu := `INSERT INTO projeler (id, name, definition, workspace_id, created_at, updated_at)
	          VALUES (?, ?, ?, ?, ?, ?)`

	// Use workspace_id from proje or fallback to 'default'
	workspaceID := proje.WorkspaceID
	if workspaceID == "" {
		workspaceID = "default"
	}

	_, err := vy.executor().Exec(sorgu,
		proje.ID,
		proje.Name,
		proje.Definition,
		workspaceID,
		proje.CreatedAt,
		proje.UpdatedAt,
	)

	return err
}

// ProjeGuncelle updates a project with the given one: its name, its definition and
// the time of its last change. Its ID, its workspace and the time of its creation
// stay as they are.
func (vy *VeriYonetici) ProjeGuncelle(ctx context.Context, proje *Proje) error {
	sorgu := `UPDATE projeler SET name = ?, definition = ?, updated_at = ? WHERE id = ?`

	_, err := vy.executor().Exec(sorgu, proje.Name, proje.Definition, proje.UpdatedAt, proje.ID)
	if err != nil {
		return errors.New(i18n.TUpdateFailed(i18n.FromContext(ctx), "project", err))
	}

	return nil
}

func (vy *VeriYonetici) ProjeGetir(ctx context.Context, id string) (*Proje, error) {
	sorgu := `SELECT id, name, definition, workspace_id, created_at, updated_at
	          FROM projeler WHERE id = ?`

	proje := &Proje{}
	err := vy.executor().QueryRow(sorgu, id).Scan(
		&proje.ID,
		&proje.Name,
		&proje.Definition,
		&proje.WorkspaceID,
		&proje.CreatedAt,
		&proje.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return proje, nil
}

func (vy *VeriYonetici) ProjeleriGetir(ctx context.Context) ([]*Proje, error) {
	sorgu := `SELECT p.id, p.name, p.definition, p.workspace_id, p.created_at, p.updated_at,
	          COUNT(g.id) as gorev_sayisi
	          FROM projeler p
	          LEFT JOIN gorevler g ON p.id = g.project_id AND g.workspace_id = p.workspace_id
	          GROUP BY p.id, p.name, p.definition, p.workspace_id, p.created_at, p.updated_at
	          ORDER BY p.created_at DESC`

	rows, err := vy.executor().Query(sorgu)
	if err != nil {
		return nil, err
	}
	defer releaseCursor(rows)

	var projeler []*Proje
	for rows.Next() {
		proje := &Proje{}
		err := rows.Scan(
			&proje.ID,
			&proje.Name,
			&proje.Definition,
			&proje.WorkspaceID,
			&proje.CreatedAt,
			&proje.UpdatedAt,
			&proje.TaskCount,
		)
		if err != nil {
			return nil, err
		}
		projeler = append(projeler, proje)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return projeler, nil
}

func (vy *VeriYonetici) GorevSil(ctx context.Context, id string) error {
	// Start a transaction to ensure atomic deletion
	tx, err := vy.begin()
	if err != nil {
		return err
	}
	// Undoes the statements when the function returns before its commit; does nothing after it
	defer func() { _ = tx.Rollback() }()

	// First, delete all dependencies where this task is involved
	// This prevents FK constraint violations
	deleteDeps := `DELETE FROM baglantilar WHERE source_id = ? OR target_id = ?`
	_, err = tx.Exec(deleteDeps, id, id)
	if err != nil {
		return fmt.Errorf("failed to delete task dependencies: %w", err)
	}

	// Now delete the task itself
	sorgu := `DELETE FROM gorevler WHERE id = ?`
	result, err := tx.Exec(sorgu, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New(i18n.TEntityNotFound(i18n.FromContext(ctx), "task", errors.New("not found")))
	}

	// Commit the transaction
	if err := tx.Commit(); err != nil {
		return err
	}

	// Emit task deleted event if operation succeeded
	if vy.eventEmitter != nil {
		vy.eventEmitter.EmitTaskDeleted(vy.workspaceID, id)
	}

	return nil
}

func (vy *VeriYonetici) ProjeGorevleriGetir(ctx context.Context, projeID string) ([]*Gorev, error) {
	var sorgu string
	var rows *sql.Rows
	var err error

	// Handle empty projeID as NULL search
	if projeID == "" {
		sorgu = `SELECT id, title, description, status, priority, project_id, workspace_id, created_at, updated_at
		          FROM gorevler WHERE project_id IS NULL ORDER BY created_at DESC`
		rows, err = vy.executor().Query(sorgu)
	} else {
		sorgu = `SELECT id, title, description, status, priority, project_id, workspace_id, created_at, updated_at
		          FROM gorevler WHERE project_id = ? ORDER BY created_at DESC`
		rows, err = vy.executor().Query(sorgu, projeID)
	}
	if err != nil {
		return nil, err
	}
	defer releaseCursor(rows)

	var gorevler []*Gorev
	for rows.Next() {
		gorev := &Gorev{}
		var pID, wsID sql.NullString

		err := rows.Scan(
			&gorev.ID,
			&gorev.Title,
			&gorev.Description,
			&gorev.Status,
			&gorev.Priority,
			&pID,
			&wsID,
			&gorev.CreatedAt,
			&gorev.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		if pID.Valid {
			gorev.ProjeID = pID.String
		}
		if wsID.Valid {
			gorev.WorkspaceID = wsID.String
		}

		gorevler = append(gorevler, gorev)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return gorevler, nil
}

func (vy *VeriYonetici) BaglantiEkle(ctx context.Context, baglanti *Baglanti) error {
	sorgu := `INSERT INTO baglantilar (id, source_id, target_id, connection_type) VALUES (?, ?, ?, ?)`
	_, err := vy.executor().Exec(sorgu, baglanti.ID, baglanti.SourceID, baglanti.TargetID, baglanti.ConnectionType)
	return err
}

// BaglantiEkleYoksa adds a dependency between two tasks when the workspace does not
// hold it already, so that a file can be imported again
func (vy *VeriYonetici) BaglantiEkleYoksa(ctx context.Context, baglanti *Baglanti) error {
	sorgu := `INSERT INTO baglantilar (id, source_id, target_id, connection_type)
		SELECT ?, ?, ?, ? WHERE NOT EXISTS (
			SELECT 1 FROM baglantilar WHERE source_id = ? AND target_id = ? AND connection_type = ?)`

	_, err := vy.executor().Exec(sorgu, baglanti.ID, baglanti.SourceID, baglanti.TargetID, baglanti.ConnectionType,
		baglanti.SourceID, baglanti.TargetID, baglanti.ConnectionType)
	if err != nil {
		return errors.New(i18n.TAddFailed(i18n.FromContext(ctx), "dependency", err))
	}

	return nil
}

// BaglantiSil removes a dependency relationship between two tasks
func (vy *VeriYonetici) BaglantiSil(ctx context.Context, kaynakID, hedefID string) error {
	sorgu := `DELETE FROM baglantilar WHERE source_id = ? AND target_id = ?`
	result, err := vy.executor().Exec(sorgu, kaynakID, hedefID)
	if err != nil {
		return err
	}

	// Check if any rows were affected
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.dependencyNotFound", map[string]interface{}{"Source": kaynakID, "Target": hedefID}))
	}

	return nil
}

func (vy *VeriYonetici) BaglantilariGetir(ctx context.Context, gorevID string) ([]*Baglanti, error) {
	return vy.baglantilarSorgusu(`SELECT id, source_id, target_id, connection_type FROM baglantilar WHERE source_id = ? OR target_id = ?`, gorevID, gorevID)
}

// BaglantilariGorevlerleGetir lists the links of a task, those it is the source of and
// those it is the target of, with the tasks at both ends read in the same query. A link
// whose task is gone is answered too, with nil at that end: the caller decides what to
// do with it
func (vy *VeriYonetici) BaglantilariGorevlerleGetir(ctx context.Context, gorevID string) ([]*BaglantiDetay, error) {
	sorgu := `SELECT b.id, b.source_id, b.target_id, b.connection_type,
		` + onekliGorevSutunlari("kaynak.") + `, ` + onekliGorevSutunlari("hedef.") + `
		FROM baglantilar b
		LEFT JOIN gorevler kaynak ON kaynak.id = b.source_id
		LEFT JOIN gorevler hedef ON hedef.id = b.target_id
		WHERE b.source_id = ? OR b.target_id = ?`

	rows, err := vy.executor().Query(sorgu, gorevID, gorevID)
	if err != nil {
		return nil, fmt.Errorf("the links of task %s: %w", gorevID, err)
	}
	defer releaseCursor(rows)

	var baglantilar []*BaglantiDetay
	for rows.Next() {
		detay := &BaglantiDetay{}
		var kaynak, hedef gorevDegerleri
		taranacak := append(append(detay.taramaHedefleri(), kaynak.taramaHedefleri()...), hedef.taramaHedefleri()...)
		if err := rows.Scan(taranacak...); err != nil {
			return nil, err
		}
		detay.Kaynak, detay.Hedef = kaynak.gorev(), hedef.gorev()
		baglantilar = append(baglantilar, detay)
	}

	return baglantilar, rows.Err()
}

// EngelleyenBaglantilar lists every link of the workspace that holds its target back: a
// walk that looks for a circle follows them
func (vy *VeriYonetici) EngelleyenBaglantilar(ctx context.Context) ([]*Baglanti, error) {
	kosul, args := engelleyenBaglantiKosulu()
	return vy.baglantilarSorgusu(`SELECT id, source_id, target_id, connection_type FROM baglantilar WHERE `+kosul, args...)
}

// baglantilarSorgusu runs a query of the columns of a link and reads its rows
func (vy *VeriYonetici) baglantilarSorgusu(sorgu string, args ...interface{}) ([]*Baglanti, error) {
	rows, err := vy.executor().Query(sorgu, args...)
	if err != nil {
		return nil, err
	}
	defer releaseCursor(rows)

	var baglantilar []*Baglanti
	for rows.Next() {
		b := &Baglanti{}
		if err := rows.Scan(b.taramaHedefleri()...); err != nil {
			return nil, err
		}
		baglantilar = append(baglantilar, b)
	}
	return baglantilar, rows.Err()
}

// AltGorevleriGetir belirtilen görevin doğrudan alt görevlerini getirir
func (vy *VeriYonetici) AltGorevleriGetir(ctx context.Context, parentID string) ([]*Gorev, error) {
	sorgu := `SELECT ` + gorevSutunlari + `
	          FROM gorevler WHERE parent_id = ? ORDER BY created_at`

	rows, err := vy.executor().Query(sorgu, parentID)
	if err != nil {
		return nil, err
	}
	defer releaseCursor(rows)

	var gorevler []*Gorev
	for rows.Next() {
		gorev, err := gorevTara(rows)
		if err != nil {
			return nil, err
		}
		gorevler = append(gorevler, gorev)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	releaseCursor(rows)

	for _, gorev := range gorevler {
		vy.gorevEtiketleriniYukle(gorev)
	}

	return gorevler, nil
}

// UstGorevleriGetir belirtilen görevin tüm üst görev hiyerarşisini getirir
func (vy *VeriYonetici) UstGorevleriGetir(ctx context.Context, gorevID string) ([]*Gorev, error) {
	sorgu := `
		WITH RECURSIVE ust_gorevler AS (
			SELECT g2.id, g2.title, g2.description, g2.status, g2.priority, g2.project_id, g2.parent_id,
			       g2.created_at, g2.updated_at, g2.due_date
			FROM gorevler g1
			JOIN gorevler g2 ON g1.parent_id = g2.id
			WHERE g1.id = ?
			
			UNION
			
			SELECT g.id, g.title, g.description, g.status, g.priority, g.project_id, g.parent_id,
			       g.created_at, g.updated_at, g.due_date
			FROM gorevler g
			INNER JOIN ust_gorevler ug ON ug.parent_id = g.id
		)
		SELECT * FROM ust_gorevler`

	rows, err := vy.executor().Query(sorgu, gorevID)
	if err != nil {
		return nil, err
	}
	defer releaseCursor(rows)

	var gorevler []*Gorev
	for rows.Next() {
		gorev := &Gorev{}
		var projeID, parentID sql.NullString

		err := rows.Scan(
			&gorev.ID,
			&gorev.Title,
			&gorev.Description,
			&gorev.Status,
			&gorev.Priority,
			&projeID,
			&parentID,
			&gorev.CreatedAt,
			&gorev.UpdatedAt,
			&gorev.DueDate,
		)
		if err != nil {
			return nil, err
		}

		if projeID.Valid {
			gorev.ProjeID = projeID.String
		}
		if parentID.Valid {
			gorev.ParentID = parentID.String
		}

		gorevler = append(gorevler, gorev)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return gorevler, nil
}

// GorevHiyerarsiGetir bir görevin tam hiyerarşi bilgilerini getirir
func (vy *VeriYonetici) GorevHiyerarsiGetir(ctx context.Context, gorevID string) (*GorevHiyerarsi, error) {
	// Ana görevi getir
	gorev, err := vy.GorevGetir(ctx, gorevID)
	if err != nil {
		return nil, err
	}

	// Üst görevleri getir
	ustGorevler, err := vy.UstGorevleriGetir(ctx, gorevID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	// Alt görev istatistiklerini hesapla
	sorgu := `
		WITH RECURSIVE alt_gorevler AS (
			SELECT id, status
			FROM gorevler
			WHERE parent_id = ?
			
			UNION
			
			SELECT g.id, g.status
			FROM gorevler g
			INNER JOIN alt_gorevler ag ON g.parent_id = ag.id
		)
		SELECT 
			COUNT(*) as toplam,
			COALESCE(SUM(CASE WHEN status = 'tamamlandi' THEN 1 ELSE 0 END), 0) as tamamlanan,
			COALESCE(SUM(CASE WHEN status = 'devam_ediyor' THEN 1 ELSE 0 END), 0) as devam_eden,
			COALESCE(SUM(CASE WHEN status = 'beklemede' THEN 1 ELSE 0 END), 0) as beklemede
		FROM alt_gorevler`

	var toplam, tamamlanan, devamEden, beklemede int
	err = vy.executor().QueryRow(sorgu, gorevID).Scan(&toplam, &tamamlanan, &devamEden, &beklemede)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	// İlerleme yüzdesini hesapla
	var ilerlemeYuzdesi float64
	if toplam > 0 {
		ilerlemeYuzdesi = (float64(tamamlanan) / float64(toplam)) * 100
	} else if gorev.Status == constants.TaskStatusCompleted {
		ilerlemeYuzdesi = 100
	}

	return &GorevHiyerarsi{
		Gorev:              gorev,
		ParentTasks:        ustGorevler,
		TotalSubtasks:      toplam,
		CompletedSubtasks:  tamamlanan,
		InProgressSubtasks: devamEden,
		PendingSubtasks:    beklemede,
		ProgressPercentage: ilerlemeYuzdesi,
	}, nil
}

// ParentIDGuncelle bir görevin parent_id'sini günceller
func (vy *VeriYonetici) ParentIDGuncelle(ctx context.Context, gorevID, yeniParentID string) error {
	// Önce circular dependency kontrolü yap
	if yeniParentID != "" {
		daireVar, err := vy.DaireBagimliligiKontrolEt(ctx, gorevID, yeniParentID)
		if err != nil {
			return err
		}
		if daireVar {
			return invalidInput(ctx, "error.circularDependency", nil)
		}
	}

	var sorgu string
	var err error

	if yeniParentID == "" {
		sorgu = `UPDATE gorevler SET parent_id = NULL, updated_at = CURRENT_TIMESTAMP WHERE id = ?`
		_, err = vy.executor().Exec(sorgu, gorevID)
	} else {
		sorgu = `UPDATE gorevler SET parent_id = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`
		_, err = vy.executor().Exec(sorgu, yeniParentID, gorevID)
	}

	return err
}

// DaireBagimliligiKontrolEt bir görevin belirtilen parent'a taşınması durumunda dairesel bağımlılık oluşup oluşmayacağını kontrol eder
func (vy *VeriYonetici) DaireBagimliligiKontrolEt(ctx context.Context, gorevID, hedefParentID string) (bool, error) {
	// Kendisine parent olamaz
	if gorevID == hedefParentID {
		return true, nil
	}

	// Hedef parent'ın üst hiyerarşisinde gorevID var mı kontrol et
	sorgu := `
		WITH RECURSIVE ust_gorevler AS (
			SELECT id, parent_id
			FROM gorevler
			WHERE id = ?
			
			UNION
			
			SELECT g.id, g.parent_id
			FROM gorevler g
			INNER JOIN ust_gorevler ug ON g.id = ug.parent_id
		)
		SELECT COUNT(*) FROM ust_gorevler WHERE id = ?`

	var count int
	err := vy.executor().QueryRow(sorgu, hedefParentID, gorevID).Scan(&count)
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

// BulkBagimlilikSayilariGetir tüm görevlerin bağımlılık sayılarını tek sorguda hesaplar
// Bu N+1 sorgu problemini çözer ve performansı büyük ölçüde artırır
func (vy *VeriYonetici) BulkBagimlilikSayilariGetir(gorevIDs []string) (map[string]int, error) {
	if len(gorevIDs) == 0 {
		return make(map[string]int), nil
	}

	isaretler, engelKosulu, args := sayilacakBaglantilar(gorevIDs)

	sorgu := fmt.Sprintf(`
		SELECT target_id, COUNT(*) as bagli_sayi
		FROM baglantilar 
		WHERE target_id IN (%s) AND %s
		GROUP BY target_id
	`, isaretler, engelKosulu)

	rows, err := vy.executor().Query(sorgu, args...)
	if err != nil {
		return nil, err
	}
	defer releaseCursor(rows)

	result := make(map[string]int)
	for rows.Next() {
		var gorevID string
		var count int
		if err := rows.Scan(&gorevID, &count); err != nil {
			return nil, err
		}
		result[gorevID] = count
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

// BulkTamamlanmamiaBagimlilikSayilariGetir tüm görevlerin tamamlanmamış bağımlılık sayılarını hesaplar
func (vy *VeriYonetici) BulkTamamlanmamiaBagimlilikSayilariGetir(gorevIDs []string) (map[string]int, error) {
	if len(gorevIDs) == 0 {
		return make(map[string]int), nil
	}

	isaretler, engelKosulu, args := sayilacakBaglantilar(gorevIDs)

	sorgu := fmt.Sprintf(`
		SELECT b.target_id, COUNT(*) as tamamlanmamis_sayi
		FROM baglantilar b
		INNER JOIN gorevler g ON b.source_id = g.id
		WHERE b.target_id IN (%s) AND %s AND g.status != 'tamamlandi'
		GROUP BY b.target_id
	`, isaretler, engelKosulu)

	rows, err := vy.executor().Query(sorgu, args...)
	if err != nil {
		return nil, err
	}
	defer releaseCursor(rows)

	result := make(map[string]int)
	for rows.Next() {
		var gorevID string
		var count int
		if err := rows.Scan(&gorevID, &count); err != nil {
			return nil, err
		}
		result[gorevID] = count
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

// BulkBuGoreveBagimliSayilariGetir tüm görevlere bağımlı olan görev sayılarını hesaplar
func (vy *VeriYonetici) BulkBuGoreveBagimliSayilariGetir(gorevIDs []string) (map[string]int, error) {
	if len(gorevIDs) == 0 {
		return make(map[string]int), nil
	}

	isaretler, engelKosulu, args := sayilacakBaglantilar(gorevIDs)

	// Bu göreve bağımlı olan görevleri say (bu görev kaynak olduğu bağlantılar)
	sorgu := fmt.Sprintf(`
		SELECT b.source_id, COUNT(*) as bagimli_sayi
		FROM baglantilar b
		WHERE b.source_id IN (%s) AND %s
		GROUP BY b.source_id
	`, isaretler, engelKosulu)

	rows, err := vy.executor().Query(sorgu, args...)
	if err != nil {
		return nil, err
	}
	defer releaseCursor(rows)

	result := make(map[string]int)
	for rows.Next() {
		var gorevID string
		var count int
		if err := rows.Scan(&gorevID, &count); err != nil {
			return nil, err
		}
		result[gorevID] = count
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

// AI Context Management Methods

// AIContextGetir retrieves the current AI context from the database
func (vy *VeriYonetici) AIContextGetir(ctx context.Context) (*AIContext, error) {
	var activeTaskID sql.NullString
	var recentTasksJSON, sessionDataJSON string
	var lastUpdated time.Time

	sorgu := `SELECT active_task_id, recent_tasks, session_data, last_updated FROM ai_context WHERE id = 1`
	err := vy.executor().QueryRow(sorgu).Scan(&activeTaskID, &recentTasksJSON, &sessionDataJSON, &lastUpdated)

	if err != nil {
		if err == sql.ErrNoRows {
			// Initialize default context if not exists
			defaultContext := &AIContext{
				RecentTasks: []string{},
				SessionData: make(map[string]interface{}),
				LastUpdated: time.Now(),
			}
			// Save the default context
			if err := vy.AIContextKaydet(ctx, defaultContext); err != nil {
				return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.contextInitializationFailed", map[string]interface{}{"Error": err}))
			}
			return defaultContext, nil
		}
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.contextRetrievalFailed", map[string]interface{}{"Error": err}))
	}

	// Parse JSON fields
	var recentTasks []string
	if err := json.Unmarshal([]byte(recentTasksJSON), &recentTasks); err != nil {
		recentTasks = []string{}
	}

	var sessionData map[string]interface{}
	if err := json.Unmarshal([]byte(sessionDataJSON), &sessionData); err != nil {
		sessionData = make(map[string]interface{})
	}

	context := &AIContext{
		RecentTasks: recentTasks,
		SessionData: sessionData,
		LastUpdated: lastUpdated,
	}

	if activeTaskID.Valid {
		context.ActiveTaskID = activeTaskID.String
	}

	return context, nil
}

// AIContextKaydet saves the AI context to the database
func (vy *VeriYonetici) AIContextKaydet(ctx context.Context, context *AIContext) error {
	recentTasksJSON, err := json.Marshal(context.RecentTasks)
	if err != nil {
		return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.jsonMarshalFailed", map[string]interface{}{"Field": "recent_tasks", "Error": err}))
	}

	sessionDataJSON, err := json.Marshal(context.SessionData)
	if err != nil {
		return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.jsonMarshalFailed", map[string]interface{}{"Field": "session_data", "Error": err}))
	}

	var activeTaskID *string
	if context.ActiveTaskID != "" {
		activeTaskID = &context.ActiveTaskID
	}

	sorgu := `
		INSERT OR REPLACE INTO ai_context (id, active_task_id, recent_tasks, session_data, last_updated)
		VALUES (1, ?, ?, ?, ?)`

	_, err = vy.executor().Exec(sorgu, activeTaskID, string(recentTasksJSON), string(sessionDataJSON), time.Now())
	if err != nil {
		return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.contextSaveFailed", map[string]interface{}{"Error": err}))
	}

	return nil
}

// aiInteraksiyonEklemeSorgusu is the statement that stores one AI interaction
const aiInteraksiyonEklemeSorgusu = "INSERT INTO ai_interactions (task_id, action_type, context, timestamp) VALUES (?, ?, ?, ?)"

// AIInteractionKaydet records an AI interaction
func (vy *VeriYonetici) AIInteractionKaydet(ctx context.Context, interaction *AIInteraction) error {
	_, err := vy.executor().Exec(aiInteraksiyonEklemeSorgusu, interaction.GorevID, interaction.ActionType, interaction.Context, time.Now())
	if err != nil {
		return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.interactionSaveFailed", map[string]interface{}{"Error": err}))
	}

	return nil
}

// aiInteraksiyonSorgusu lists the columns of an AI interaction
const aiInteraksiyonSorgusu = `SELECT id, task_id, action_type, context, timestamp FROM ai_interactions`

// aiInteraksiyonlariOku reads the interactions of the rows of aiInteraksiyonSorgusu
func aiInteraksiyonlariOku(rows *sql.Rows) ([]*AIInteraction, error) {
	var interactions []*AIInteraction
	for rows.Next() {
		var interaction AIInteraction
		var contextStr sql.NullString
		if err := rows.Scan(&interaction.ID, &interaction.GorevID, &interaction.ActionType, &contextStr, &interaction.Timestamp); err != nil {
			return nil, err
		}
		if contextStr.Valid {
			interaction.Context = contextStr.String
		}
		interactions = append(interactions, &interaction)
	}

	return interactions, rows.Err()
}

// AIInteractionlariGetir retrieves the most recent AI interactions
func (vy *VeriYonetici) AIInteractionlariGetir(ctx context.Context, limit int) ([]*AIInteraction, error) {
	if limit <= 0 {
		limit = 10
	}

	rows, err := vy.executor().Query(aiInteraksiyonSorgusu+" ORDER BY timestamp DESC LIMIT ?", limit)
	if err != nil {
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.interactionQueryFailed", map[string]interface{}{"Error": err}))
	}
	defer releaseCursor(rows)

	return aiInteraksiyonlariOku(rows)
}

// AITodayInteractionlariGetir retrieves today's AI interactions
func (vy *VeriYonetici) AITodayInteractionlariGetir(ctx context.Context) ([]*AIInteraction, error) {
	today := time.Now().Truncate(24 * time.Hour)
	tomorrow := today.Add(24 * time.Hour)

	rows, err := vy.executor().Query(aiInteraksiyonSorgusu+" WHERE timestamp >= ? AND timestamp < ? ORDER BY timestamp DESC", today, tomorrow)
	if err != nil {
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.todayInteractionQueryFailed", map[string]interface{}{"Error": err}))
	}
	defer releaseCursor(rows)

	return aiInteraksiyonlariOku(rows)
}

// GorevAIInteraksiyonlariGetir lists the AI interactions about the tasks, oldest first
func (vy *VeriYonetici) GorevAIInteraksiyonlariGetir(ctx context.Context, gorevIDleri []string) ([]*AIInteraction, error) {
	if len(gorevIDleri) == 0 {
		return nil, nil
	}

	isaretler, args := degerListesi(gorevIDleri)
	rows, err := vy.executor().Query(aiInteraksiyonSorgusu+fmt.Sprintf(" WHERE task_id IN (%s) ORDER BY timestamp", isaretler), args...)
	if err != nil {
		return nil, errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.interactionQueryFailed", map[string]interface{}{"Error": err}))
	}
	defer releaseCursor(rows)

	return aiInteraksiyonlariOku(rows)
}

// AIInteraksiyonlariEkle stores the interactions with the timestamps they carry, as an
// import does with the ones of its file. They are written in one transaction: an
// interaction the database refuses leaves none of them written.
func (vy *VeriYonetici) AIInteraksiyonlariEkle(ctx context.Context, interactions []*AIInteraction) error {
	if len(interactions) == 0 {
		return nil
	}

	tx, err := vy.begin()
	if err != nil {
		return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.transactionFailed", map[string]interface{}{"Error": err}))
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.Prepare(aiInteraksiyonEklemeSorgusu)
	if err != nil {
		return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.insertPrepFailed", map[string]interface{}{"Error": err}))
	}
	defer func() { _ = stmt.Close() }()

	for _, interaction := range interactions {
		if _, err := stmt.Exec(interaction.GorevID, interaction.ActionType, interaction.Context, interaction.Timestamp); err != nil {
			return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.interactionSaveFailed", map[string]interface{}{"Error": err}))
		}
	}

	return tx.Commit()
}

// degerListesi gives the question marks of an IN list, one for every value, and the
// values as the arguments of the query
func degerListesi(degerler []string) (string, []interface{}) {
	isaretler := make([]string, len(degerler))
	args := make([]interface{}, len(degerler))
	for i, deger := range degerler {
		isaretler[i] = "?"
		args[i] = deger
	}

	return strings.Join(isaretler, ","), args
}

// sayilacakBaglantilar prepares what the three counts of a task's links share: the
// question marks of the tasks, a condition and the arguments of the query. Only the
// links that hold their target back are counted: a relation holds nothing back, so it
// is no dependency.
func sayilacakBaglantilar(gorevIDs []string) (isaretler, kosul string, args []interface{}) {
	isaretler, gorevArgs := degerListesi(gorevIDs)
	kosul, kosulArgs := engelleyenBaglantiKosulu()
	return isaretler, kosul, append(gorevArgs, kosulArgs...)
}

// engelleyenBaglantiKosulu is the condition and the arguments that pick the links that
// hold their target back: every link but a relation
func engelleyenBaglantiKosulu() (string, []interface{}) {
	iliskiler, args := degerListesi(constants.RelationDependencyTypes())
	return "connection_type NOT IN (" + iliskiler + ")", args
}

// AILastInteractionGuncelle updates the last AI interaction timestamp for a task
func (vy *VeriYonetici) AILastInteractionGuncelle(ctx context.Context, taskID string, timestamp time.Time) error {
	sorgu := `UPDATE gorevler SET last_ai_interaction = ? WHERE id = ?`

	_, err := vy.executor().Exec(sorgu, timestamp, taskID)
	if err != nil {
		return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.lastInteractionUpdateFailed", map[string]interface{}{"TaskID": taskID, "Error": err}))
	}

	return nil
}

// AIEtkilemasimKaydet saves an AI interaction record
func (vy *VeriYonetici) AIEtkilemasimKaydet(ctx context.Context, taskID string, interactionType, data, sessionID string) error {
	// For now, we'll use the existing AIInteractionKaydet method
	// This is a simplified implementation that matches the interface
	interaction := &AIInteraction{
		GorevID:    taskID,
		ActionType: interactionType,
		Context:    data,
		Timestamp:  time.Now(),
	}
	return vy.AIInteractionKaydet(ctx, interaction)
}

// GorevSonAIEtkilesiminiGuncelle updates the last AI interaction timestamp for a task
func (vy *VeriYonetici) GorevSonAIEtkilesiminiGuncelle(ctx context.Context, taskID string, timestamp time.Time) error {
	return vy.AILastInteractionGuncelle(ctx, taskID, timestamp)
}

// GorevDosyaYoluEkle adds a file path to a task
func (vy *VeriYonetici) GorevDosyaYoluEkle(ctx context.Context, taskID string, path string) error {
	// Insert file path for task into task_file_paths table
	query := `
		INSERT INTO task_file_paths (task_id, file_path)
		VALUES (?, ?)
		ON CONFLICT(task_id, file_path) DO UPDATE SET updated_at = CURRENT_TIMESTAMP
	`
	_, err := vy.executor().Exec(query, taskID, path)
	if err != nil {
		return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.filePathAddFailed", map[string]interface{}{"Error": err}))
	}
	return nil
}

// GorevDosyaYoluSil removes a file path from a task
func (vy *VeriYonetici) GorevDosyaYoluSil(ctx context.Context, taskID string, path string) error {
	// Delete file path from task_file_paths table
	query := `
		DELETE FROM task_file_paths
		WHERE task_id = ? AND file_path = ?
	`
	result, err := vy.executor().Exec(query, taskID, path)
	if err != nil {
		return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.filePathRemoveFailed", map[string]interface{}{"Error": err}))
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.filePathNotFound"))
	}

	return nil
}

// GorevDosyaYollariGetir gets all file paths for a task
func (vy *VeriYonetici) GorevDosyaYollariGetir(taskID string) ([]string, error) {
	// Query file paths from task_file_paths table
	query := `
		SELECT file_path
		FROM task_file_paths
		WHERE task_id = ?
		ORDER BY created_at ASC
	`

	rows, err := vy.executor().Query(query, taskID)
	if err != nil {
		return nil, errors.New(i18n.T("error.filePathQueryFailed", map[string]interface{}{"Error": err}))
	}
	defer releaseCursor(rows)

	var paths []string
	for rows.Next() {
		var path string
		if err := rows.Scan(&path); err != nil {
			return nil, errors.New(i18n.T("error.filePathReadFailed", map[string]interface{}{"Error": err}))
		}
		paths = append(paths, path)
	}

	if err := rows.Err(); err != nil {
		return nil, errors.New(i18n.T("error.rowIterationError", map[string]interface{}{"Error": err}))
	}

	return paths, nil
}

// DosyaYoluGorevleriGetir gets all tasks associated with a file path
func (vy *VeriYonetici) DosyaYoluGorevleriGetir(path string) ([]string, error) {
	// Query task IDs from task_file_paths table
	query := `
		SELECT task_id
		FROM task_file_paths
		WHERE file_path = ?
		ORDER BY created_at ASC
	`

	rows, err := vy.executor().Query(query, path)
	if err != nil {
		return nil, errors.New(i18n.T("error.tasksQueryFailed", map[string]interface{}{"Error": err}))
	}
	defer releaseCursor(rows)

	var taskIDs []string
	for rows.Next() {
		var taskID string
		if err := rows.Scan(&taskID); err != nil {
			return nil, errors.New(i18n.T("error.taskIdReadFailed", map[string]interface{}{"Error": err}))
		}
		taskIDs = append(taskIDs, taskID)
	}

	if err := rows.Err(); err != nil {
		return nil, errors.New(i18n.T("error.rowIterationError", map[string]interface{}{"Error": err}))
	}

	return taskIDs, nil
}

// repairMigrationStateIfNeeded writes the records of the migrations of a database which
// holds what they made and none of their records (see repairMigrationState). A database
// which holds nothing gets no record: its migrations run from the first
func (vy *VeriYonetici) repairMigrationStateIfNeeded() error {
	var recorded int
	// The records cannot be read: the migrations run as they would anyway
	if err := vy.executor().QueryRow("SELECT COUNT(*) FROM schema_migrations").Scan(&recorded); err != nil {
		log.Printf("DEBUG: Could not check migration count: %v", err)
		return nil
	}
	if recorded > 0 {
		return nil
	}

	log.Printf("DEBUG: No migrations recorded, checking what the database holds")
	return vy.repairMigrationState()
}

// repairMigrationState writes the records of the migrations a database already holds, for
// a database which lost them. Every migration which cannot run twice is listed with the
// traces it left: the migration is applied when the database holds every trace of one of
// its groups, a table (table:name), an index (index:name) or a column
// (column:table.column). A migration which can run again without harm, one that recreates
// a trigger, only updates rows or drops a table if it is there, is not listed: the runner
// applies it once more. A migration which is listed here and left the database in another
// way runs twice and fails: TestADatabaseWhichLostItsMigrationRecordsOpensAgain goes
// through every version
func (vy *VeriYonetici) repairMigrationState() error {
	log.Printf("DEBUG: Starting migration state repair")

	migrations := []struct {
		version int
		izler   [][]string
	}{
		{1, [][]string{{"table:projeler", "table:gorevler", "table:baglantilar", "table:aktif_proje"}}},
		// The due date column got its English name from migration 11
		{2, [][]string{{"column:gorevler.son_tarih"}, {"column:gorevler.due_date"}}},
		{3, [][]string{{"table:etiketler", "table:gorev_etiketleri"}}},
		{4, [][]string{{"table:gorev_templateleri"}}},
		{5, [][]string{{"column:gorevler.parent_id"}}},
		{6, [][]string{{"table:ai_interactions", "table:ai_context"}}},
		{7, [][]string{{"index:idx_baglantilar_kaynak_id"}}},
		{8, [][]string{{"table:task_file_paths", "table:file_watcher_config"}}},
		{9, [][]string{{"column:gorev_templateleri.alias"}}},
		{10, [][]string{{"table:gorevler_fts", "table:filter_profiles", "table:search_history"}}},
		// The columns these renamed, and the indexes of 14, have no IF NOT EXISTS
		{11, [][]string{{"column:gorevler.title", "column:baglantilar.source_id", "column:aktif_proje.project_id"}}},
		{12, [][]string{{"column:gorev_templateleri.language_code", "column:gorev_templateleri.base_template_id"}}},
		{13, [][]string{{"column:gorevler.workspace_id", "column:ai_interactions.workspace_id", "column:search_history.workspace_id"}}},
		{14, [][]string{{"table:ai_providers", "table:ai_models", "table:ai_operations", "table:ai_prompt_templates"}}},
	}

	for _, migration := range migrations {
		if !vy.izGrubuVar(migration.izler) {
			continue
		}
		if _, err := vy.executor().Exec("INSERT OR IGNORE INTO schema_migrations (version) VALUES (?)", migration.version); err != nil {
			log.Printf("WARNING: Failed to record migration %d during repair: %v", migration.version, err)
		} else {
			log.Printf("DEBUG: Marked migration %d as applied during repair", migration.version)
		}
	}

	log.Printf("DEBUG: Migration state repair completed")
	return nil
}

// izGrubuVar says whether the database holds every trace of one of the groups
func (vy *VeriYonetici) izGrubuVar(gruplar [][]string) bool {
	for _, grup := range gruplar {
		if izlerVar(vy.db, grup) {
			return true
		}
	}
	return false
}

// izlerVar says whether the database holds every trace named, in the form
// repairMigrationState lists them. A lookup which fails says no, as a part that is not
// there does
func izlerVar(db *sql.DB, izler []string) bool {
	for _, iz := range izler {
		kind, name, _ := strings.Cut(iz, ":")
		query := "SELECT COUNT(*) FROM sqlite_master WHERE type=? AND name=?"
		args := []interface{}{kind, name}
		if kind == "column" {
			table, column, _ := strings.Cut(name, ".")
			query = "SELECT COUNT(*) FROM pragma_table_info(?) WHERE name=?"
			args = []interface{}{table, column}
		}

		var found int
		if err := db.QueryRow(query, args...).Scan(&found); err != nil || found == 0 {
			return false
		}
	}
	return true
}

// AIProviderYap represents AI provider configuration for a project
type AIProviderYap struct {
	ID        string
	ProjectID string
	Provider  string
	// APIKey is the key of the provider as the database holds it: sealed with the
	// key of the user, or in clear for a record which an older version wrote and
	// could not be sealed since. OpenedAPIKey gives the key
	APIKey      string
	Model       string
	Temperature float64
	MaxTokens   int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// OpenedAPIKey gives the key of the provider as the tool which stored it was given.
// A sealed key is opened with the key file of the user: without that file, on
// another machine or for another user, the key is not given and the error names
// the file. A key in clear is given as it is
func (config *AIProviderYap) OpenedAPIKey() (string, error) {
	if !secret.Sealed(config.APIKey) {
		return config.APIKey, nil
	}
	sealing, err := secret.Load(secret.DefaultPath())
	if err != nil {
		return "", fmt.Errorf("open the key of the AI provider: %w", err)
	}
	plain, err := sealing.Open(config.APIKey)
	if err != nil {
		return "", fmt.Errorf("open the key of the AI provider: %w", err)
	}
	return plain, nil
}

// AISAProviderKaydet saves AI provider configuration for a project. The key is
// sealed before it is stored: the database never holds it in clear
func (vy *VeriYonetici) AISAProviderKaydet(ctx context.Context, projectID, provider, apiKey, model string, temperature float64, maxTokens int) error {
	// Check if ai_providers table exists
	var tableExists int
	err := vy.executor().QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='ai_providers'").Scan(&tableExists)
	if err != nil || tableExists == 0 {
		return fmt.Errorf("ai_providers table does not exist - migration 000014 may not have been applied")
	}

	now := time.Now()

	// The database never holds the key in clear
	sealed, err := sealAPIKey(apiKey)
	if err != nil {
		return err
	}

	// Use INSERT OR REPLACE to handle both new and existing configurations
	// The unique constraint is on (project_id, workspace_id)
	query := `
		INSERT INTO ai_providers (id, project_id, provider, api_key_encrypted, model, temperature, max_tokens, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(project_id, workspace_id) DO UPDATE SET
			provider = excluded.provider,
			api_key_encrypted = excluded.api_key_encrypted,
			model = excluded.model,
			temperature = excluded.temperature,
			max_tokens = excluded.max_tokens,
			updated_at = excluded.updated_at
	`
	_, err = vy.executor().Exec(query, uuid.New().String(), projectID, provider, sealed, model, temperature, maxTokens, now, now)
	if err != nil {
		return fmt.Errorf("failed to save AI provider config: %w", err)
	}

	return nil
}

// sealAPIKey seals the key of a provider with the key which seals, which is made
// when no file holds it yet
func sealAPIKey(apiKey string) (string, error) {
	sealing, err := secret.LoadOrCreate(secret.DefaultPath())
	if err != nil {
		return "", fmt.Errorf("seal the key of the AI provider: %w", err)
	}
	sealed, err := sealing.Seal(apiKey)
	if err != nil {
		return "", fmt.Errorf("seal the key of the AI provider: %w", err)
	}
	return sealed, nil
}

// AISAProviderGetir retrieves AI provider configuration for a project
func (vy *VeriYonetici) AISAProviderGetir(ctx context.Context, projectID string) (*AIProviderYap, error) {
	var config AIProviderYap

	query := `
		SELECT id, project_id, provider, api_key_encrypted, model, temperature, max_tokens, created_at, updated_at
		FROM ai_providers
		WHERE project_id = ?
		LIMIT 1
	`
	err := vy.executor().QueryRowContext(ctx, query, projectID).Scan(
		&config.ID,
		&config.ProjectID,
		&config.Provider,
		&config.APIKey,
		&config.Model,
		&config.Temperature,
		&config.MaxTokens,
		&config.CreatedAt,
		&config.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Not configured
		}
		return nil, fmt.Errorf("failed to get AI provider config: %w", err)
	}

	if !secret.Sealed(config.APIKey) {
		// A record which an older version of the server wrote holds the key in clear
		vy.sealClearAPIKey(ctx, &config)
	}

	return &config, nil
}

// sealClearAPIKeys seals the key of every record of the database which holds it
// in clear. It runs when the database is opened: a key which an older version of
// the server left in clear does not wait for its first read. A record which
// cannot be read or sealed keeps its key, that is said in the log, and the
// server goes on
func (vy *VeriYonetici) sealClearAPIKeys(ctx context.Context) {
	const query = "SELECT id, project_id, api_key_encrypted FROM ai_providers"
	records, err := vy.executor().QueryContext(ctx, query)
	if err != nil {
		log.Printf("The keys of the AI providers could not be read to seal the ones held in clear: %v", err)
		return
	}

	// Every record is read before one is written: the read holds a connection
	// of the pool
	var clear []*AIProviderYap
	for records.Next() {
		var record AIProviderYap
		if err := records.Scan(&record.ID, &record.ProjectID, &record.APIKey); err != nil {
			log.Printf("A configuration of an AI provider could not be read to seal its key: %v", err)
			continue
		}
		if !secret.Sealed(record.APIKey) {
			clear = append(clear, &record)
		}
	}
	releaseCursor(records)
	if err := records.Err(); err != nil {
		log.Printf("The keys of the AI providers could not be read to seal the ones held in clear: %v", err)
		return
	}

	for _, record := range clear {
		vy.sealClearAPIKey(ctx, record)
	}
}

// sealClearAPIKey seals the key of a record which holds it in clear: when the
// database is opened (see sealClearAPIKeys), or when the record is read and was
// written in clear since. The record keeps its time of update: it was not changed
// by its user. A key which cannot be sealed is given in clear all the same, and
// that is said in the log once for a record
func (vy *VeriYonetici) sealClearAPIKey(ctx context.Context, config *AIProviderYap) {
	sealed, err := sealAPIKey(config.APIKey)
	if err == nil {
		const query = "UPDATE ai_providers SET api_key_encrypted = ? WHERE id = ?"
		if _, err = vy.executor().ExecContext(ctx, query, sealed, config.ID); err == nil {
			config.APIKey = sealed
			return
		}
	}
	if _, said := vy.keysInClear.LoadOrStore(config.ID, true); !said {
		log.Printf("The key of the AI provider of the project %s is held in clear and could not be sealed: %v", config.ProjectID, err)
	}
}

// AISAConfigureKontrol checks if AI is configured for a project
func (vy *VeriYonetici) AISAConfigureKontrol(ctx context.Context, projectID string) bool {
	config, err := vy.AISAProviderGetir(ctx, projectID)
	if err != nil || config == nil {
		return false
	}
	return config.Provider != ""
}
