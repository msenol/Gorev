# Contributing to Gorev

> **Version**: This documentation is valid for v0.19.0
> **Last Updated**: December 29, 2026

Gorev is a task management server for AI assistants (MCP) with a REST API, an embedded Web UI and a VS Code
extension. This page is the contributor guide for the code of v0.19.0: how to set it up, how the repository is laid
out, the standards to follow and the steps for the changes a contributor makes most often.

## Setting Up

Prerequisites: Go 1.23.2 or newer (`gorev-mcpserver/go.mod`; CI uses Go 1.23), `golangci-lint` v2 (CI uses
v2.16.0; `.golangci.yml` is written for version 2), Node.js 18 or newer (the CI uses Node 22; the extension targets
VS Code `^1.95.0`), `make`, `git`, Docker only for the image targets, and `npm ci` at the root for `markdownlint-cli`,
`markdown-link-check` and `cspell`.

```bash
git clone https://github.com/msenol/Gorev.git
cd Gorev
make deps
# Build the Web UI into the embed directory, then build the server binary
cd gorev-mcpserver
make build
# Run the Go tests (the Web UI has to be built first)
make test
# Initialize a workspace database and start the server
./gorev init
./gorev serve --debug
```

The Web UI has to be built before the Go build and before the Go tests. `gorev-mcpserver/Makefile` target `build`
runs `build-web` first: `npm run build` in `gorev-web` writes the bundle to `gorev-mcpserver/cmd/gorev/web/dist`.
That directory is not in the repository; `cmd/gorev/web_embed.go` embeds it with `//go:embed web/dist` into
`WebDistFS`, so a Go build or test fails until the bundle exists. The build command of the package is
`go build -o gorev ./cmd/gorev` (`main.go` alone does not compile; the package has many files). The CI builds the
bundle with `.github/actions/web-ui` (`npm install` and `npm run build` in `gorev-web`).

The root `make build` builds the server and the extension, and `make test` runs both suites; without a display run
the extension suite alone with `xvfb-run -a npm test` in `gorev-vscode`. Extension development opens `gorev-vscode`
in VS Code and presses F5; `npm run compile` compiles and `npm run watch` watches. `gorev.connectionMode` (`auto`,
`local`, `docker`, `remote`) with `gorev.serverPath` chooses the server (`gorev-vscode/README.md`).

The language of the process is `--lang`, then `GOREV_LANG`, then the first two letters of `LANG`, then Turkish
(`docs/development/gelistirme.md`). Use `./gorev serve --debug --lang=en` or set `GOREV_LANG=en`.

```bash
# Answer a tools/list request on stdio without opening the REST API; stop with Ctrl+C
echo '{"jsonrpc": "2.0", "id": 1, "method": "tools/list"}' | ./gorev serve --no-api
# List the tools the server registers, and call one
./gorev mcp list
./gorev mcp call ozet_goster
```

`serve` starts MCP on stdio and the REST API with the Web UI on port 5082; `--api-port` moves the port and
`--no-api` leaves the API out. The CLI has no test or stdio-only flag.

## Repository Structure

```text
gorev/
├── gorev-mcpserver/     # Go module github.com/msenol/gorev: cmd/gorev/, internal/, test/, docs/, Makefile
├── gorev-vscode/        # VS Code extension (TypeScript): src/, test/unit/, test/utils/, test/integration/
├── gorev-web/           # Web UI source (React + Vite), built into cmd/gorev/web/dist
├── gorev-npm/           # npm package @mehmetsenol/gorev-mcp-server: bin/gorev-mcp, index.js, postinstall.js
├── docs/, website/, scripts/ # docs, landing site, validate-docs.sh, release-notes.sh, check-links.sh, ...
├── .github/             # workflows (go-test, docs-quality, vscode-extension, build-release, npm-publish)
├── Makefile, Dockerfile, docker-compose.yml, package.json (documentation tools), server.json
└── CLAUDE.md, CONTRIBUTING.md, .markdownlint.json, cspell.json
```

### Go Packages and Other Folders

- `cmd/gorev`: the CLI. `main.go` (`newRootCommand`, `resolveLanguage`, `writeError`, `runServer`, the `serve`,
  `version`, `init`, `template` and `ide` commands), `mcp_commands.go` (`mcp` commands), `daemon.go` (`daemon`,
  `daemon-stop`, `daemon-status`), `mcp_proxy.go` (`mcp-proxy`), `process_manager.go`, `seed.go` (`seed-test-data`),
  `web_embed.go` (`WebDistFS` from `web/dist`) and `migrations_embed.go` (`getEmbeddedMigrationsFS`).
- `internal/mcp`: `tool_registry.go` (`ToolRegistry`, `NewToolRegistry`, `RegisterAllTools`, the 27 tools and their
  handler bindings), `handlers.go` (`Handlers`, `YeniHandlers`, `YeniHandlersWithDebug`), `tool_helpers.go`
  (`ParameterValidator`, `CommonValidators`, formatters), `result.go` (`TextOf`), `server.go` (`YeniMCPSunucu`,
  `ServeSunucu`, `ListTools`).
- `internal/api`: `server.go` (`APIServer`, `NewAPIServer`, `setupRoutes`, handlers), `request_helpers.go`,
  `workspace_manager.go` (`WorkspaceManager`), `workspace_models.go` (`WorkspaceContext`), `middleware/workspace.go`
  (`WorkspaceMiddleware`), `mcp_bridge.go` (`/api/v1/mcp/*`), `export_import.go`, `static.go` (`ServeStaticFiles`).
- `internal/gorev`: `modeller.go` (`Gorev`, `Proje`, `Etiket`, `Ozet`), `is_yonetici.go` (`IsYonetici`),
  `veri_yonetici.go` (`VeriYonetici`, the migration runner), `veri_yonetici_interface.go`
  (`VeriYoneticiInterface`), `errors.go` (`InvalidInputError`, `NotFoundError`, `IsInvalidInput`), and the business
  and data files for templates, search, NLP, export/import, AI context, file watching, filter profiles, search
  history, suggestions, IDE detection and extension installation.
- `internal/atomicfile` (a file is written so that a reader sees its old or its new content), `internal/homedir`
  (the `~/.gorev-daemon` directory of the lock file and the AI key), `internal/secret` (seals the key of an AI
  provider before it is stored).
- `internal/ai` (providers, prompts, `AIService`), `internal/config` (`ServerConfig`, `DefaultConfig`, modes `local`
  and `centralized`), `internal/constants` (`GetValidTaskStatuses`, `GetValidPriorities`, `ParamName`,
  `ParamDefinition`, `ParamValues`, `ParamTemplateID`, `ParamStatus`, `TaskListSortOrders`, `TaskListFilters`,
  `ValidSearchSortBy`, `ValidSuggestionTypes`, `ValidActiveProjectActions`), `internal/daemon` (lock file, health
  checks, `ClientTracker`), `internal/websocket` (hub and emitters `EmitTaskCreated`, `EmitTaskUpdated`, ...).
- `internal/i18n`: `manager.go` (`Initialize`, `T`, `TWithLang`), `helpers.go` (`FromContext`, `SetLanguage`,
  `DetectLanguage`, `SupportedLanguages`, the typed helpers `TValidation`, `TInvalidValue`, `TCreated`,
  `TFetchFailed`, ...), `locales_embed.go`, `locales/` (`tr.json`, `en.json`, `tr_flat.json`, `en_flat.json`).
- `internal/veri`: `embed.go` embeds `migrations/*.sql` (`MigrationsFS()`); `migrations/` holds `000001` to
  `000019`, each with a `.up.sql` and a `.down.sql` file.
- `internal/testing`: `helpers.go` (`SetupTestDatabase`, `SetupTestEnvironmentBasic`, `SetupTestEnvironmentWithConfig`,
  `InTheLanguages`, `CauseOf`, `UseTempHome`), `seeder.go` (`TestDataSeeder`), `fixtures/sample_data.go`,
  `tasks.go` (`StoreTask`), `task_ids.go` (`SeedShortIDTasks`), `links.go` (`SeedLinksOfATask`,
  `SayanVeriYonetici`), `exportshape.go` (`SeedExportShape`), `race_enabled.go` / `race_disabled.go`
  (`RaceDetectorEnabled`). `test/`: integration tests in package `test` with `migrations_embed.go`.
- `gorev-vscode`: `src/api/client.ts` (`ApiClient`) calls the REST API and the MCP bridge; `src/extension.ts`,
  `src/commands`, `src/providers`, `src/panels`, `src/managers`, `src/models`, `src/utils` hold the extension;
  `test/unit` has one mocha file per module; `test/utils/testHelper.js` (`TestHelper`) builds the test doubles;
  `test/integration/playwright` has the Playwright suites (`npm run test:api`, `npm run test:ui`, `npm run test:e2e`).
- `gorev-web`: `src/api/client.ts` is its axios client (base `/api/v1` with the workspace headers); `vite.config.ts`
  writes the build to `../gorev-mcpserver/cmd/gorev/web/dist` and proxies `/api` to port 5082 on the dev server.
- `gorev-npm`: `bin/gorev-mcp` and `index.js` wrap the platform binary; `postinstall.js` downloads the binary for
  the platform from the GitHub releases into `binaries/`.

## Code Standards

Rule 15 of `CLAUDE.md` is the standard of the project: zero tolerance for shortcuts, workarounds or technical debt.

- Fix the root cause; no temporary workaround or quick fix; no duplicated code (DRY). Never bypass lint or test
  rules: no `//nolint`, `@ts-ignore`, `eslint-disable`, disabled test or disabled check.
- Keep the domain in Turkish: packages, tables (`gorevler`, `projeler`, `baglantilar`) and domain values use
  Turkish terms, while columns are English since migration `000011_rename_fields_to_english` and technical terms
  and identifiers are English. Status values are `beklemede`, `devam_ediyor`, `tamamlandi`, `iptal`; priorities
  are `dusuk`, `orta`, `yuksek`.
- Every user-facing message goes through `internal/i18n`. Inside a request use
  `i18n.TWithLang(i18n.FromContext(ctx), "key", data)`; an MCP handler takes `lang := h.extractLanguage()` and
  passes it to the typed helpers (`i18n.TInvalidValue(lang, ...)`, `i18n.TCreateFailed(lang, ...)`).
  `i18n.T("key", data)` is for texts outside a request (command line, start-up, tool descriptions). A new key goes
  into all four files in `internal/i18n/locales/` (`tr.json`, `en.json`, `tr_flat.json`, `en_flat.json`).
- Wrap errors with context: `fmt.Errorf("context: %w", err)`. Mistakes of the caller (a value outside an enum, a
  short ID naming two tasks, a start over an unfinished dependency, a completion over an unfinished subtask, a
  link closing a circle) are `InvalidInputError`; a missing record is a `NotFoundError` (`errors.go`).
  `gorev.IsInvalidInput(err)` selects 400 or 500 in the REST API and the caller's message in an MCP tool.
- Templates are mandatory for task creation since v0.10.0: use `templateden_gorev_olustur`, one of the templates
  `template_listele` shows; the built-in aliases are in `docs/api/MCP_TOOLS_REFERENCE.md`.
- `make fmt` formats Go and the extension's TypeScript; `make lint` must pass without a finding (`.golangci.yml`).

## Adding an MCP Tool

`ToolRegistry` in `internal/mcp/tool_registry.go` registers each tool's schema and handler.
`RegisterAllTools` calls `defineTools`, which fills the tools from `registerTaskManagementTools`,
`registerProjectManagementTools`, `registerTemplateTools`, `registerUnifiedTools`, `registerFileWatcherTools` and
`registerAdvancedTools`, and adds each with `s.AddTool` from mcp-go. `ListTools()` gives the same tools to
`gorev mcp list`. Follow `ozet_goster`, the simplest tool, step by step.

1. **Handler** (`internal/mcp/handlers.go`): add a method on `*Handlers`, named for your tool and following
   `OzetGoster`, with the signature
   `func (h *Handlers) MyTool(params map[string]interface{}) (*mcp.CallToolResult, error)`.
   Take `lang := h.extractLanguage()` (the MCP signature has no context, so the language is the process language from
   `i18n.FromContext(context.Background())`) and build `ctx := i18n.WithLanguage(context.Background(), lang)`.
   Validate with `h.toolHelpers.Validator` (`CommonValidators` in `tool_helpers.go`): `ValidateRequiredString`,
   `ValidateOptionalString`, `ValidateEnum`, `ValidateEnumWhenGiven`, `ValidateNumber`, `ValidateBool`,
   `ValidatePagination`, and the task shortcuts `ValidateTaskID` and `ValidateTaskPriority`. A unified tool calls
   `h.toolAction(params, "action", constants.ValidActiveProjectActions)`. The server does not check a call against
   the schema, so the handler refuses a bad value. Call the business layer on `h.isYonetici`; do not run SQL or
   write a status in a handler, since the rules of a status change belong to the business layer. Answer with
   `mcp.NewToolResultText(...)` (markdown) or `mcp.NewToolResultError(...)` from `github.com/mark3labs/mcp-go/mcp`,
   using `i18n.TWithLang(lang, "key", data)` or a typed helper (`TCreated`, `TFetchFailed`, `TInvalidValue`, ...);
   `TextOf` in `result.go` extracts the text for the CLI. Wrap an error of the business layer with
   `islemHatasi(lang, "fetch", "summary", err)`: a caller's mistake or a missing record keeps its message, anything
   else becomes the failure of the operation with its cause. A tool that changes a task records it with
   `h.etkilesimKaydet(ctx, task.ID, constants.InteractionUpdated)` (or `InteractionCreated`,
   `InteractionCompleted`), which the summary of `gorev_context` counts.

2. **Registration** (`internal/mcp/tool_registry.go`): in the matching register method (`registerAdvancedTools`,
   `registerTaskManagementTools`, ...) add a `tr.add` call; `ozet_goster` is in `registerAdvancedTools`, with
   `mcp.Tool{Name: "ozet_goster", Description: i18n.T("tools.descriptions.ozet_goster", nil), InputSchema:
   mcp.ToolInputSchema{Type: "object", Properties: map[string]interface{}{}}}` and its handler
   `tr.handlers.OzetGoster`. The description uses a key under `tools.descriptions` (`tools.descriptions.ozet_goster`
   above); parameter descriptions come from `i18n.TParam`, or a key under `tools.params` (as
   `i18n.T("tools.params.export.output_path", nil)`); and enums come from `internal/constants`
   (`GetValidTaskStatuses()`, `GetValidPriorities()`, `TaskListSortOrders()`, `TaskListFilters()`,
   `ValidSearchSortBy`, `ValidSuggestionTypes`, ...). `TestRegistryDescribesEveryParameterThroughTheTranslation`
   requires every parameter description in Turkish and in English, and fewer than ten of them to read the same in
   the two languages.

3. **Both switch statements**: add a case for the tool to `Handlers.CallTool` in `handlers.go` (used by
   `gorev mcp call` and the other MCP CLI commands through `callTool` in `cmd/gorev/mcp_commands.go`) and to
   `APIServer.dispatchMCPTool` in `internal/api/mcp_bridge.go` (the dispatcher of the REST MCP bridge
   `/api/v1/mcp/*`, which the extension calls and which emits the WebSocket events). A tool missing from a switch
   is answered as an unknown tool.

4. **Messages**: add the keys to all four files of `internal/i18n/locales/`: the nested `tr.json` and `en.json`
   and the flat `tr_flat.json` and `en_flat.json` (the runtime loads the flat files). The tests of
   `internal/i18n/locales_test.go` keep the four in line: `TestNestedAndFlatLocalesAgree`,
   `TestLocalesHaveTheSameKeys`, `TestLocalesHaveTheSamePlaceholders`, `TestNoLocaleKeyIsRepeated` and
   `TestEveryKeyTheCodeUsesIsTranslated`.

5. **Documents**: `TestToolDocumentsAgreeWithTheRegistry` (`internal/mcp/tool_reference_test.go`) compares the
   registry with three documents, which must all gain the section: `docs/api/MCP_TOOLS_REFERENCE.md`,
   `docs/guides/user/mcp-tools.md` and `gorev-mcpserver/docs/mcp-araclari.md`. A section has one parameter list
   opened by `**Parameters**:`, `**Parametreler:**`, `### Parameters` or `### Parametreler`; a bullet starts with
   the parameter in backticks, `(required)` or `(zorunlu)` marks the fields the schema requires for the whole tool,
   and enum values are written in parentheses joined with `|`. `TestTheNpmPageNamesTheRegisteredTools`
   (`homepage_reference_test.go`) checks the tool list and count of `gorev-npm/README.md`, and
   `TestTheDocumentsNameCommandsTheBinaryHas` requires a tool named after `gorev mcp call` to be registered.

6. **Tests**: add the schema assertions to `TestToolSchemasDeclareWhatTheHandlersRead` (`tool_registry_test.go`)
   and a unified tool to the table of `TestUnifiedToolsNameTheirActionsInTheProcessLanguage`. Handler tests live
   in `handlers_test.go` and the focused files (`schema_agreement_test.go`, `handlers_task_id_test.go`,
   `handlers_links_test.go`, ...); the helpers of `schema_agreement_test.go` (`schemaEnvironment`,
   `schemaEnvironmentInLanguage`, `answersText`, `answersError`, `featureTask`) run a handler and check its answer,
   `SetupTestEnvironment` (`test_helpers_test.go`) builds handlers on an in-memory database, and `TestCallTool`
   (`handlers_coverage_test.go`) covers the `CallTool` switch. Run
   `cd gorev-mcpserver && go test ./internal/mcp ./internal/i18n ./cmd/gorev`, then `make test`.

## Adding a REST Route

`NewAPIServer(port string, isYonetici *gorev.IsYonetici) *APIServer` (`internal/api/server.go`) creates the Fiber
app, installs `recover.New()`, `logger.New(...)`, `cors.New(...)` and `middleware.WorkspaceMiddleware` (in that
order), then calls `setupRoutes`: `/api/health` outside the version group, then the routes on
`api := s.app.Group("/api/v1")`, the route of the MCP bridge `/api/v1/mcp/*` among them;
`registerWebSocketRoutes` adds `/ws` and `/api/v1/ws/stats`, and `ServeStaticFiles` (`static.go`) mounts the Web UI
from `WebDistFS` after the API routes. Follow the project routes (`getProjects`, `getProject`, `createProject`) or
the export routes (`exportData`, `importData` in `export_import.go`).

1. Write a method on `*APIServer` in package `api`:

   ```go
   // MyRoute is a route of your own
   func (s *APIServer) myRoute(c *fiber.Ctx) error {
       iy, err := s.workspaceOf(c)        // the workspace of the request, else the error to answer
       if err != nil {
           return err
       }
       ctx := s.getContextFromRequest(c)  // Accept-Language (tr or en) in the context
       // parse c.Params(...) / c.BodyParser(&req), call iy.<Method>(ctx, ...)
       return c.JSON(fiber.Map{"success": true, "data": result})
   }
   ```

2. Parse with `request_helpers.go`: `stringField` and `copyString` accept the English names and the Turkish
   aliases older clients send; `parseDueDate` reads `YYYY-MM-DD`; `tagNames` reads a list or a comma-separated
   text; `paging` and `paginate` apply `limit` and `offset`; `jsonList` turns a nil list into `[]`; `gorevBul`
   resolves a task by a full or a short ID (404 for none, 400 for a short ID naming two) and `projectNotFound`
   checks a project. The envelope is `{"success": true, "data": ..., "total": n, "message": ...}`; a creation
   answers `fiber.StatusCreated`.

3. The workspace comes from the headers `X-Workspace-Id`, `X-Workspace-Path` and `X-Workspace-Name`, which
   `WorkspaceMiddleware` (`middleware/workspace.go`) stores in Fiber locals (`workspace_id`, `workspace_path`,
   `workspace_name`), loads with `WorkspaceManager.GetWorkspace` and stores its `IsYonetici` under `is_yonetici`.
   `workspaceOf` reads it and falls back to the manager of the directory the server was started in. A daemon has
   none: there `workspaceOf` gives the error to answer, `400` for a request which names no workspace and `404` for
   one which is not registered. `GetWorkspaceID`, `GetWorkspacePath`, `GetWorkspaceName` and `GetIsYonetici` read
   the locals.

4. Return errors from the handler: the Fiber `ErrorHandler` of `NewAPIServer` maps a `gorev.InvalidInputError`
   (through `gorev.IsInvalidInput`) to 400, a `*fiber.Error` (from `fiber.NewError`) to its status, else 500, with
   the body `{"error": true, "message": err.Error()}`. Missing tasks and projects use `fiber.StatusNotFound`
   (`gorevBul`, `projectNotFound`).

5. Register the route in `setupRoutes` on the `api` group, for example `api.Get("/my-path/:id", s.myRoute)`.

6. Who calls the API: the Web UI (`gorev-web/src/api/client.ts`, axios with base `/api/v1` and the workspace
   headers) and the extension (`gorev-vscode/src/api/client.ts`, `ApiClient` with base `http://localhost:5082` and
   `/api/v1`, the same headers, and `callTool` posting to `/mcp/<name>`); follow a user-facing route into both.

7. Tests: `internal/api/server_contract_test.go` has `callAPI`, `callAPIInLanguage`, `callTasks`, `apiResponse` and
   `setupContractTestServer` (a workspace database on disk, so every pooled connection sees the same file) and
   drives the app with `server.app.Test(req)`. The rule tests are `server_rules_test.go`
   (`TestTheRoutesKeepTheRulesOfTheBusinessLayer`), `server_mistakes_test.go` (400 and nothing written),
   `server_task_id_test.go` and `server_links_test.go`.

## Adding a CLI Command

The command line is built by `newRootCommand()` in `cmd/gorev/main.go` with cobra. Its commands are `serve`,
`version`, `init`, `template` (`list`, `show`, `init`, `aliases`), `mcp` (`list`, `call`, `list-tasks`,
`create-task`, `task-detail`, `projects`), `ide` (`detect`, `install`, `uninstall`, `status`, `update`, `config`,
`config set`), `daemon`, `daemon-stop`, `daemon-status`, `mcp-proxy` and `seed-test-data`. Follow one of them, for
example `createMCPListCommand` (`mcp_commands.go`) or `createIDECommand` (`main.go`).

- A command is a `&cobra.Command{Use: ..., Short: i18n.T("cli.<key>", nil), Long: ..., Example: ...,
  RunE: func(cmd *cobra.Command, args []string) error { ... }}`. Its texts come from the bundles: descriptions in
  `cli.*`, flags in `flags.*` (or `cli.debug`, as `serve` and `mcp` do; `mcp-proxy` has `flags.debugLogging`);
  add the keys to the four
  locale files. Subcommands are attached with `AddCommand`; the top-level ones are listed in
  `rootCmd.AddCommand(...)`. Flags use `cmd.Flags()` or `cmd.PersistentFlags()`.
- `resolveLanguage` (the `PersistentPreRunE` of the root command) resolves the language after the flags are
  parsed: `--lang` (a persistent root flag), else `GOREV_LANG`, else the prefix of `LANG`, else Turkish; an
  unsupported `--lang` is refused with `error.unsupported_language`. `i18n.Initialize()` runs in `main` and
  `writeError` reports a failed command with `cli.error`.
- A command that opens a database uses `openVeriYonetici` / `getDatabasePath` (`main.go`): the workspace
  `.gorev/gorev.db`, `~/.gorev/gorev.db` or the path of `GOREV_DB_PATH` (the order is in
  `docs/guides/features/multi-workspace.md`). `initWorkspaceDatabase` creates `.gorev/gorev.db` (or
  `~/.gorev/gorev.db` with `--global`) and refuses a path that already holds a database.
- A command that calls an MCP tool uses `callTool` (`mcp_commands.go`) and `Handlers.CallTool`, so the tool needs a
  case there (see "Adding an MCP Tool"). `printToolResult` prints the answer text, or the whole answer as JSON
  with `--json`; an error answer fails the command in both cases.
- Tests in `cmd/gorev`: `TestCommandShortsAreDescriptions` (every command has a short description in both
  languages, without `<no value>`), `TestCommandHelpsFollowTheLanguage` (the short, long, example and flag texts;
  add the command to its table), `TestRootCommandResolvesTheLanguage`, `TestTemplateCommands`, `TestIDECommands`,
  `TestMCPListCommandListsTheRegisteredTools`, `TestMCPCommandsRefuseBadInput`, `TestSeedTestData`,
  `TestDaemonCommandsAnswerInTheLanguage`. A command that opens the database has its own test in the package.
- `TestTheTextsNameCommandsTheBinaryHas` reads the flat locale files (`tr_flat.json`, `en_flat.json`) and requires
  every command named in a text to exist with its subcommands and flags. `TestTheDocumentsNameCommandsTheBinaryHas`
  does the same for every Markdown and HTML page of the repository (outside `node_modules`, `.git`, `.claude`,
  `out`, `dist`, `binaries` and `.vscode-test`), reading the fenced blocks and the code spans; a tool after
  `gorev mcp call` must be registered. Write a command in a page only as the binary has it, and never put a prose
  word right after the bare name of the binary in a code span.
- `TestThePagesOfTodayNameTheNewestVersion` reads the same pages for every version they state. A version banner
  is a label in bold: `Version`, `Versiyon`, `Sürüm`, `Geçerli Olduğu Sürüm` or `Applies to`, with the colon
  inside the bold or after it, which `versionLabel` of `internal/testing/markdown.go` matches. A page which
  states a version names the newest release of the changelog, and a banner is changed after the page is read
  against the code; `TestTheHomepagesNameTheNewestVersion` holds the homepages to the same version.
- The first heading of a page states its version too: a title which names versions names the newest release
  among them. The two references of the tools name it in their title, and are raised with every release
- A page which shows an older version or a design on purpose is left out of the tests which read the pages of
  today. The pages of `docs/legacy`, `docs/releases` and `docs/reports` say so by the name of their directory;
  a page in its own right has to say so at its top and is listed with those words in `historicalFiles` of
  `gorev-mcpserver/cmd/gorev/commands_test.go`, or `TestThePagesOfHistorySaySoAtTheirTop` fails.

## Adding a Database Migration

The schema lives in `gorev-mcpserver/internal/veri/migrations/`. A migration is a pair `NNNNNN_name.up.sql` and
`NNNNNN_name.down.sql` with a six-digit version, numbered from 1 without a gap. This directory is the only copy:
`internal/veri/embed.go` embeds `migrations/*.sql` with `//go:embed` and exposes `MigrationsFS()`. The commands
get it through `getEmbeddedMigrationsFS` (`cmd/gorev/migrations_embed.go`); the server gets it in
`openDatabase` (`internal/api/workspace_manager.go`), which opens the database of every workspace with it, wherever
the binary runs. The tests carry it in the `MigrationsFS` field of `TestDatabaseConfig`
(`internal/testing/helpers.go`); the tests of package `test` fill that field with their own
`getEmbeddedMigrationsFS` (`test/migrations_embed.go`). Nothing else lists a new file. There is no separate
migration command: a database is migrated when it is opened (`gorev init`, `serve`, the MCP commands,
`seed-test-data`, and each workspace a daemon or `serve` registers). The runner is `migrateDB` / `migrateDBWithFS`
in `internal/gorev/veri_yonetici.go`:

- It globs the `*.up.sql` files and refuses a directory which holds none (`error.migrationFilesNotFound`;
  `TestADatabaseIsNotOpenedWithoutMigrations` in `internal/gorev/migrations_test.go`), so that no database is
  opened without its tables. It creates
  `schema_migrations (version INTEGER PRIMARY KEY, dirty INTEGER NOT NULL DEFAULT 0)`, reads the version from the
  file name before the first `_`, and skips recorded versions.
  `migrationCalistir` runs the SQL and `INSERT INTO schema_migrations (version) VALUES (?)` in one transaction: a
  migration that fails halfway is rolled back and not recorded, and the next start runs it again
  (`TestAFailedMigrationLeavesTheDatabaseWhereItWas`). The `.down.sql` file is not run by the runner;
  `TestMigrationsFS` (`internal/veri/embed_test.go`) requires every version to have a non-empty up and down file.
- A database that lost its `schema_migrations` rows gets them from `repairMigrationStateIfNeeded` /
  `repairMigrationState`: when the table is empty it records every migration whose traces it finds. A trace is
  `table:name`, `index:name` or `column:table.column`, and the list in `repairMigrationState` names, per version,
  the groups of traces (version 5 is `column:gorevler.parent_id`, version 11 the renamed columns, version 14 the AI
  tables). Add an entry for a migration whose statements cannot run twice (`ALTER TABLE ... ADD COLUMN` and
  `RENAME COLUMN` have no `IF NOT EXISTS`); one that only updates rows, like
  `000019_orphaned_subtasks_become_roots`, can run again and needs no entry.
  `TestADatabaseWhichLostItsMigrationRecordsOpensAgain` opens a database at every version from 1 to the last with
  its records deleted and runs to the end, so a missing entry fails it.
  `TestASubtaskWhoseParentIsGoneBecomesARootTask` tests the data change of migration 19.

### Migration Scenario: Adding a Column to Tasks

The pattern is `000005_add_parent_id_to_gorevler`.

1. Create the two files with the next number and a name, following
   `000005_add_parent_id_to_gorevler.up.sql` and its `.down.sql` file: the up file adds the column with
   `ALTER TABLE gorevler ADD COLUMN ...` and any index; the down file reverses it. Table names and domain values
   stay Turkish; column names are English since migration 11.
2. Add the field to `Gorev` in `internal/gorev/modeller.go` with its JSON tag, and update the data layer in
   `internal/gorev/veri_yonetici.go`: `gorevSutunlari`, `gorevDegerleri` with `taramaHedefleri()` and `gorev()`,
   and the `INSERT` of `GorevKaydet`. A query that joins another table uses `onekliGorevSutunlari(onek)`, so
   update its scan too.
3. Add the trace of the new column (`column:gorevler.parent_id` is the one of migration 5) to
   `repairMigrationState` when the statement cannot run twice, and test the migration and the data layer, then the
   tools, routes, Web UI and extension that show the field.

## Writing Tests

The Go tests live next to the code (`*_test.go`). They use `stretchr/testify` (`require` for what ends the test,
`assert` for what reports and continues) and table-driven tests with `t.Run`.

### Helpers and Fixtures

- `SetupTestDatabase(t, config)` returns a `*gorev.VeriYonetici` and a cleanup function for `t.Cleanup`, on the
  migrations of `TestDatabaseConfig` or the embedded `MigrationsFS`. `DefaultTestDatabaseConfig()` uses an in-memory
  database (`UseMemoryDB`), creates the default templates and initializes i18n. `SetupTestEnvironmentBasic(t)` wraps
  it into a `*gorev.IsYonetici`; `SetupTestEnvironmentWithConfig(t, config)` adds a custom config and optional
  seeding with `TestDataSeeder` (`SeedTestData`).
- Every pooled connection of an in-memory database gets a database of its own (`helpers.go`). A test that works
  from several goroutines or connections uses `UseTempFile: true` (a file in `t.TempDir()`) or `CustomPath`; prefer
  `MigrationsFS` over `MigrationsPath` when the config carries it.
- Fixtures: `internal/testing/fixtures/sample_data.go` holds the sample projects, tasks, subtasks, dependencies and
  tags used by `TestDataSeeder` (`NewTestDataSeeder`, `SeedAll`), which `gorev seed-test-data` also uses. For one
  task without the template flow there is `StoreTask` (`tasks.go`); shared ID starts, `SeedShortIDTasks` and the
  constants of `task_ids.go` (`TekID`, `OrtakID1`, `OrtakID2`, `TekBas`, `OrtakBas`); links, `SeedLinksOfATask`
  (`links.go`); export and import, `SeedExportShape`, `ExportWorkspaceToFile`, `CheckExportShape`
  (`exportshape.go`).
- `InTheLanguages(t, check)` runs a check once per language; `UseTempHome` puts the home directory (the daemon lock
  file, for one) under `t.TempDir()`; `CauseOf` checks that an error starts with its translated message and returns
  the wrapped cause. `RaceDetectorEnabled` (`race_enabled.go` / `race_disabled.go`, build tag `race`) lets a timing
  test raise its budget under the race detector.
- `Chdir(t, dir)` changes the working directory for the rest of the test, for code which must find nothing next to
  the binary; `DaemonStandingIn(t, status)` starts a server that stands in for the daemon and
  `PortOfDaemonStandingIn(t, server)` gives its port, so that no test touches the daemon which may run on 5082;
  `HoldsTable(t, dbPath, table)` reads the schema of a database file.

### Mocks and Real Databases

Prefer a real database through `internal/testing` (or `SetupTestEnvironment` in `internal/mcp/test_helpers_test.go`,
which builds handlers on an in-memory database): the rules live in the business and data layers, SQL and
migrations, so the tests of status changes, dependencies, subtasks, deletion, export and import, search and the
REST contract run on real SQLite and catch what a mock would hide. A mock is for what the code calls outside the
process, as `MockVeriYoneticiAI` in `internal/gorev/ai_context_yonetici_test.go` mocks `VeriYoneticiInterface` with
`testify/mock` for the AI context manager, or for counting calls, as `SayanVeriYonetici` in
`internal/testing/links.go` wraps a real manager. The extension tests use `sinon` and `axios-mock-adapter` in
`gorev-vscode/test/utils/testHelper.js`; `TestHelper.createMockAPIClient()` returns the real `ApiClient` with a
mocked transport, so the test checks the request the extension makes.

### Table-Driven Tests and Languages

- A table of cases with `name`, inputs and expected values, run with `t.Run(tc.name, ...)`, is the usual shape:
  see `TestTheMistakesOfACallerAreInvalidInput` (`internal/gorev/caller_mistakes_test.go`),
  `TestTheMistakesOfAClientAreAnsweredWith400` (`internal/api/server_mistakes_test.go`) and
  `TestTheToolsNameATaskByAShortID` (`internal/mcp/handlers_task_id_test.go`). `internal/mcp/test_helpers_test.go`
  and `table_driven_test.go` hold the generic runners (`runTableDrivenTest`, `TestCase`, `ValidationTestCase`,
  `HandlerTestCase`, `ValidationTestRunner`).
- A test that checks a message sets the language with `i18n.SetLanguage("en")` and resets it with
  `t.Cleanup(func() { _ = i18n.SetLanguage("") })`, or runs both languages with `testing.InTheLanguages`. Compare
  with `i18n.TWithLang("en", "key", data)`, not with a copied string.

### Coverage and the Root `test` Package

- The server is at 70.7% of its statements (`CLAUDE.md`); the goal is 80%+. `make test-coverage` in
  `gorev-mcpserver` runs `go test -v -coverprofile=coverage.out ./...` and writes `coverage.html`
  (`make server-coverage` at the root); the CI runs
  `go test -race -p 1 -coverprofile=coverage.txt -covermode=atomic -timeout 60m ./...` and keeps `coverage.txt`.
- The VS Code extension has no coverage report: its suite runs inside the VS Code extension host, where no
  coverage collector is attached. Its tests still have to pass, and a new module comes with its unit test. Every
  new code comes with tests; a bug fix comes with a test that failed before the fix.
- The root `test/` package (`gorev-mcpserver/test`, package `test`) holds the integration tests
  (`integration_test.go`, `mcp_server_integration_test.go`, `export_import_integration_test.go`,
  `ide_integration_test.go`). There is no integration build tag; run `go test ./test -v` in `gorev-mcpserver`. They
  use embedded migrations through `getEmbeddedMigrationsFS` (`test/migrations_embed.go`) and
  `SetupTestEnvironmentWithConfig`, so they exercise the MCP handlers against a real database.

## Before a Commit and a Pull Request

```bash
# Format Go and the extension TypeScript
make fmt
# Update dependencies when go.mod or package.json changed
make deps
# Lint the server (golangci-lint), the extension and the Web UI
make lint
(cd gorev-mcpserver && go vet ./...)
make test
```

`make test` runs the Go suite and the extension suite (`npm test`); without a display run the extension suite alone
in `gorev-vscode` with `xvfb-run -a npm test`. `make pre-commit` is `fmt lint test`. While working, run one package
or one test: `cd gorev-mcpserver && go test -v -run TestTheToolsNameATaskByAShortID ./internal/mcp` or
`go test ./internal/gorev -v`.

For documentation, install the tools once with `npm ci` at the root, then:

```bash
npx --no-install markdownlint -c .markdownlint.json CONTRIBUTING.md
npx --no-install cspell --no-progress CONTRIBUTING.md
./scripts/validate-docs.sh
./scripts/validate-docs.sh --versions --verbose
```

`validate-docs.sh` runs the markdown lint, the link check, the spell check, the version consistency and the
required-file check; `--versions` checks only the version (`VERSION` in `gorev-mcpserver/Makefile`, the version of
`gorev-npm/package.json` and `server.json`, and the newest entry of `CHANGELOG.md` read by
`scripts/release-notes.sh --latest-version`). `.markdownlint.json` limits a line to 120 characters and requires the
language of a fenced block; `cspell.json` is the spelling dictionary.

Commit messages follow `<type>(<scope>): <subject>`, with `feat`, `fix`, `docs`, `test`, `refactor`, `style`,
`chore` or `ci` as the type, for example `feat(mcp): add advanced search tool` or
`test(handlers): add edge case tests for bulk operations`.

Three workflows run on every pull request (and on a push to `main` and `develop`):

- `.github/workflows/go-test.yml`: builds the Web UI with `.github/actions/web-ui`, downloads and verifies the Go
  modules, runs `golangci-lint` v2.16.0 and runs
  `go test -race -p 1 -coverprofile=coverage.txt -covermode=atomic -timeout 60m ./...`.
- `.github/workflows/docs-quality.yml`: runs `npm run lint:md:check`, `./scripts/check-links.sh`, `npm run docs:links`,
  `npm run docs:spelling`, `./scripts/validate-docs.sh --versions --verbose`, a check that the release notes of
  the newest version can be read and a documentation structure check, then `./scripts/validate-docs.sh --verbose`.
- `.github/workflows/vscode-extension.yml`: runs `npm ci` and `xvfb-run -a npm test` in `gorev-vscode` (compile,
  lint, then the unit suite in the extension host).

Two more run on a pull request which changes what they check: `.github/workflows/validate-registry-entry.yml`
runs `mcp-publisher validate` on `server.json`, the check the MCP Registry itself makes, and
`.github/workflows/windows-installer.yml` runs `install.ps1` on Windows (`scripts/test-install.ps1`).

The release workflows (`.github/workflows/build-release.yml`, `.github/workflows/npm-publish.yml`) run on `v*`
tags and by hand, not on a pull request. Both validate the entry of the MCP Registry before anything is
published, and `npm-publish.yml` publishes through trusted publishing: the settings of the package on npm name
the workflow as its trusted publisher, with "Allow npm publish" on. The steps of a release are in the
[Release Süreci](docs/development/gelistirme.md#-release-süreci) section of the Turkish developer guide. Open an
issue for what you plan to change, keep a pull request to one subject, update the pages the change makes stale,
and wait for the workflows.

## Practices That Help

### Debugging and a Bug Fix

`./gorev serve --debug` writes debug logs to stderr: the mode, the language, the database path and the migration
lines (`serve`, `mcp` and `mcp-proxy` take `--debug`). `./gorev mcp call ozet_goster --json` shows the whole answer
of a tool as JSON; without `--json` it prints the answer text and fails on an error answer. `./gorev serve --no-api`
answers MCP on stdio without the REST API. The workspace database is `.gorev/gorev.db`; stop the server before
removing it (SQLite's `-wal` and `-shm` files stay next to it while it is open) and run `./gorev init` again.
`gorev init` refuses a path that already holds a database; `sqlite3 .gorev/gorev.db "PRAGMA integrity_check;"`
inspects the file; the order of possible database paths is in `docs/guides/features/multi-workspace.md`.

Reproduce a bug in a test first: a table-driven test with `SetupTestDatabase` (or the `internal/mcp` environment)
that checks the rule the code has to keep, not only the symptom. Run it with
`go test -v -run TestName ./internal/...` from `gorev-mcpserver`; fix the root cause in the layer that owns the rule
(a status rule belongs to the business layer, not to a handler or a route); keep the test as the regression test;
run the gates above and update the pages the change makes stale.

### Performance and Database Work

SQLite runs in WAL mode with a busy timeout (`PRAGMA journal_mode=WAL`, `PRAGMA busy_timeout=10000` in
`VeriYonetici`), and writes retry with `retryOnBusy` while the database is busy. A test that needs several
connections uses a file database (`UseTempFile`). The three largest packages take ten to twelve minutes each under
the race detector, which is why the CI runs one package at a time (`-p 1`), and `RaceDetectorEnabled` lets the
timing tests raise their budgets under it. Benchmarks and profiles:

```bash
cd gorev-mcpserver
go test -cpuprofile=cpu.prof -bench=. ./internal/mcp
go tool pprof cpu.prof
go test -memprofile=mem.prof -bench=. ./internal/mcp
go tool pprof mem.prof
go test -race -p 1 -timeout 60m ./...
```

## Where to Ask and Related Pages

Open an issue at https://github.com/msenol/Gorev/issues for a question, a bug or a feature you plan to work on.

- [CLAUDE.md](CLAUDE.md): the project rules (Rule 15) and the command overview
- [Geliştirici Rehberi](docs/development/gelistirme.md): the Turkish developer guide (v0.19.0)
- [Testing Guide](docs/development/testing-guide.md), [Debugging Guide](docs/development/debugging-guide.md),
  [Multi-Workspace Guide](docs/guides/features/multi-workspace.md)
- [MCP Tools Reference](docs/api/MCP_TOOLS_REFERENCE.md), [MCP Tools Usage Guide](docs/guides/user/mcp-tools.md)
  and the [Turkish reference](gorev-mcpserver/docs/mcp-araclari.md): the three documents of the registry test
- [REST API Reference](docs/api/rest-api-reference.md) and [API Referansı](docs/api/api-referans.md);
  [VS Code Extension](gorev-vscode/README.md) and [npm package](gorev-npm/README.md)
