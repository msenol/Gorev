package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"maps"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/msenol/gorev/internal/api"
	"github.com/msenol/gorev/internal/config"
	"github.com/msenol/gorev/internal/daemon"
	"github.com/msenol/gorev/internal/gorev"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/msenol/gorev/internal/mcp"
	"github.com/spf13/cobra"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

var (
	version        = "v0.19.0"
	buildTime      = "unknown"
	gitCommit      = "unknown"
	debugFlag      bool
	apiPortFlag    string
	noAPIFlag      bool
	serverModeFlag string
	dbPathFlag     string
)

// applyDBPathFlag records the database a --db-path flag of serve or daemon
// named, ahead of the GOREV_DB_PATH the environment already held: the
// resolution reads the variable, as the extension sets it for the server it
// starts. The flag is answered in the local mode too this way, where it
// only reached the centralized configuration and was otherwise ignored
func applyDBPathFlag(path string) {
	if err := os.Setenv("GOREV_DB_PATH", path); err != nil {
		log.Printf("Warning: the environment could not record the database path %s: %v", path, err)
	}
}

// getDatabasePath returns the path of the database: one which is there (see
// findDatabasePath), else the path where a new one is made, under GOREV_ROOT, in
// the project root or in the directory of the process
func getDatabasePath() string {
	return databasePath(true)
}

// findDatabasePath returns the path of a database which is there: the one
// GOREV_DB_PATH names, else a workspace database next to the directory of the
// process and in its three parents, else the one of the home directory, else one
// next to the executable or under GOREV_ROOT. None gives "": a command which only
// reads a database makes none, and answers that there is none
func findDatabasePath() string {
	return databasePath(false)
}

// namedDatabasePath resolves a database a caller named, by the --db-path
// flag or by GOREV_DB_PATH: made absolute against the directory of the
// process. The database it names is not there yet: only a command which
// makes one goes on to it, and the directory is made for it
func namedDatabasePath(dbPath string, create bool) string {
	cleanPath := filepath.Clean(dbPath)
	if !filepath.IsAbs(cleanPath) {
		if cwd, err := os.Getwd(); err == nil {
			cleanPath = filepath.Join(cwd, cleanPath)
		}
	}
	if !create {
		if _, err := os.Stat(cleanPath); err != nil {
			return ""
		}
		return cleanPath
	}
	_ = os.MkdirAll(filepath.Dir(cleanPath), 0755)
	return cleanPath
}

// databasePath looks for a database as findDatabasePath says. Without one it gives
// where a new database is made when create is set, else ""
func databasePath(create bool) string {
	// First priority: GOREV_DB_PATH (can be set by any MCP client, and by
	// the --db-path flag ahead of it, see applyDBPathFlag)
	if dbPath := os.Getenv("GOREV_DB_PATH"); dbPath != "" {
		return namedDatabasePath(dbPath, create)
	}

	// Second priority: check for workspace database in current working directory
	cwd, err := os.Getwd()
	if err == nil {
		workspaceDBPath := filepath.Join(cwd, ".gorev", "gorev.db")
		if _, err := os.Stat(workspaceDBPath); err == nil {
			return workspaceDBPath
		}

		// Also check parent directories for workspace database (monorepo support)
		parentPaths := []string{
			filepath.Join(filepath.Dir(cwd), ".gorev", "gorev.db"),
			filepath.Join(filepath.Dir(filepath.Dir(cwd)), ".gorev", "gorev.db"),
			filepath.Join(filepath.Dir(filepath.Dir(filepath.Dir(cwd))), ".gorev", "gorev.db"),
		}

		for _, path := range parentPaths {
			if _, err := os.Stat(path); err == nil {
				return path
			}
		}
	}

	// Third priority: check if database exists in user's home directory
	homeDir, err := os.UserHomeDir()
	if err == nil {
		homeDBPath := filepath.Join(homeDir, ".gorev", "gorev.db")
		if _, err := os.Stat(homeDBPath); err == nil {
			return homeDBPath
		}
	}

	// Get the executable path
	exePath, err := os.Executable()
	if err != nil {
		// Without the path of the executable no database is looked for next to it:
		// a new one is made in the directory of the process
		if create {
			return "gorev.db"
		}
		return ""
	}

	// Get the directory of the executable
	exeDir := filepath.Dir(exePath)

	// First, check if we can find an existing database in the standard locations
	possiblePaths := []string{
		// Direct path from executable location
		filepath.Join(exeDir, "gorev.db"),
		// If in build directory
		filepath.Join(filepath.Dir(exeDir), "gorev.db"),
		// If in gorev-mcpserver directory
		filepath.Join(exeDir, "..", "gorev.db"),
		// Try to find gorev-mcpserver in parent directories
		filepath.Join(exeDir, "..", "..", "gorev-mcpserver", "gorev.db"),
		filepath.Join(exeDir, "..", "..", "..", "gorev-mcpserver", "gorev.db"),
	}

	// Also check GOREV_ROOT environment variable if set
	if gorevRoot := os.Getenv("GOREV_ROOT"); gorevRoot != "" {
		possiblePaths = append([]string{
			filepath.Join(gorevRoot, "gorev.db"),
		}, possiblePaths...)
	}

	// Try each possible path for existing database
	for _, path := range possiblePaths {
		// Clean the path to resolve .. and .
		cleanPath := filepath.Clean(path)
		// Check if the database file exists
		if _, err := os.Stat(cleanPath); err == nil {
			// Found existing database
			return cleanPath
		}
	}

	// No existing database: a command which only reads one has nothing to read
	if !create {
		return ""
	}

	// If no existing database found, determine where to create a new one
	// Priority: GOREV_ROOT > project root > current directory

	// 1. Try GOREV_ROOT if set
	if gorevRoot := os.Getenv("GOREV_ROOT"); gorevRoot != "" {
		return filepath.Join(gorevRoot, "gorev.db")
	}

	// 2. Try to find project root by its go.mod
	checked := map[string]bool{}
	for _, path := range possiblePaths {
		dir := filepath.Clean(filepath.Dir(path))
		if checked[dir] {
			continue
		}
		checked[dir] = true
		if isGoModuleRoot(dir) {
			// Found project root
			return filepath.Join(dir, "gorev.db")
		}
	}

	// 3. Fallback to current working directory
	if cwd != "" && isGoModuleRoot(cwd) {
		return filepath.Join(cwd, "gorev.db")
	}

	// Last resort: use current directory
	return "gorev.db"
}

// isGoModuleRoot says whether dir is the gorev-mcpserver directory of this
// repository, by the module its go.mod declares: a binary built from the
// tree finds the database of the tree next to its sources, rather than in
// the directory it runs from
func isGoModuleRoot(dir string) bool {
	raw, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if line == "module github.com/msenol/gorev" ||
			strings.HasPrefix(line, "module github.com/msenol/gorev ") ||
			strings.HasPrefix(line, "module github.com/msenol/gorev\t") {
			return true
		}
	}
	return false
}

// initWorkspaceDatabase initializes a database in the specified location
func initWorkspaceDatabase(global bool) error {
	var dbPath string
	var dbDir string

	// Check GOREV_DB_PATH environment variable first
	if envDBPath := os.Getenv("GOREV_DB_PATH"); envDBPath != "" {
		dbPath = envDBPath
		dbDir = filepath.Dir(dbPath)
	} else if global {
		// Global database in user home directory
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("%s: %w", i18n.T("error.userHomeDirFailed"), err)
		}
		dbDir = filepath.Join(homeDir, ".gorev")
		dbPath = filepath.Join(dbDir, "gorev.db")
	} else {
		// Workspace database in current directory
		cwd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("%s: %w", i18n.T("error.workingDirFailed"), err)
		}
		dbDir = filepath.Join(cwd, ".gorev")
		dbPath = filepath.Join(dbDir, "gorev.db")
	}

	// Check if database already exists
	if _, err := os.Stat(dbPath); err == nil {
		return errors.New(i18n.T("error.databaseAlreadyExists", map[string]interface{}{"Path": dbPath}))
	}

	// Create directory if it doesn't exist
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		return fmt.Errorf("%s: %w", i18n.T("error.failedToCreateDirectory", map[string]interface{}{"Path": dbDir}), err)
	}

	// Initialize database by creating a VeriYonetici instance
	veriYonetici, err := openVeriYonetici(dbPath)
	if err != nil {
		return fmt.Errorf("%s: %w", i18n.T("error.dbInitFailed"), err)
	}
	defer func() { _ = veriYonetici.Kapat() }()

	fmt.Println(i18n.T("cli.dbInitialized", map[string]interface{}{"Path": dbPath}))
	return nil
}

func main() {
	// Load the messages; the language of a message is the one i18n names
	if err := i18n.Initialize(); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Failed to initialize i18n: %v\n", err)
	}

	// The records the server writes name the version of the build, as an
	// export does: the version is known here and in no lower layer
	gorev.SetBuildVersion(version)

	rootCmd := newRootCommand()
	os.Exit(execute(rootCmd, os.Stderr))
}

// execute runs the command line and gives the exit status. A command line which
// is not well formed is reported by cobra, with its usage. A command which ran
// and failed is reported once, to w, in the language of the process and without
// the usage: its failure says what went wrong, and the usage is for a command
// line which cobra refuses
func execute(rootCmd *cobra.Command, w io.Writer) int {
	failed, err := rootCmd.ExecuteC()
	if err == nil {
		return 0
	}
	// A command which ran leaves its report to the process (see newRootCommand)
	if failed.SilenceErrors {
		// Nothing is left to report a failed report to: the exit code says it failed
		_ = writeError(w, err)
	}
	return 1
}

// writeError reports a failed command to w in the language of the process
func writeError(w io.Writer, err error) error {
	_, err = fmt.Fprintf(w, "%s\n", i18n.T("cli.error", map[string]interface{}{"Error": err}))
	return err
}

// resolveLanguage resolves the language of the process once the flags are parsed:
// the --lang flag names it, else the environment does (GOREV_LANG, LANG, Turkish).
// Every message of the command and of the server it starts follows it.
func resolveLanguage(cmd *cobra.Command) error {
	if flag := cmd.Flags().Lookup("lang"); flag != nil && flag.Changed {
		if err := i18n.SetLanguage(flag.Value.String()); err != nil {
			// The flag names no language the bundles hold: the environment names
			// the one of the answer
			return errors.New(i18n.TWithLang(i18n.DetectLanguage(), "error.unsupported_language", map[string]interface{}{
				"Language":  flag.Value.String(),
				"Supported": strings.Join(i18n.SupportedLanguages(), ", "),
			}))
		}
		return nil
	}
	return i18n.SetLanguage(i18n.DetectLanguage())
}

// newRootCommand builds the command line: every command with its texts, which
// follow the language of the environment at this point
func newRootCommand() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:     "gorev",
		Short:   i18n.T("cli.appDescription"),
		Long:    i18n.T("cli.appLongDescription"),
		Example: i18n.T("cli.appExamples"),
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if err := resolveLanguage(cmd); err != nil {
				return err
			}
			// The command line is well formed from here, so the usage is not what
			// helps with what fails next. A command which ran leaves its report to
			// the process, which names the failure once, in the language
			cmd.SilenceUsage, cmd.SilenceErrors = true, true
			return nil
		},
	}

	serveCmd := &cobra.Command{
		Use:     "serve",
		Short:   i18n.T("cli.serve"),
		Long:    i18n.T("cli.serveLongDescription"),
		Example: i18n.T("cli.serveExamples"),
		RunE: func(cmd *cobra.Command, args []string) error {
			// Setup server configuration
			cfg := config.DefaultConfig()
			if serverModeFlag != "" {
				cfg.Mode = config.ServerMode(serverModeFlag)
			}
			if dbPathFlag != "" {
				cfg.CentralizedDBPath = dbPathFlag
				applyDBPathFlag(dbPathFlag)
			}
			cfg.Port = apiPortFlag
			cfg.AllowLocalPaths = cfg.Mode == config.ModeLocal
			config.SetGlobalConfig(cfg)

			log.Printf("🚀 Starting Gorev Server (mode: %s)...", cfg.Mode)

			return runServer()
		},
	}
	serveCmd.PersistentFlags().BoolVar(&debugFlag, "debug", false, i18n.T("cli.debug"))
	serveCmd.PersistentFlags().StringVar(&apiPortFlag, "api-port", apiPort(), i18n.T("flags.apiPort"))
	serveCmd.PersistentFlags().BoolVar(&noAPIFlag, "no-api", false, i18n.T("flags.noApi"))
	serveCmd.PersistentFlags().StringVar(&serverModeFlag, "mode", "", i18n.T("flags.serverMode"))
	serveCmd.PersistentFlags().StringVar(&dbPathFlag, "db-path", "", i18n.T("flags.dbPath"))

	versionCmd := &cobra.Command{
		Use:   "version",
		Short: i18n.T("cli.version"),
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("Gorev %s\n", version)
			fmt.Printf("%s: %s\n", i18n.T("cli.buildTime"), buildTime)
			fmt.Printf("%s: %s\n", i18n.T("cli.gitCommit"), gitCommit)
		},
	}

	// Init command
	var globalFlag bool
	initCmd := &cobra.Command{
		Use:     "init",
		Short:   i18n.T("cli.init"),
		Long:    i18n.T("cli.initLongDescription"),
		Example: i18n.T("cli.initExamples"),
		RunE: func(cmd *cobra.Command, args []string) error {
			return initWorkspaceDatabase(globalFlag)
		},
	}
	initCmd.Flags().BoolVar(&globalFlag, "global", false, i18n.T("flags.global"))

	// Template komutları
	templateCmd := &cobra.Command{
		Use:   "template",
		Short: i18n.T("cli.template"),
		Long:  i18n.T("cli.templateDescription"),
	}

	templateListCmd := &cobra.Command{
		Use:   "list [category]",
		Short: i18n.T("cli.templateList"),
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var kategori string
			if len(args) > 0 {
				kategori = args[0]
			}
			return listTemplates(kategori)
		},
	}

	templateShowCmd := &cobra.Command{
		Use:   "show <template-id-or-alias>",
		Short: i18n.T("cli.templateShow"),
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return showTemplate(args[0])
		},
	}

	templateInitCmd := &cobra.Command{
		Use:   "init",
		Short: i18n.T("cli.templateInit"),
		RunE: func(cmd *cobra.Command, args []string) error {
			return initTemplates()
		},
	}

	templateAliasesCmd := &cobra.Command{
		Use:   "aliases",
		Short: i18n.T("cli.templateAliases"),
		RunE: func(cmd *cobra.Command, args []string) error {
			return listTemplateAliases()
		},
	}

	templateCmd.AddCommand(templateListCmd, templateShowCmd, templateInitCmd, templateAliasesCmd)

	// MCP test commands
	mcpCmd := createMCPCommand()

	// IDE management commands
	ideCmd := createIDECommand()

	// Daemon management commands
	daemonCmd := createDaemonCommand()
	daemonStopCmd := createDaemonStopCommand()
	daemonStatusCmd := createDaemonStatusCommand()

	// MCP proxy command
	mcpProxyCmd := createMCPProxyCommand()

	// Seed test data command
	seedCmd := createSeedCommand()

	// Global flags
	rootCmd.PersistentFlags().String("lang", "", i18n.T("flags.language"))

	rootCmd.AddCommand(serveCmd, versionCmd, initCmd, templateCmd, mcpCmd, ideCmd, daemonCmd, daemonStopCmd, daemonStatusCmd, mcpProxyCmd, seedCmd)

	return rootCmd
}

func runServer() error {
	// Veritabanını başlat
	dbPath := getDatabasePath()
	log.Printf("Using database: %s", dbPath)

	veriYonetici, err := openVeriYonetici(dbPath)
	if err != nil {
		return fmt.Errorf("%s: %w", i18n.T("error.dataManagerInit"), err)
	}
	defer func() { _ = veriYonetici.Kapat() }()

	// İş mantığı servisini oluştur
	// Centralized modda: default workspace_id ile IsYonetici oluştur
	var isYonetici *gorev.IsYonetici
	cfg := config.GetGlobalConfig()
	if cfg.Mode == config.ModeCentralized {
		defaultWorkspaceID := os.Getenv("GOREV_WORKSPACE_ID")
		if defaultWorkspaceID == "" {
			defaultWorkspaceID = "default"
		}
		log.Printf("📦 Centralized mode: using workspace_id=%s", defaultWorkspaceID)
		isYonetici = gorev.YeniIsYoneticiWithWorkspaceID(veriYonetici, defaultWorkspaceID)
	} else {
		isYonetici = gorev.YeniIsYonetici(veriYonetici)
	}

	// IDE extension durumunu kontrol et (background'da)
	if !debugFlag {
		go checkAndPromptIDEExtensions()
	}

	// Setup signal handling for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start API server (unless disabled)
	var apiServer *api.APIServer
	if !noAPIFlag {
		apiServer = newAPIServer(apiPortFlag, isYonetici)
		apiServer.StartAsync()
		log.Printf("🚀 Unified Gorev Server started:")
		log.Printf("📱 Web UI: %s", daemon.APIURL(apiPortFlag))
		log.Printf("🔧 API: %s/api/v1", daemon.APIURL(apiPortFlag))
		log.Printf("🔗 MCP: stdio (for AI assistants)")
	} else {
		log.Printf("🔗 Gorev MCP Server started (API disabled)")
	}

	// Debug mode mesajı
	if debugFlag {
		log.Printf("Debug mode enabled")
		log.Printf("Language: %s", i18n.GetCurrentLanguage())
	}

	// Start MCP server in a goroutine
	mcpErrChan := make(chan error, 1)
	go func() {
		sunucu, err := mcp.YeniMCPSunucuWithDebug(isYonetici, debugFlag, version)
		if err != nil {
			mcpErrChan <- fmt.Errorf("%s: %w", i18n.T("error.mcpServerCreateFailed"), err)
			return
		}

		if err := mcp.ServeSunucu(sunucu); err != nil {
			mcpErrChan <- fmt.Errorf("%s: %w", i18n.T("error.mcpServerFailed"), err)
		}
	}()

	// Wait for shutdown signal or error
	select {
	case sig := <-sigChan:
		log.Printf("Received signal %v, shutting down gracefully...", sig)
	case err := <-mcpErrChan:
		log.Printf("MCP server error: %v", err)
		return err
	}

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if apiServer != nil && !noAPIFlag {
		if err := apiServer.Shutdown(ctx); err != nil {
			log.Printf("API server shutdown error: %v", err)
		}
	}

	log.Println("🔽 Gorev server stopped")
	return nil
}

// openVeriYonetici opens the database at dbPath with the migrations the binary
// carries
func openVeriYonetici(dbPath string) (*gorev.VeriYonetici, error) {
	return gorev.YeniVeriYonetici(dbPath)
}

// newAPIServer builds the REST API with the Web UI. isYonetici serves the routes
// of one workspace; the daemon passes nil
func newAPIServer(port string, isYonetici *gorev.IsYonetici) *api.APIServer {
	apiServer := api.NewAPIServer(port, isYonetici)
	apiServer.SetVersion(version)

	// Serve embedded web UI static files
	if err := api.ServeStaticFiles(apiServer.App(), WebDistFS); err != nil {
		log.Printf("Warning: Failed to serve web UI: %v", err)
	}
	return apiServer
}

// createVeriYonetici opens the database of the workspace for the commands that
// read or write it directly
func createVeriYonetici() (*gorev.VeriYonetici, error) {
	return openVeriYonetici(getDatabasePath())
}

// ideTools are the detector and the installer the IDE commands work with
type ideTools struct {
	detector  *gorev.IDEDetector
	installer *gorev.ExtensionInstaller
}

// detectIDEs detects the IDEs of this machine and answers with the tools to work
// on them
func detectIDEs() (*ideTools, error) {
	detector := gorev.NewIDEDetector()
	if _, err := detector.DetectAllIDEs(context.Background()); err != nil {
		return nil, err
	}
	return &ideTools{detector: detector, installer: gorev.NewExtensionInstaller(detector)}, nil
}

// cleanup removes what the installer downloaded and says so, to w, when it could not
func (tools *ideTools) cleanup(w io.Writer) error {
	err := tools.installer.Cleanup()
	if err != nil {
		// The report of the failure is best effort: the failure itself is the answer
		_, _ = fmt.Fprintf(w, "%s: %v\n", i18n.T("error.ide.cleanupFailed"), err)
	}
	return err
}

// checkAndPromptIDEExtensions checks for IDEs and prompts for extension installation
func checkAndPromptIDEExtensions() {
	// 3 saniye bekle (server'ın tam olarak başlaması için)
	time.Sleep(3 * time.Second)

	tools, err := detectIDEs()
	if err != nil || len(tools.detector.GetAllDetectedIDEs()) == 0 {
		return // Sessizce çık, hata vermek server başlangıcını etkilemesin
	}
	defer func() { _ = tools.cleanup(os.Stderr) }()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// GitHub'dan en son versiyon bilgisini al
	latest, err := tools.installer.LatestExtensionInfo(ctx)
	if err != nil {
		return // Network hatası varsa sessizce çık
	}

	fmt.Fprint(os.Stderr, ideExtensionPrompt(tools.detector, latest))
}

// ideExtensionPrompt writes the prompt about the extension: the IDEs without it,
// then those whose extension is not of the latest version
func ideExtensionPrompt(detector *gorev.IDEDetector, latest *gorev.ExtensionInfo) string {
	detected := detector.GetAllDetectedIDEs()
	var uninstalledIDEs, outdatedIDEs []gorev.IDEType
	for ideType := range detected {
		installed, err := detector.GetExtensionVersion(context.Background(), ideType, gorev.ExtensionID)
		switch {
		case err != nil:
			uninstalledIDEs = append(uninstalledIDEs, ideType)
		case installed != latest.Version:
			outdatedIDEs = append(outdatedIDEs, ideType)
		}
	}

	var prompt strings.Builder
	// Kurulu olmayan IDE'ler için prompt
	if len(uninstalledIDEs) > 0 {
		fmt.Fprintf(&prompt, "\n%s\n", i18n.T("cli.ideMissingExtension", map[string]interface{}{"Count": len(uninstalledIDEs)}))
		for _, ideType := range uninstalledIDEs {
			fmt.Fprintf(&prompt, "   %s %s\n", getIDEIconForCLI(ideType), detected[ideType].Name)
		}
		fmt.Fprintf(&prompt, "\n%s\n\n", i18n.T("cli.ideInstallHint"))
	}

	// Güncellenebilir IDE'ler için prompt
	if len(outdatedIDEs) > 0 {
		fmt.Fprintf(&prompt, "\n%s\n", i18n.T("cli.ideOutdatedExtension", map[string]interface{}{"Count": len(outdatedIDEs)}))
		for _, ideType := range outdatedIDEs {
			fmt.Fprintf(&prompt, "   %s %s\n", getIDEIconForCLI(ideType), detected[ideType].Name)
		}
		fmt.Fprintf(&prompt, "\n%s\n\n", i18n.T("cli.ideUpdateHint"))
	}

	return prompt.String()
}

func listTemplates(kategori string) error {
	// Veritabanını başlat
	veriYonetici, err := createVeriYonetici()
	if err != nil {
		return err
	}
	defer func() { _ = veriYonetici.Kapat() }()

	// Template'leri listele
	templates, err := veriYonetici.TemplateListele(context.Background(), kategori)
	if err != nil {
		return fmt.Errorf("%s: %w", i18n.T("error.templatesListFailed"), err)
	}

	if len(templates) == 0 {
		fmt.Println(i18n.T("display.noTemplates"))
		return nil
	}

	// Kategorilere göre grupla
	kategoriMap := make(map[string][]*gorev.GorevTemplate)
	for _, tmpl := range templates {
		kategoriMap[tmpl.Category] = append(kategoriMap[tmpl.Category], tmpl)
	}

	// Her kategoriyi göster
	for kat, tmpls := range kategoriMap {
		fmt.Printf("\n=== %s ===\n", kat)
		for _, tmpl := range tmpls {
			aliasInfo := ""
			if tmpl.Alias != "" {
				aliasInfo = fmt.Sprintf(" [%s: %s]", i18n.T("display.alias"), tmpl.Alias)
			}
			fmt.Printf("\n%s%s\n", tmpl.Name, aliasInfo)
			fmt.Printf("  %s\n", tmpl.Definition)
			fmt.Println("  " + i18n.T("display.title", map[string]interface{}{"Title": tmpl.DefaultTitle}))
			if tmpl.Alias != "" {
				fmt.Println("  " + i18n.T("display.quickUsage", map[string]interface{}{"Alias": tmpl.Alias}))
			}
		}
	}

	fmt.Println("\n" + i18n.T("display.detailInfo"))
	return nil
}

func showTemplate(templateID string) error {
	// Veritabanını başlat
	veriYonetici, err := createVeriYonetici()
	if err != nil {
		return err
	}
	defer func() { _ = veriYonetici.Kapat() }()

	// Template'i ID veya alias ile getir
	template, err := veriYonetici.TemplateIDVeyaAliasIleGetir(context.Background(), templateID)
	if err != nil {
		return fmt.Errorf("%s: %w", i18n.T("error.templateFetchFailed"), err)
	}

	fmt.Printf("\n=== %s ===\n", template.Name)
	fmt.Println(i18n.T("display.id", map[string]interface{}{"ID": template.ID}))
	if template.Alias != "" {
		// cases.Title is the language-aware successor of the deprecated strings.Title
		aliasLabel := cases.Title(language.Make(i18n.GetCurrentLanguage()), cases.NoLower)
		fmt.Printf("%s: %s\n", aliasLabel.String(i18n.T("display.alias")), template.Alias)
	}
	fmt.Println(i18n.T("display.category", map[string]interface{}{"Category": template.Category}))
	fmt.Println(i18n.T("display.desc", map[string]interface{}{"Description": template.Definition}))
	fmt.Println("\n" + i18n.T("display.titleTemplate", map[string]interface{}{"Template": template.DefaultTitle}))

	fmt.Println("\n" + i18n.T("display.fields"))
	for _, alan := range template.Fields {
		zorunlu := ""
		if alan.Required {
			zorunlu = fmt.Sprintf(" (%s)", i18n.T("display.required"))
		}
		fmt.Printf("  - %s (%s)%s", alan.Name, alan.Type, zorunlu)
		if alan.Default != "" {
			fmt.Printf(" [%s: %s]", i18n.T("display.default"), alan.Default)
		}
		if len(alan.Options) > 0 {
			fmt.Printf("\n    %s", i18n.T("display.options", map[string]interface{}{"Options": fmt.Sprintf("%v", alan.Options)}))
		}
		fmt.Println()
	}

	fmt.Println("\n" + i18n.T("display.exampleDescription"))
	fmt.Println(template.DescriptionTemplate)

	return nil
}

func initTemplates() error {
	// Veritabanını başlat
	veriYonetici, err := createVeriYonetici()
	if err != nil {
		return err
	}
	defer func() { _ = veriYonetici.Kapat() }()

	// Varsayılan template'leri oluştur
	err = veriYonetici.VarsayilanTemplateleriOlustur(context.Background())
	if err != nil {
		return fmt.Errorf("%s: %w", i18n.T("error.templatesCreateFailed"), err)
	}

	fmt.Println(i18n.T("success.defaultTemplatesCreated"))
	return nil
}

func listTemplateAliases() error {
	// Veritabanını başlat
	veriYonetici, err := createVeriYonetici()
	if err != nil {
		return err
	}
	defer func() { _ = veriYonetici.Kapat() }()

	// Template'leri listele
	templates, err := veriYonetici.TemplateListele(context.Background(), "")
	if err != nil {
		return fmt.Errorf("%s: %w", i18n.T("error.templatesListFailed"), err)
	}

	if len(templates) == 0 {
		fmt.Println(i18n.T("display.noTemplates"))
		return nil
	}

	fmt.Println(i18n.T("display.templateAliasesHeader"))
	fmt.Println("=" + strings.Repeat("=", 40))

	// Alias'leri topla
	aliases := make(map[string]*gorev.GorevTemplate)
	for _, tmpl := range templates {
		if tmpl.Alias != "" {
			aliases[tmpl.Alias] = tmpl
		}
	}

	if len(aliases) == 0 {
		fmt.Println(i18n.T("display.noAliasTemplates"))
		return nil
	}

	// Alias'leri alfabetik sırala ve göster
	for alias, tmpl := range aliases {
		fmt.Printf("\n🏷️  %s\n", alias)
		fmt.Printf("   → %s (%s)\n", tmpl.Name, tmpl.Category)
		fmt.Printf("   📝 %s\n", tmpl.Definition)
		fmt.Println("   " + i18n.T("display.templateAliasesInfo", map[string]interface{}{"ID": alias}))
	}

	fmt.Println("\n" + i18n.T("display.templatesListInfo"))
	fmt.Println(i18n.T("display.allTemplatesInfo"))

	return nil
}

// createIDECommand creates IDE management commands
func createIDECommand() *cobra.Command {
	ideCmd := &cobra.Command{
		Use:   "ide",
		Short: i18n.T("cli.ide"),
		Long:  i18n.T("cli.ideDescription"),
	}

	// IDE detect command
	ideDetectCmd := &cobra.Command{
		Use:   "detect",
		Short: i18n.T("cli.ideDetect"),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runIDEDetect()
		},
	}

	// IDE install command
	ideInstallCmd := &cobra.Command{
		Use:   "install [ide-type]",
		Short: i18n.T("cli.ideInstall"),
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ideType := "all"
			if len(args) > 0 {
				ideType = args[0]
			}
			return runIDEInstall(ideType)
		},
	}

	// IDE uninstall command
	ideUninstallCmd := &cobra.Command{
		Use:   "uninstall <ide-type>",
		Short: i18n.T("cli.ideUninstall"),
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runIDEUninstall(args[0])
		},
	}

	// IDE status command
	ideStatusCmd := &cobra.Command{
		Use:   "status",
		Short: i18n.T("cli.ideStatus"),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runIDEStatus()
		},
	}

	// IDE update command
	ideUpdateCmd := &cobra.Command{
		Use:   "update [ide-type]",
		Short: i18n.T("cli.ideUpdate"),
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ideType := "all"
			if len(args) > 0 {
				ideType = args[0]
			}
			return runIDEUpdate(ideType)
		},
	}

	// IDE config command
	ideConfigCmd := &cobra.Command{
		Use:   "config",
		Short: i18n.T("cli.ideConfig"),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runIDEConfig()
		},
	}

	// IDE config set command
	ideConfigSetCmd := &cobra.Command{
		Use:   "set <key> <value>",
		Short: i18n.T("cli.ideConfigSet"),
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runIDEConfigSet(args[0], args[1])
		},
	}

	ideConfigCmd.AddCommand(ideConfigSetCmd)

	ideCmd.AddCommand(ideDetectCmd, ideInstallCmd, ideUninstallCmd, ideStatusCmd, ideUpdateCmd, ideConfigCmd)
	return ideCmd
}

// runIDEDetect runs IDE detection
func runIDEDetect() error {
	tools, err := detectIDEs()
	if err != nil {
		return err
	}
	return writeDetectedIDEs(os.Stdout, tools.detector.GetAllDetectedIDEs())
}

// writeDetectedIDEs lists the detected IDEs by type with where the command line of
// each is, or says that there is none
func writeDetectedIDEs(w io.Writer, detectedIDEs map[gorev.IDEType]*gorev.IDEInfo) error {
	if len(detectedIDEs) == 0 {
		_, err := fmt.Fprintln(w, i18n.T("display.noIDEsDetected"))
		return err
	}

	var list strings.Builder
	fmt.Fprintln(&list, i18n.T("cli.ideDetected"))
	for _, ideType := range slices.Sorted(maps.Keys(detectedIDEs)) {
		fmt.Fprintf(&list, "\n%s %s\n", getIDEIconForCLI(ideType), detectedIDEs[ideType].Name)
		fmt.Fprintf(&list, "   %s\n", i18n.T("cli.idePath", map[string]interface{}{"Path": detectedIDEs[ideType].ExecutablePath}))
	}
	_, err := io.WriteString(w, list.String())
	return err
}

// runIDEInstall installs the latest release of the extension in an IDE, or in every
// detected one for "all"
func runIDEInstall(ideType string) error {
	return installLatestExtension(ideType, "cli.ideInstalling", "cli.ideInstallSummary")
}

// runIDEUpdate updates the extension to its latest release in an IDE, or in every
// detected one for "all": the installer replaces the version the IDE holds
func runIDEUpdate(ideType string) error {
	return installLatestExtension(ideType, "cli.ideUpdating", "cli.ideUpdateSummary")
}

// installLatestExtension asks GitHub for the latest release of the extension and has it
// installed. One IDE that fails does not stop the others when every one is asked: the
// result of each is written. The installer says why the one IDE that was asked failed,
// and no IDE detected is an error
func installLatestExtension(ideType, header, summary string) error {
	tools, err := detectIDEs()
	if err != nil {
		return err
	}
	defer func() { _ = tools.cleanup(os.Stderr) }()

	ctx := context.Background()
	extensionInfo, err := tools.installer.LatestExtensionInfo(ctx)
	if err != nil {
		return fmt.Errorf("%s: %w", i18n.T("error.ide.latestInfoFailed"), err)
	}

	fmt.Println(i18n.T(header, map[string]interface{}{"Version": extensionInfo.Version}))
	fmt.Println()

	var results []gorev.InstallResult
	if ideType == "all" {
		results, err = tools.installer.InstallToAllIDEs(ctx, extensionInfo)
	} else {
		var result *gorev.InstallResult
		result, err = tools.installer.InstallExtension(ctx, gorev.IDEType(ideType), extensionInfo)
		if result != nil {
			results = append(results, *result)
		}
	}
	if err != nil {
		return err
	}

	return printInstallResults(os.Stdout, results, summary)
}

// printInstallResults writes one line per IDE that was tried and how many of them
// succeeded
func printInstallResults(w io.Writer, results []gorev.InstallResult, summary string) error {
	var out strings.Builder
	successes := 0
	for _, result := range results {
		if result.Success {
			successes++
		}
		fmt.Fprintln(&out, installResultLine(result))
	}
	fmt.Fprintf(&out, "\n%s\n", i18n.T(summary, map[string]interface{}{"Success": successes, "Total": len(results)}))

	_, err := io.WriteString(w, out.String())
	return err
}

// installResultLine says whether the installer succeeded in an IDE, and what it says
func installResultLine(result gorev.InstallResult) string {
	icon := "❌"
	if result.Success {
		icon = "✅"
	}
	return icon + " " + result.IDE + ": " + result.Message
}

// runIDEUninstall uninstalls the extension from an IDE
func runIDEUninstall(ideType string) error {
	tools, err := detectIDEs()
	if err != nil {
		return err
	}

	result, err := tools.installer.UninstallExtension(context.Background(), gorev.IDEType(ideType), gorev.ExtensionID)
	if err != nil {
		return err
	}

	fmt.Println(installResultLine(*result))
	return nil
}

// runIDEStatus shows extension status
func runIDEStatus() error {
	tools, err := detectIDEs()
	if err != nil {
		return err
	}
	return ideStatus(os.Stdout, tools)
}

// ideStatus writes the status of the extension in every detected IDE: whether it is
// installed, at which version, and whether the latest release is newer. The latest
// version comes from GitHub; without the network the report leaves it out.
func ideStatus(w io.Writer, tools *ideTools) error {
	latest, err := tools.installer.LatestExtensionInfo(context.Background())
	if err != nil {
		latest = nil
	}

	var report strings.Builder
	fmt.Fprintln(&report, i18n.T("cli.ideStatusReport"))
	if latest != nil {
		fmt.Fprintln(&report, i18n.T("cli.ideLatestVersion", map[string]interface{}{"Version": latest.Version}))
	}
	fmt.Fprintln(&report)

	for ideType, ide := range tools.detector.GetAllDetectedIDEs() {
		fmt.Fprintf(&report, "%s %s\n", getIDEIconForCLI(ideType), ide.Name)

		// The version the IDE has says whether the extension is there; the error of
		// the lookup says why it is not
		installedVersion, err := tools.detector.GetExtensionVersion(context.Background(), ideType, gorev.ExtensionID)
		var durum string
		switch {
		case err != nil:
			durum = i18n.T("cli.ideStatusMissing", map[string]interface{}{"Error": err})
		case latest != nil && installedVersion != latest.Version:
			durum = i18n.T("cli.ideStatusOutdated", map[string]interface{}{"Installed": installedVersion, "Latest": latest.Version})
		default:
			durum = i18n.T("cli.ideStatusInstalled", map[string]interface{}{"Version": installedVersion})
		}
		fmt.Fprintln(&report, "   "+durum)
		fmt.Fprintln(&report)
	}

	_, err = io.WriteString(w, report.String())
	return err
}

// ideBooleanConfigSetters are the settings of the IDE management that a command sets
// with a boolean
var ideBooleanConfigSetters = map[string]func(*gorev.IDEConfigManager, bool) error{
	"auto_install":    (*gorev.IDEConfigManager).SetAutoInstall,
	"auto_update":     (*gorev.IDEConfigManager).SetAutoUpdate,
	"disable_prompts": (*gorev.IDEConfigManager).SetDisablePrompts,
}

// runIDEConfig shows the settings of the IDE management
func runIDEConfig() error {
	configManager, err := loadIDEConfig()
	if err != nil {
		return err
	}
	return writeIDEConfig(os.Stdout, configManager.GetConfigPath(), configManager.GetConfig())
}

// writeIDEConfig writes where the settings are stored and each setting with its label
func writeIDEConfig(w io.Writer, path string, config *gorev.IDEConfig) error {
	lines := []struct{ label, value string }{
		{i18n.T("cli.ideConfigAutoInstall"), fmt.Sprintf("%t", config.AutoInstall)},
		{i18n.T("cli.ideConfigAutoUpdate"), fmt.Sprintf("%t", config.AutoUpdate)},
		{i18n.T("cli.ideConfigCheckInterval"), config.CheckInterval.String()},
		{i18n.T("cli.ideConfigDisablePrompts"), fmt.Sprintf("%t", config.DisablePrompts)},
		{i18n.T("cli.ideConfigExtensionID"), config.ExtensionID},
		{i18n.T("cli.ideConfigSupportedIDEs"), fmt.Sprintf("%v", config.SupportedIDEs)},
		{i18n.T("cli.ideConfigLastCheck"), config.LastUpdateCheck.Format("2006-01-02 15:04:05")},
	}

	// The values start at the same column in every language
	width := 0
	for _, line := range lines {
		width = max(width, utf8.RuneCountInString(line.label))
	}

	var out strings.Builder
	fmt.Fprintln(&out, i18n.T("cli.ideConfigTitle"))
	fmt.Fprintf(&out, "%s\n\n", i18n.T("cli.ideConfigFile", map[string]interface{}{"Path": path}))
	for _, line := range lines {
		fmt.Fprintf(&out, "%s: %s\n", padRight(line.label, width), line.value)
	}
	fmt.Fprintf(&out, "\n%s\n", i18n.T("cli.ideConfigHint"))
	fmt.Fprintln(&out, i18n.T("cli.ideConfigKeys"))

	_, err := io.WriteString(w, out.String())
	return err
}

// padRight fills a text with spaces up to a width counted in characters
func padRight(text string, width int) string {
	if missing := width - utf8.RuneCountInString(text); missing > 0 {
		return text + strings.Repeat(" ", missing)
	}
	return text
}

// runIDEConfigSet sets a setting of the IDE management
func runIDEConfigSet(key, value string) error {
	return setIDEConfig(os.Stdout, key, value)
}

// setIDEConfig sets a setting of the IDE management and writes what was set. A value
// that is no duration, or a key that is not a setting, is the mistake of the caller
func setIDEConfig(w io.Writer, key, value string) error {
	configManager, err := loadIDEConfig()
	if err != nil {
		return err
	}

	// The settings a boolean sets, by the key of the command
	setBoolean, isBoolean := ideBooleanConfigSetters[key]

	var shown string
	switch {
	case isBoolean:
		enabled := value == "true" || value == "1" || value == "yes"
		if err := setBoolean(configManager, enabled); err != nil {
			return err
		}
		shown = fmt.Sprintf("%t", enabled)
	case key == "check_interval":
		duration, parseErr := time.ParseDuration(value)
		if parseErr != nil {
			return errors.New(i18n.T("error.ideConfigInvalidDuration", map[string]interface{}{"Value": value}))
		}
		if err := configManager.SetCheckInterval(duration); err != nil {
			return err
		}
		shown = duration.String()
	default:
		return errors.New(i18n.T("error.ideConfigUnknownKey", map[string]interface{}{"Key": key}))
	}

	_, err = fmt.Fprintln(w, i18n.T("cli.ideSettingSet", map[string]interface{}{"Key": key, "Value": shown}))
	return err
}

// loadIDEConfig reads the settings of the IDE management
func loadIDEConfig() (*gorev.IDEConfigManager, error) {
	configManager := gorev.NewIDEConfigManager()
	if err := configManager.LoadConfig(); err != nil {
		return nil, fmt.Errorf("%s: %w", i18n.T("error.ideConfigLoadFailed"), err)
	}
	return configManager, nil
}

// getIDEIconForCLI returns CLI-friendly icons for IDE types
func getIDEIconForCLI(ideType gorev.IDEType) string {
	switch ideType {
	case gorev.IDETypeVSCode:
		return "🔵"
	case gorev.IDETypeCursor:
		return "🖱️"
	case gorev.IDETypeWindsurf:
		return "🌊"
	default:
		return "💻"
	}
}
