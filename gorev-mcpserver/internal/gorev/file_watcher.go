package gorev

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/msenol/gorev/internal/i18n"
)

// FileWatcher monitors file system changes and automatically updates related tasks
type FileWatcher struct {
	// watcher watches the file system. It is made when the first path is watched
	// (see watch): a workspace which watches no file holds no instance of inotify,
	// of which a user may hold a limited number
	watcher      *fsnotify.Watcher
	veriYonetici VeriYoneticiInterface
	ctx          context.Context
	cancel       context.CancelFunc
	mu           sync.RWMutex

	// Watched paths and their associated task IDs
	watchedPaths map[string][]string

	// Task-to-paths mapping for easy cleanup
	taskPaths map[string][]string

	// Configuration
	config FileWatcherConfig
}

// FileWatcherConfig holds configuration for file watching
type FileWatcherConfig struct {
	// Extensions to watch (e.g., [".go", ".js", ".py"])
	WatchedExtensions []string

	// Patterns to ignore (e.g., ["node_modules", ".git", "*.tmp"])
	IgnorePatterns []string

	// Debounce duration to avoid multiple events for same file
	DebounceDuration time.Duration

	// Auto-update task status on file changes
	AutoUpdateStatus bool

	// Maximum file size to watch (in bytes)
	MaxFileSize int64
}

// DefaultFileWatcherConfig returns sensible defaults
func DefaultFileWatcherConfig() FileWatcherConfig {
	return FileWatcherConfig{
		WatchedExtensions: []string{".go", ".js", ".ts", ".py", ".java", ".cpp", ".c", ".h", ".md", ".txt", ".json", ".yaml", ".yml"},
		IgnorePatterns:    []string{"node_modules", ".git", ".vscode", "vendor", "build", "dist", "*.tmp", "*.log", "*.swp"},
		DebounceDuration:  500 * time.Millisecond,
		AutoUpdateStatus:  true,
		MaxFileSize:       10 * 1024 * 1024, // 10MB
	}
}

// FileChangeEvent represents a file system change event
type FileChangeEvent struct {
	Path      string    `json:"path"`
	Operation string    `json:"operation"` // "create", "write", "remove", "rename"
	Timestamp time.Time `json:"timestamp"`
	TaskIDs   []string  `json:"task_ids"`
}

// NewFileWatcher creates a new file system watcher, which watches again the paths
// the tasks of the workspace watched before
func NewFileWatcher(veriYonetici VeriYoneticiInterface, config FileWatcherConfig) (*FileWatcher, error) {
	ctx, cancel := context.WithCancel(context.Background())

	fw := &FileWatcher{
		veriYonetici: veriYonetici,
		ctx:          ctx,
		cancel:       cancel,
		watchedPaths: make(map[string][]string),
		taskPaths:    make(map[string][]string),
		config:       config,
	}

	// Load existing file watches from database
	saved, err := fw.watchesSavedInDatabase()
	if err != nil {
		log.Printf("Warning: failed to load file watches from database: %v", err)
		// Don't fail initialization, continue with empty watches
		return fw, nil
	}
	if len(saved) == 0 {
		return fw, nil
	}

	// The workspace watched files before: its watcher is made now, to watch them
	// again. One which watched none makes it when a path is first watched. The
	// paths are remembered under the lock, as they are when a path is added later:
	// the loop of the events reads them under it
	fw.mu.Lock()
	defer fw.mu.Unlock()
	watcher, err := fw.watch()
	if err != nil {
		cancel()
		return nil, err
	}
	for _, watch := range saved {
		// A path which nothing can watch, as one whose directory is gone, is not
		// remembered: no event would tell of its changes
		if err := fw.askToWatch(watcher, watch.path); err != nil {
			log.Printf("Warning: failed to watch again %s for task %s: %v", watch.path, watch.taskID, err)
			continue
		}
		fw.rememberWatch(watch.taskID, watch.path)
	}

	log.Printf("Loaded %d file watches from database", len(saved))
	return fw, nil
}

// watch makes the watcher of the file system when it is not there yet, with the
// loop which reads its events, and gives it. The caller holds fw.mu
func (fw *FileWatcher) watch() (*fsnotify.Watcher, error) {
	if fw.watcher != nil {
		return fw.watcher, nil
	}
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, errors.New(i18n.T("error.fileWatcherCreateFailed", map[string]interface{}{"Error": err}))
	}
	fw.watcher = watcher

	// Start the event processing goroutine
	go fw.processEvents()
	return watcher, nil
}

// savedWatch is a path a task watches
type savedWatch struct {
	taskID string
	path   string
}

// askToWatch asks the file system to watch for a path a task watches. A path it
// watches already is no error. The caller holds fw.mu
func (fw *FileWatcher) askToWatch(watcher *fsnotify.Watcher, path string) error {
	if err := watcher.Add(fw.pathToWatch(path)); err != nil && !strings.Contains(err.Error(), "already watching") {
		return err
	}
	return nil
}

// rememberWatch remembers which task a path is watched for. The caller holds fw.mu
func (fw *FileWatcher) rememberWatch(taskID, path string) {
	fw.watchedPaths[path] = append(fw.watchedPaths[path], taskID)
	fw.taskPaths[taskID] = append(fw.taskPaths[taskID], path)
}

// pathToWatch gives the path the file system is asked to watch for a path a task
// watches: the path itself, or the directory of a file, whose creation and removal
// are told of there
func (fw *FileWatcher) pathToWatch(cleanPath string) string {
	if fw.isDirectory(cleanPath) {
		return cleanPath
	}
	return filepath.Dir(cleanPath)
}

// AddTaskPath associates a file path with a task ID for monitoring
func (fw *FileWatcher) AddTaskPath(ctx context.Context, taskID string, path string) error {
	fw.mu.Lock()
	defer fw.mu.Unlock()

	// Clean and validate path
	cleanPath := filepath.Clean(path)

	// Check if path exists and get info
	info, err := filepath.Glob(cleanPath)
	if err != nil {
		return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.invalidPathPattern", map[string]interface{}{"Error": err}))
	}

	if len(info) == 0 {
		// Path doesn't exist yet, still add it for future monitoring
		log.Printf("Path %s doesn't exist yet, will monitor for creation", cleanPath)
	}

	// Ask the file system to watch for the path. The watcher is made for the first path
	watcher, err := fw.watch()
	if err != nil {
		return err
	}
	if err := fw.askToWatch(watcher, cleanPath); err != nil {
		return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.watcherAddFailed", map[string]interface{}{"Error": err}))
	}

	// Save to database for persistence
	if err := fw.veriYonetici.GorevDosyaYoluEkle(ctx, taskID, cleanPath); err != nil {
		return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.pathSaveFailed", map[string]interface{}{"Error": err}))
	}
	fw.rememberWatch(taskID, cleanPath)

	log.Printf("Added path %s for task %s", cleanPath, taskID)
	return nil
}

// RemoveTaskPath removes monitoring for a specific task-path combination
func (fw *FileWatcher) RemoveTaskPath(ctx context.Context, taskID string, path string) error {
	fw.mu.Lock()
	defer fw.mu.Unlock()

	cleanPath := filepath.Clean(path)

	// Remove task from path's task list
	if tasks, exists := fw.watchedPaths[cleanPath]; exists {
		newTasks := make([]string, 0, len(tasks))
		for _, t := range tasks {
			if t != taskID {
				newTasks = append(newTasks, t)
			}
		}

		if len(newTasks) == 0 {
			// No more tasks watching this path, remove from watcher
			delete(fw.watchedPaths, cleanPath)

			watchPath := fw.pathToWatch(cleanPath)

			// Only remove if no other paths use this watch path
			stillNeeded := false
			for p := range fw.watchedPaths {
				if fw.pathToWatch(p) == watchPath {
					stillNeeded = true
					break
				}
			}

			if !stillNeeded && fw.watcher != nil {
				if err := fw.watcher.Remove(watchPath); err != nil {
					log.Printf("Failed to remove watch path %s: %v", watchPath, err)
				}
			}
		} else {
			fw.watchedPaths[cleanPath] = newTasks
		}
	}

	// Remove path from task's path list
	if paths, exists := fw.taskPaths[taskID]; exists {
		newPaths := make([]string, 0, len(paths))
		for _, p := range paths {
			if p != cleanPath {
				newPaths = append(newPaths, p)
			}
		}

		if len(newPaths) == 0 {
			delete(fw.taskPaths, taskID)
		} else {
			fw.taskPaths[taskID] = newPaths
		}
	}

	// Remove from database
	if err := fw.veriYonetici.GorevDosyaYoluSil(ctx, taskID, cleanPath); err != nil {
		// Log but don't fail - path might not be in DB
		log.Printf("Warning: failed to remove path from database: %v", err)
	}

	log.Printf("Removed path %s for task %s", cleanPath, taskID)
	return nil
}

// RemoveTask removes all paths associated with a task
func (fw *FileWatcher) RemoveTask(ctx context.Context, taskID string) error {
	fw.mu.RLock()
	paths := make([]string, len(fw.taskPaths[taskID]))
	copy(paths, fw.taskPaths[taskID])
	fw.mu.RUnlock()

	for _, path := range paths {
		if err := fw.RemoveTaskPath(ctx, taskID, path); err != nil {
			log.Printf("Error removing path %s for task %s: %v", path, taskID, err)
		}
	}

	return nil
}

// processEvents handles file system events from the watcher
func (fw *FileWatcher) processEvents() {
	debounceMap := make(map[string]*time.Timer)
	debounceMu := sync.Mutex{}

	for {
		select {
		case event, ok := <-fw.watcher.Events:
			if !ok {
				return
			}

			// Skip if file should be ignored
			if fw.shouldIgnore(event.Name) {
				continue
			}

			// Debounce events for the same file
			debounceMu.Lock()
			if timer, exists := debounceMap[event.Name]; exists {
				timer.Stop()
			}

			debounceMap[event.Name] = time.AfterFunc(fw.config.DebounceDuration, func() {
				debounceMu.Lock()
				delete(debounceMap, event.Name)
				debounceMu.Unlock()

				// Stop may have been called while the event was waiting
				if fw.ctx.Err() != nil {
					return
				}

				fw.handleFileEvent(event)
			})
			debounceMu.Unlock()

		case err, ok := <-fw.watcher.Errors:
			if !ok {
				return
			}
			log.Printf("File watcher error: %v", err)

		case <-fw.ctx.Done():
			return
		}
	}
}

// handleFileEvent processes a single file system event
func (fw *FileWatcher) handleFileEvent(event fsnotify.Event) {
	fw.mu.RLock()
	defer fw.mu.RUnlock()

	// Find tasks associated with this file
	var affectedTasks []string
	eventPath := filepath.Clean(event.Name)

	// Check exact path matches
	if tasks, exists := fw.watchedPaths[eventPath]; exists {
		affectedTasks = append(affectedTasks, tasks...)
	}

	// Check if event affects files within watched directories
	for watchedPath, tasks := range fw.watchedPaths {
		if fw.isDirectory(watchedPath) {
			if strings.HasPrefix(eventPath, watchedPath+string(filepath.Separator)) {
				affectedTasks = append(affectedTasks, tasks...)
			}
		}
	}

	// Check if event affects watched files by checking if the file is within a watched parent directory
	for watchedPath, tasks := range fw.watchedPaths {
		if !fw.isDirectory(watchedPath) && filepath.Dir(watchedPath) == filepath.Dir(eventPath) {
			if matched, _ := filepath.Match(filepath.Base(watchedPath), filepath.Base(eventPath)); matched {
				affectedTasks = append(affectedTasks, tasks...)
			}
		}
	}

	if len(affectedTasks) == 0 {
		return
	}

	// Remove duplicates
	taskMap := make(map[string]bool)
	uniqueTasks := make([]string, 0, len(affectedTasks))
	for _, taskID := range affectedTasks {
		if !taskMap[taskID] {
			taskMap[taskID] = true
			uniqueTasks = append(uniqueTasks, taskID)
		}
	}

	// Create change event
	changeEvent := FileChangeEvent{
		Path:      eventPath,
		Operation: fw.eventOpToString(event.Op),
		Timestamp: time.Now(),
		TaskIDs:   uniqueTasks,
	}

	// Log the event
	log.Printf("File change detected: %s %s (affects tasks: %v)", changeEvent.Operation, changeEvent.Path, uniqueTasks)

	// Update affected tasks
	for _, taskID := range uniqueTasks {
		if err := fw.updateTaskOnFileChange(fw.ctx, taskID, changeEvent); err != nil {
			log.Printf("Error updating task %s for file change: %v", taskID, err)
		}
	}
}

// updateTaskOnFileChange updates a task based on file system changes
func (fw *FileWatcher) updateTaskOnFileChange(ctx context.Context, taskID string, event FileChangeEvent) error {
	// Get current task
	gorev, err := fw.veriYonetici.GorevGetir(ctx, taskID)
	if err != nil {
		return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.taskGetFailed", map[string]interface{}{"TaskID": taskID, "Error": err}))
	}

	// Create interaction record
	interactionData, _ := json.Marshal(map[string]interface{}{
		"file_change":    event,
		"auto_generated": true,
	})

	// Record the file change interaction
	if err := fw.veriYonetici.AIEtkilemasimKaydet(ctx, taskID, "file_change", string(interactionData), "file_watcher"); err != nil {
		log.Printf("Failed to record AI interaction for task %s: %v", taskID, err)
	}

	// Auto-update task status if configured. The rule of a change of status holds for an
	// automatic start too: a task which waits for a task that is not completed is left
	// pending, and the change of the file is recorded above either way
	if fw.config.AutoUpdateStatus && (event.Operation == "write" || event.Operation == "create") {
		basladi, err := otomatikBaslat(ctx, fw.veriYonetici, gorev)
		if err != nil {
			return errors.New(i18n.TWithLang(i18n.FromContext(ctx), "error.statusUpdateFailed", map[string]interface{}{"Error": err}))
		}
		if basladi {
			log.Printf("Auto-transitioned task %s to in-progress due to file changes", taskID)
		}
	}

	// Update last AI interaction timestamp
	if err := fw.veriYonetici.GorevSonAIEtkilesiminiGuncelle(ctx, taskID, time.Now()); err != nil {
		log.Printf("Failed to update last AI interaction for task %s: %v", taskID, err)
	}

	return nil
}

// isDirectory checks if a path represents a directory
func (fw *FileWatcher) isDirectory(path string) bool {
	info, err := filepath.Glob(path)
	if err != nil {
		return false
	}

	if len(info) == 0 {
		// Path doesn't exist, guess based on extension
		return filepath.Ext(path) == ""
	}

	// Check the first match (for glob patterns)
	if len(info) > 0 {
		stat, err := filepath.Glob(info[0])
		return err == nil && len(stat) > 0 && filepath.Ext(stat[0]) == ""
	}

	return false
}

// shouldIgnore checks if a file should be ignored based on configuration
func (fw *FileWatcher) shouldIgnore(path string) bool {
	// Check file extension
	ext := filepath.Ext(path)
	if len(fw.config.WatchedExtensions) > 0 {
		found := false
		for _, watchedExt := range fw.config.WatchedExtensions {
			if ext == watchedExt {
				found = true
				break
			}
		}
		if !found {
			return true
		}
	}

	// Check ignore patterns
	for _, pattern := range fw.config.IgnorePatterns {
		if matched, _ := filepath.Match(pattern, filepath.Base(path)); matched {
			return true
		}

		// Check if any directory in the path matches the pattern
		parts := strings.Split(filepath.Clean(path), string(filepath.Separator))
		for _, part := range parts {
			if matched, _ := filepath.Match(pattern, part); matched {
				return true
			}
		}
	}

	return false
}

// eventOpToString converts fsnotify.Op to string
func (fw *FileWatcher) eventOpToString(op fsnotify.Op) string {
	switch {
	case op&fsnotify.Create == fsnotify.Create:
		return "create"
	case op&fsnotify.Write == fsnotify.Write:
		return "write"
	case op&fsnotify.Remove == fsnotify.Remove:
		return "remove"
	case op&fsnotify.Rename == fsnotify.Rename:
		return "rename"
	case op&fsnotify.Chmod == fsnotify.Chmod:
		return "chmod"
	default:
		return "unknown"
	}
}

// GetWatchedPaths returns all currently watched paths and their associated tasks
func (fw *FileWatcher) GetWatchedPaths() map[string][]string {
	fw.mu.RLock()
	defer fw.mu.RUnlock()

	result := make(map[string][]string)
	for path, tasks := range fw.watchedPaths {
		result[path] = make([]string, len(tasks))
		copy(result[path], tasks)
	}
	return result
}

// GetTaskPaths returns all paths associated with a specific task
func (fw *FileWatcher) GetTaskPaths(taskID string) []string {
	fw.mu.RLock()
	defer fw.mu.RUnlock()

	if paths, exists := fw.taskPaths[taskID]; exists {
		result := make([]string, len(paths))
		copy(result, paths)
		return result
	}
	return nil
}

// Stop stops the file watcher and cleans up resources. A watcher which never
// watched holds nothing to clean up
func (fw *FileWatcher) Stop() error {
	fw.cancel()
	fw.mu.Lock()
	defer fw.mu.Unlock()
	if fw.watcher == nil {
		return nil
	}
	return fw.watcher.Close()
}

// Close is an alias for Stop() for consistent resource cleanup interface
func (fw *FileWatcher) Close() error {
	return fw.Stop()
}

// GetStats returns statistics about the file watcher
func (fw *FileWatcher) GetStats() map[string]interface{} {
	fw.mu.RLock()
	defer fw.mu.RUnlock()

	return map[string]interface{}{
		"watched_paths_count": len(fw.watchedPaths),
		"watched_tasks_count": len(fw.taskPaths),
		"config":              fw.config,
	}
}

// watchesSavedInDatabase gives the paths the tasks of the workspace watched before
func (fw *FileWatcher) watchesSavedInDatabase() ([]savedWatch, error) {
	// Get all unique task IDs from database
	db, err := fw.veriYonetici.GetDB()
	if err != nil {
		return nil, errors.New(i18n.T("error.databaseGetFailed", map[string]interface{}{"Error": err}))
	}

	// If database is nil (e.g., in tests with mocks), there is nothing to load
	if db == nil {
		log.Printf("Database is nil, skipping file watch loading (likely in test mode)")
		return nil, nil
	}

	// Query all task-path mappings
	rows, err := db.Query(`
		SELECT task_id, file_path
		FROM task_file_paths
		ORDER BY task_id, created_at ASC
	`)
	if err != nil {
		return nil, errors.New(i18n.T("error.filePathQueryFailed", map[string]interface{}{"Error": err}))
	}
	defer releaseCursor(rows)

	var saved []savedWatch
	for rows.Next() {
		var taskID, filePath string
		if err := rows.Scan(&taskID, &filePath); err != nil {
			log.Printf("Warning: failed to scan file path row: %v", err)
			continue
		}

		saved = append(saved, savedWatch{taskID: taskID, path: filepath.Clean(filePath)})
	}

	if err := rows.Err(); err != nil {
		return nil, errors.New(i18n.T("error.rowIterationError", map[string]interface{}{"Error": err}))
	}

	return saved, nil
}
