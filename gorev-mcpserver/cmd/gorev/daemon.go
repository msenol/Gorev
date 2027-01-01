package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/msenol/gorev/internal/config"
	"github.com/msenol/gorev/internal/daemon"
	"github.com/msenol/gorev/internal/homedir"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/spf13/cobra"
)

func createDaemonCommand() *cobra.Command {
	var daemonPort string
	var detach bool
	var serverMode string
	var dbPath string

	cmd := &cobra.Command{
		Use:     "daemon",
		Short:   i18n.T("cli.daemon"),
		Long:    i18n.T("cli.daemonLongDescription"),
		Example: i18n.T("cli.daemonExamples"),
		RunE: func(cmd *cobra.Command, args []string) error {
			// Setup server configuration
			cfg := config.DefaultConfig()
			if serverMode != "" {
				cfg.Mode = config.ServerMode(serverMode)
			}
			if dbPath != "" {
				cfg.CentralizedDBPath = dbPath
				applyDBPathFlag(dbPath)
			}
			cfg.Port = daemonPort
			cfg.AllowLocalPaths = cfg.Mode == config.ModeLocal
			config.SetGlobalConfig(cfg)

			if detach {
				return runDetachedDaemon(os.Stderr, daemonPort, serverMode, dbPath)
			}
			return runDaemon(daemonPort)
		},
	}

	cmd.Flags().StringVar(&daemonPort, "port", apiPort(), i18n.T("flags.daemonPort"))
	cmd.Flags().BoolVar(&detach, "detach", false, i18n.T("flags.detach"))
	cmd.Flags().StringVar(&serverMode, "mode", "", i18n.T("flags.serverMode"))
	cmd.Flags().StringVar(&dbPath, "db-path", "", i18n.T("flags.dbPath"))

	return cmd
}

func runDaemon(port string) error {
	cfg := config.GetGlobalConfig()
	log.Printf("🚀 Starting Gorev Daemon on port %s (mode: %s)...", port, cfg.Mode)

	// Claim the lock file: one daemon runs under a home directory. A daemon which
	// runs already, or a process which may be the daemon, hung, keeps its lock
	// file: the refusal names it and is the answer as it is
	if err := daemon.CreateLockFile(os.Getpid(), port, version); err != nil {
		return err
	}
	// Its own lock file goes when the daemon ends: one which names another daemon
	// stays (see daemon.ReleaseLockFile)
	defer func() {
		if err := daemon.ReleaseLockFile(os.Getpid()); err != nil {
			log.Printf("Warning: Failed to remove lock file: %v", err)
		}
	}()

	// Create API server (pure multi-workspace, no legacy single workspace)
	apiServer := newAPIServer(port, nil)

	// Setup signal handling for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start server in background
	errChan := make(chan error, 1)
	go func() {
		if err := apiServer.Start(); err != nil {
			errChan <- fmt.Errorf("%s: %w", i18n.T("error.daemonServerFailed"), err)
		}
	}()

	log.Printf("✅ Gorev Daemon started successfully")
	log.Printf("📦 Mode: %s", cfg.Mode)
	if cfg.Mode == config.ModeCentralized {
		log.Printf("💾 Database: %s", cfg.CentralizedDBPath)
	} else {
		log.Printf("💾 Database: Per-workspace (.gorev/gorev.db)")
	}
	url := daemon.APIURL(port)
	log.Printf("📱 Web UI: %s", url)
	log.Printf("🔧 API: %s/api/v1", url)
	log.Printf("🔌 WebSocket: %s/ws", strings.Replace(url, "http://", "ws://", 1))
	log.Printf("📋 Lock file: %s", daemon.GetLockFilePath())
	log.Printf("\nPress Ctrl+C to stop daemon")

	// Wait for shutdown signal or error
	select {
	case sig := <-sigChan:
		log.Printf("\n🛑 Received signal %v, shutting down gracefully...", sig)
	case err := <-errChan:
		log.Printf("\n❌ Server error: %v", err)
		return err
	}

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := apiServer.Shutdown(ctx); err != nil {
		return fmt.Errorf("%s: %w", i18n.T("error.daemonShutdownFailed"), err)
	}

	log.Printf("✅ Daemon stopped successfully")
	return nil
}

// executable gives the path of the binary the process runs. A detached start runs
// it again, as the daemon
var executable = os.Executable

// detachedDaemonArgs names the arguments of the daemon this process forks: the
// ones it was given and the language it resolved, so that the daemon answers in it
func detachedDaemonArgs(port, mode, dbPath string) []string {
	args := []string{"daemon", "--port", port}
	if mode != "" {
		args = append(args, "--mode", mode)
	}
	if dbPath != "" {
		args = append(args, "--db-path", dbPath)
	}
	return append(args, "--lang", i18n.GetCurrentLanguage())
}

// waitForStartedDaemon waits until the daemon which was started on a port answers.
// It is looked for where GOREV_API_HOST says it listens
func waitForStartedDaemon(port string) error {
	return daemon.WaitForDaemon(daemon.APIURL(port), daemon.DaemonStartWait)
}

// runDetachedDaemon starts a daemon in the background and reports it to w. A
// daemon which runs under the home directory already is reported in its place:
// the daemon this process would fork could not claim the lock file. One which is
// held by a process which may be the daemon, hung, ends the start with its
// reason: the daemon could not claim that file either
func runDetachedDaemon(w io.Writer, port, mode, dbPath string) error {
	lock, err := daemon.GetDaemonInfo()
	var held *daemon.HeldError
	switch {
	case err == nil:
		return writeDaemonRunning(w, lock)
	case errors.As(err, &held):
		return held
	}

	exePath, err := executable()
	if err != nil {
		return fmt.Errorf("%s: %w", i18n.T("error.executablePathFailed"), err)
	}

	// What the forked daemon prints goes to a log file by the lock file, not
	// to the void: when it does not come up, what it last said is the cause
	// of the failure, and while it runs the file is its log
	daemonLog, err := openDaemonLog()
	if err != nil {
		return fmt.Errorf("%s: %w", i18n.T("error.daemonStartFailed"), err)
	}

	// Fork process and run in background
	cmd := exec.Command(exePath, detachedDaemonArgs(port, mode, dbPath)...)
	cmd.Stdout = daemonLog
	cmd.Stderr = daemonLog
	cmd.Stdin = nil

	// Start detached process
	if err := cmd.Start(); err != nil {
		_ = daemonLog.Close()
		return fmt.Errorf("%s: %w", i18n.T("error.daemonStartFailed"), err)
	}
	_ = daemonLog.Close() // The daemon keeps writing to its own copy of the file

	// Wait a moment for daemon to initialize
	time.Sleep(500 * time.Millisecond)

	// Verify daemon is running: it has the time a daemon is given to answer
	if err := waitForStartedDaemon(port); err != nil {
		return daemonStartFailure(err)
	}

	return reportDetachedDaemon(w, cmd.Process.Pid, mode)
}

// daemonLogPath is the file the output of a forked daemon goes to, by the
// lock file of the daemon
func daemonLogPath() string {
	return filepath.Join(homedir.DaemonDir(), "daemon.log")
}

// openDaemonLog opens the log file of a forked daemon, empty: it is opened
// only after the lock file proved no daemon runs, so what it will hold is
// this start's output alone, and a failure never names an earlier daemon's
// last lines as its cause. The directory of the daemon is made when absent
func openDaemonLog() (*os.File, error) {
	if err := os.MkdirAll(homedir.DaemonDir(), 0755); err != nil {
		return nil, fmt.Errorf("the directory of the daemon: %w", err)
	}
	logFile, err := os.OpenFile(daemonLogPath(), os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("the log file of the daemon: %w", err)
	}
	return logFile, nil
}

// daemonLogTail answers the end of the log file of the daemon: what a daemon
// which did not come up last said, read from its last bytes. Empty when
// nothing was written there
func daemonLogTail() string {
	logFile, err := os.Open(daemonLogPath())
	if err != nil {
		return ""
	}
	defer func() { _ = logFile.Close() }()

	info, err := logFile.Stat()
	if err != nil {
		return ""
	}
	start := info.Size() - 4096
	if start < 0 {
		start = 0
	}
	data := make([]byte, info.Size()-start)
	if _, err := logFile.ReadAt(data, start); err != nil && !errors.Is(err, io.EOF) {
		return ""
	}
	tail := strings.TrimSpace(string(data))
	if start > 0 {
		if line := strings.IndexByte(tail, '\n'); line >= 0 {
			tail = tail[line+1:]
		}
	}
	return tail
}

// daemonStartFailure wraps the failure of a detached start with what the
// forked daemon last said, when it said something: the cause of a start which
// did not come up is in its last lines, not in the waiting which timed out
func daemonStartFailure(err error) error {
	if tail := daemonLogTail(); tail != "" {
		return fmt.Errorf("%s: %w\n%s", i18n.T("error.daemonStartFailed"), err,
			i18n.T("messages.commandOutput", map[string]interface{}{"Output": tail}))
	}
	return fmt.Errorf("%s: %w", i18n.T("error.daemonStartFailed"), err)
}

// reportDetachedDaemon reports the daemon which answers on the port by the lock
// file, which says which daemon it is: the process forked, or another daemon
// which claimed the lock file first, in place of the process forked, which
// ended. No lock file names a daemon which stayed: the start failed
func reportDetachedDaemon(w io.Writer, forked int, mode string) error {
	lock, err := daemon.GetDaemonInfo()
	if err != nil {
		return daemonStartFailure(err)
	}
	if lock.PID != forked {
		return writeDaemonRunning(w, lock)
	}

	modeStr := mode
	if modeStr == "" {
		modeStr = "local"
	}

	return writeDetachedDaemon(w, lock, modeStr)
}

// writeDetachedDaemon reports the daemon this process forked, by its lock file:
// its process, where it answers, its mode and its lock file
func writeDetachedDaemon(w io.Writer, lock *daemon.LockFile, mode string) error {
	return writeLines(w, []string{
		i18n.T("cli.daemonStartedInBackground"),
		"📋 " + i18n.T("display.pid", map[string]interface{}{"PID": lock.PID}),
		"🔗 " + i18n.T("display.url", map[string]interface{}{"URL": lock.DaemonURL}),
		"📦 " + i18n.T("display.mode", map[string]interface{}{"Mode": mode}),
		"💾 " + i18n.T("display.lockFile", map[string]interface{}{"Path": daemon.GetLockFilePath()}),
		i18n.T("cli.daemonHealthCheck", map[string]interface{}{"URL": lock.DaemonURL}),
	})
}

// writeDaemonRunning reports a daemon which runs already, by its lock file, and
// how to ask whether it is healthy
func writeDaemonRunning(w io.Writer, lock *daemon.LockFile) error {
	lines := append([]string{i18n.T("cli.daemonAlreadyRunning")}, daemonInfoLines(lock)...)
	return writeLines(w, append(lines, i18n.T("cli.daemonHealthCheck", map[string]interface{}{"URL": lock.DaemonURL})))
}

// writeLines writes lines to w, each on its own line
func writeLines(w io.Writer, lines []string) error {
	_, err := fmt.Fprintln(w, strings.Join(lines, "\n"))
	return err
}

// daemonStopWait is how long the stop command lets the daemon end after its signal
// before it kills the process
const daemonStopWait = 30 * time.Second

// createDaemonStopCommand creates a command to stop running daemon
func createDaemonStopCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "daemon-stop",
		Short: i18n.T("cli.daemonStop"),
		Long:  i18n.T("cli.daemonStopLong"),
		RunE: func(cmd *cobra.Command, args []string) error {
			lock, err := daemon.ReadLockFile()
			if err != nil {
				return fmt.Errorf("%s: %w", i18n.T("error.daemonNotRunning"), err)
			}
			return stopDaemon(os.Stderr, lock, daemonStopWait)
		},
	}
}

// stopDaemon asks the process of the daemon to end (see askToEnd) and waits up
// to wait for it to stop; a process still running after that is killed. Each step
// is written to w. The process of the lock is ended only when it is known to be
// the daemon (see daemon.LockFile.ProcessToSignal): a lock file can name the PID
// of a daemon which is gone, given since to another process
func stopDaemon(w io.Writer, lock *daemon.LockFile, wait time.Duration) error {
	process, err := lock.ProcessToSignal()
	if err != nil {
		return err
	}

	if _, err := fmt.Fprintf(w, "%s\n", i18n.T("cli.daemonStopping", map[string]interface{}{"PID": lock.PID})); err != nil {
		return err
	}

	if err := askToEnd(process); err != nil {
		return err
	}

	// Wait for the process to end
	for deadline := time.Now().Add(wait); time.Now().Before(deadline); {
		if !daemon.IsProcessRunning(lock.PID) {
			_, err := fmt.Fprintln(w, i18n.T("cli.daemonStopped"))
			return err
		}
		time.Sleep(time.Second)
	}

	// A process still running after the wait is killed
	if _, err := fmt.Fprintln(w, i18n.T("cli.daemonForceKill")); err != nil {
		return err
	}
	if err := process.Kill(); err != nil {
		return fmt.Errorf("%s: %w", i18n.T("error.daemonKillFailed"), err)
	}

	_, err = fmt.Fprintln(w, i18n.T("cli.daemonForceStopped"))
	return err
}

// createDaemonStatusCommand creates a command to check daemon status
func createDaemonStatusCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "daemon-status",
		Short: i18n.T("cli.daemonStatus"),
		Long:  i18n.T("cli.daemonStatusLong"),
		RunE: func(cmd *cobra.Command, args []string) error {
			return writeDaemonStatus(os.Stdout)
		},
	}
}

// writeDaemonStatus writes whether a daemon runs and what is known about it: a
// daemon that does not run is a state to report, not an error of the command
func writeDaemonStatus(w io.Writer) error {
	lock, err := daemon.GetDaemonInfo()
	if err != nil {
		return writeLines(w, []string{
			i18n.T("cli.daemonStatusNotRunning"),
			"   " + i18n.T("display.reason", map[string]interface{}{"Reason": err}),
		})
	}

	return writeLines(w, append([]string{i18n.T("cli.daemonStatusRunning")}, daemonInfoLines(lock)...))
}

// daemonInfoLines names what is known about a daemon from its lock file: its
// process, where it answers, its version, when it started, how long it has run
// and its lock file
func daemonInfoLines(lock *daemon.LockFile) []string {
	return []string{
		"   " + i18n.T("display.pid", map[string]interface{}{"PID": lock.PID}),
		"   " + i18n.T("display.url", map[string]interface{}{"URL": lock.DaemonURL}),
		"   " + i18n.T("display.port", map[string]interface{}{"Port": lock.Port}),
		"   " + i18n.T("display.version", map[string]interface{}{"Version": lock.Version}),
		"   " + i18n.T("display.started", map[string]interface{}{"Time": lock.StartTime.Format(time.RFC3339)}),
		"   " + i18n.T("display.uptime", map[string]interface{}{"Duration": time.Since(lock.StartTime).Round(time.Second)}),
		"   " + i18n.T("display.lockFile", map[string]interface{}{"Path": daemon.GetLockFilePath()}),
	}
}
