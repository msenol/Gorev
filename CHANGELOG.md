# Changelog

All notable changes to Gorev will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Fixed

- `docs/guides/user/vscode-extension.md` describes the extension of v0.6.1, with thirteen commands and the
  settings which no longer exist, and eight pages sent a reader to it as the guide of the extension. The page
  says at its top that it is the record of v0.6.1, and the pages link to the READMEs of the extension, which a
  test keeps in line with its manifest
- Twenty-two pages written between June and October 2025 which record an older version (release notes, reports,
  plans and summaries) read as pages of today. Each says at its top what it is, and the tests which read the
  pages leave it out
- The English documentation index offered the design of the architecture v2 as the system architecture and
  did not list the page which describes the binary. It leads to the Daemon Architecture now and calls v2 a
  design. The index and the homepages also offered the roadmap of June 2025 as the complete history of the
  project: they call it a record and lead to the changelog
- The developer guides under `docs/development/` were read against the code. `debugging-guide.md` described the
  architecture before the daemon and a markdown parser the extension does not have; `web-ui-development.md` named
  an environment variable, a build output, a four-step task wizard and test scripts which do not exist;
  `concurrency-guide.md` and `testing-guide.md` showed helpers and types of v0.11.1 which no longer compile, and
  workflows which do not exist; `go-setup-guide.md` asked for Go 1.21 and a migration tool the project does not
  use; `gelistirme.md` ran the test of the page banners in the wrong package and named `gorev.serverPath` for the
  docker mode; `marketplace-publishing.md` told to raise the version with `vsce publish minor|patch`, which fails
  the version checks. `testing-strategy.md` quotes the real tests now, and the notice of `dry-patterns-guide.md`
  covers the whole page. `gelistirme.md` and `CONTRIBUTING.md` name the three packages of `internal/` they left
  out. `nlp-processor.md`, `markdown-linting.md` and `contributing.md` were read and are accurate
- `ROADMAP.md` and `docs/development/ROADMAP.md` are the plan of September 2025, which v0.16.0 to v0.19.0
  overtook: both say so at their top, and the tests which read the pages of today leave them out. The homepages
  and the documentation index call the roadmap a record instead of the future plans
- `docs/guides/features/multi-workspace.md` named `gorev.serverPath` as the setting which gives the compose file
  of the `docker` mode of the extension; the setting is `gorev.dockerComposeFile`
- In the centralized mode only the task list was filtered by the workspace: a workspace read the projects,
  the tasks by ID, the templates and the summary of every workspace in the shared database, and changed and
  deleted their tasks by ID. Every read and write of the managers and of the REST routes is scoped by the
  workspace now, and a record of another workspace is answered as one that is not there. Templates hand out
  their workspace and are stored under it; the built-in ones stand under `default` and are shared. The active
  project is still one row: a workspace reads and clears it only when it is its own project, and setting its
  own overwrites the row
- A field takes the default its template gives it, in the places which fill a template: the Web UI form showed
  the default of every field it held and sent only what was typed, so leaving the priority select untouched was
  answered with the required fields missing; and `gorev mcp create-task` always sent `orta`, which the `security`
  template refuses, as its priority only takes `yuksek`. The form sends what it shows, and the command fills
  what it was not given with the defaults of the template
- `gorev_import` is atomic: it ran step by step on the pooled connection, so a step which failed left what the
  steps before it wrote in the workspace, reported as imported. It runs in one transaction now, and a failed
  step rolls every step back. An export names the version of the build which wrote it and the schema version
  of the database it read, where it named `v0.11.1` and `1.9` since then
- Answers name the language and the moment they are given in, and starts name their cause: `proje_listele`
  and the last-update line of `gorev_detay` printed English month abbreviations in both languages, the hints
  which teach `templateden_gorev_olustur` named `degerler` where the registry names `values`, and
  `GET /api/v1/ws/stats` answered the start time of the process as its timestamp. A detached daemon start
  keeps what the forked daemon prints in a log file by its lock file, and a failed start names its last lines,
  where the output went to the null device and only the timeout was reported
- `gorev serve --db-path` and `gorev daemon --db-path` are honoured in the local mode too: the flag reached
  only the centralized configuration, and the local server opened the database it found by itself. The docker
  mode runs `docker compose` in the proxy and in the extension, where the separate `docker-compose` binary
  current Docker no longer installs was run. The npm package refuses `windows-arm64` as unsupported in the
  wrapper and in its postinstall, where it named a binary no workflow builds
- In English the extension read counts with a plural noun for every count, a count of one among them
  ("1 tasks" in the status bar, the tree groups and the detail panel), and two tests pinned the grammar.
  A counted key carries its singular under a `.one` suffix now, and a count of one takes it; the Turkish
  bundle needs none, as Turkish has no plural of its own
- The l10n bundles carried 146 keys no source names — the `wizard.*` keys of a setup flow which no longer
  exists, one of them linking to a document which does not exist, `statusBar.tasksCount` beside the
  `statusBar.taskCount` the status bar uses, and whole families of an earlier UI. They are gone, and a test
  reads the bundles against the sources, so a key which stops being named fails instead of shipping in
  the package
- The extension package shipped its dependencies: 657 of its 800 files were `node_modules`, layouts and
  test suites of packages the extension does not run. It ships one bundle now, built by the
  `vscode:prepublish` step with esbuild, and `@types/ws` — a types package — is a devDependency like the
  types it always was. The package is 32 files, and the extension workflow fails if a `node_modules` file
  would travel in it again
- 61 of the 94 named string constants of `internal/constants` were read nowhere outside their file — 24
  of the 27 tool names, most of them tools the unified registry replaced, and the whole response-field
  and database-field blocks. They are gone, and a test reads the declarations against the module
  sources, so a constant which stops being read fails instead of standing in the file looking used.
  `CommonValidators` embeds its parameter validator now instead of forwarding five of its methods
- The migration runner copied the embedded migrations into a `gorev-migrations-*` temporary directory
  on every database open and printed DEBUG lines to stderr while doing it, and tests opened databases
  through a path-based constructor no production code used. One runner applies the `*.up.sql` files of
  the filesystem it is given, logging progress at debug level; the constructors take an `fs.FS`,
  `veri.MigrationsFS()` returns it without an error `fs.Sub` cannot give, and the project root is found
  by the `go.mod` which declares the module, not by a directory of migrations
- The runtime read only the flat locale bundles, and the nested `tr.json`/`en.json` were kept in step
  with them by tests alone. The loader flattens the nested files at start-up now — the flattening the
  agreement test proved equal to the flat files, key for key — and the `*_flat.json` files are gone,
  with seven dead migration error keys of the removed temp-directory runner
- `internal/websocket` carried two races: a broadcast which disconnected a client with a full buffer deleted
  from the client map under the read lock, and the read pump answered a ping by writing to the connection
  while the write pump broadcast on it, both pumps closing a connection the handler had already taken back.
  Writes are serialized now, the broadcast holds the write lock, and the handler closes the connection only
  after the write pump ended
- An in-memory database gave every pooled connection a database of its own, so a manager which served
  several goroutines scattered its data over the pool. `YeniVeriYonetici` opens `:memory:` as a named
  shared-cache database now: one manager, one database, still isolated from every other manager

### Tests

- `TestTheVersionHoldersNameTheNewestVersion` reads the badge of the two pages of the extension and the
  heading which opens `gorev-vscode/CHANGELOG.md`: the three were raised by hand, and nothing said when one
  was left behind
- `TestTheVersionBannersNameTheNewestVersion` reads a banner labelled `**Versiyon**`, `**Sürüm**`,
  `**Geçerli Olduğu Sürüm**` or `**Applies to**` too: nine more pages state their version this way
- `TestTheVersionBannersNameTheNewestVersion` reads the first heading of a page next to its banners, and is
  named `TestThePagesOfTodayNameTheNewestVersion`: a title which names versions names the newest release among
  them. Ten of the pages above carried an older version in their title
- `TestTheGuidesNameEveryPackageOfTheServer` reads the packages of `gorev-mcpserver/internal` and the two guides
  which list them: `atomicfile`, `homedir` and `secret` were named by neither
- `TestAWorkspaceReadsATaskByIDOnlyInItsOwnWorkspace`, `TestAWorkspaceDoesNotWriteATaskOfAnotherWorkspace`,
  `TestAWorkspaceSeesOnlyItsOwnProjects`, `TestASummaryCountsOnlyItsOwnWorkspace` and
  `TestAWorkspaceListsOnlyItsOwnTemplates` (package `gorev`), and `TestRESTRoutesAnswerOnlyForTheirOwnWorkspace`
  (package `api`): two workspaces in one shared database answer each with its own records only
- `TestAnExportNamesTheVersionOfTheBuildAndTheSchema` and `TestAFailedImportLeavesNothingBehind` (package
  `gorev`): an export names the build and the schema, and a failed import leaves nothing behind
- `TestTheTimestampOfTheWebSocketStatsIsNow` (package `api`), `TestProjeListeleNamesTheMonthInTheLanguageOfTheAnswer`
  and `TestTheExampleOfAMissingFieldNamesValues` (package `mcp`), `TestTheTemplateHintsNameValues` (package
  `i18n`) and `TestMCPCreateTaskWithoutPriorityTakesTheDefaultOfTheTemplate` (package `main`): the answers of
  the server name their language, their moment and their parameters
- `TestGetDatabasePath` names the database `--db-path` names ahead of the environment, and
  `TestADetachedStartNamesWhatTheChildSaid` reads the cause of a failed start from the log file of the daemon:
  a start says where it writes and what stopped it
- The npm package has tests (`index.test.js`, run by its test script): the platform names of the wrapper and
  of the postinstall, `windows-arm64` refused among them
- The Playwright suite (`sends the default a field shows when it is left untouched`): a task from the Web UI
  form with its priority select untouched is created with the default shown
- The l10n suite names the singular (`a count of one reads singular, every other count plural`) and reads
  every bundle key against the sources (`every key of the bundles is named in the sources`)
- `gorev-web` has unit tests (`fieldValue.test.ts`, under its test script and `make test`): the value a
  field shows is the value the submit sends, typed else the template default, a field cleared back to
  empty included
- `TestEveryNamedConstantIsUsed` (package `constants`) and `TestTheThreeListsOfTheToolsAgree` (package
  `mcp`): the named constants are read, and the registry, `CallTool` and the bridge dispatch agree on
  the tools
- `TestMigrationsRunFromTheGivenFilesystem` (package `gorev`) and the `the project root is found by its
  go.mod` subtest of `TestGetDatabasePath` (package `main`): the runner applies the migrations of the
  filesystem it is given, and the root is found by its module
- `internal/config`, `internal/ai/providers` and `internal/websocket` have tests for the first time: the
  server configuration and its environment, the providers against a local fake API (no network, no real
  provider), and the hub, the emitter and the handler over a real socket. The tests found the providers'
  two timeout setters and `ModelCost` dead code, and the websocket races above
- The Go workflow refuses a drop of the statement coverage below 76% (the suite stands at 76.7%; the goal
  of 80%+ is unchanged). The documents name the measured coverage instead of the 70.7% of December 2026

## [v0.19.0] - 2026-12-29

A query in natural language only reads from this version on: `gorev_search` changes no task, and it is
answered as its phrase asks, the same way at every run. `install.ps1` runs on Windows as the README tells a
user to run it, and a failed install no longer ends the shell. `gorev daemon-status` keeps the lock file of a
daemon which runs and answers nothing, where it took it before, and a start which is refused names the reason.
The npm package takes its language from the environment, as the binary does.

### Changed

- `server.json` is validated with the publisher of the MCP Registry before anything is published. Both release
  workflows call one job, `validate-registry-entry`, and every job which publishes waits for it. The entry of
  v0.18.1 was refused after npm held the version, which cannot be replaced. A pull request which changes the
  entry, the check or the publisher runs the same check
- `validate-docs.sh --versions` reads every one of its five versions: a file which is not there, or which states
  no version, fails the check where it was left out
- The release has a guide, in the developer guide, in place of five lines: the files which hold the version and
  what reads each, what runs before the tag, the two workflows and how the four channels are verified after it,
  the pitfalls of v0.18.1, and what is done when something has to change after the tag. The release command of
  the agent points to it, and the checklist of v0.16.3 moves to `docs/releases/`
- A page which states its version states the newest release, and a page which keeps the version of an older
  release says so at its top: `CONTRIBUTING.md` states the rule next to the tests which read the pages, and the
  table of the developer guide names the test which reads the banners
- The npm package takes the language from the environment as the binary does: `GOREV_LANG`, else the prefix of
  `LANG`, else Turkish. Its wrapper set Turkish when `GOREV_LANG` named none, whatever `LANG` said: a user whose
  `LANG` named English had Turkish from the package and English from the binary

### Removed

- The scripts of releases which no longer exist: `build-release.sh`, `create-github-release.sh`,
  `package-vscode-extension.sh` and `update-docs-version.sh`, hard-coded to old versions, and
  `gorev-mcpserver/VERSION`, which held v0.15.23. The workflows took their place
- Six files of layouts which are gone, at the root. `install-with-data.sh`, hard-coded to v0.14.0, installed a
  wrapper and copied the data files; `gorev-wrapper.sh`, `start-server.sh`, `start-extension.sh` and
  `fix-extension.sh` are helpers of the summer of 2025, two of them with the path of one machine; and
  `checksums.txt` is the list of v0.15.8, the only file which named them. Each release carries its own
- `gorev-mcpserver/binaries/linux-amd64/gorev`, an ELF binary of v0.15.5 of 17 MB which was tracked since
  2025-09-19, and the 25 files under `gorev-npm/node_modules/`, which were tracked since v0.15.8 although
  `.gitignore` excludes them. Nothing referred to the binary: it leaves with its file. The files of
  `node_modules` stay on disk
- Code which nothing called: the cleanup of the workspaces which were not accessed for a while, the third
  constructor of the MCP server and the second registration of the route of the MCP bridge. A workspace stays
  registered until it is unregistered or the server ends, as the pages tell
- The second path of the search in natural language, which no server ever entered, and the automatic state
  manager it existed for. The path read a query as an action and carried it out, create, update, complete or
  delete, and looked at nothing of the text of a search: a query for `remove the last task` would have removed
  a task through `gorev_search`, which asks for no confirmation. The manager held state transitions and
  inactivity timers which nothing ran. The search in natural language keeps its one path: its own phrases,
  then the words of the query in the titles and the descriptions
- `VeriYonetici.GorevOlustur`, which made a task without a template and which only the removed path of
  the natural language search called

### Fixed

- `install.ps1`, which had not run on Windows since it was written. Run as the README tells a user to run it, a
  failed install ended the shell of the user with `exit`: it ends with an error. It set `ErrorActionPreference`
  and left its variables in the session: it runs in a scope of its own. The download took 30 seconds for the 18
  MB of the Windows binary, for the progress bar of Windows PowerShell: there is none. And it wrote the download
  over the installed binary as it came, where Windows PowerShell ends a download the server closed early without
  an error: the binary lands in a file of its own and answers `version` before it replaces the installed one.
  In PowerShell 7 a download which failed left a part of the file in the install directory: none is left now
- Nine pages which state their version were read against the code and state v0.18.1. The integration examples
  called `/api/gorevler` with the field `durum` and gave `degerler` to a template: the routes are under
  `/api/v1` and take `status` and `values`. Half the page of the daemon architecture told of a proxy inside
  the daemon and of classes which the code does not have, and the ten sequence diagrams were drawn again after
  the flow of today. The page of the NLP processor gave latencies, a coverage of 95% and a test suite which do
  not exist; the testing strategy promised a coverage of 90% where the server is at 70.7% and named workflows
  and tests which are not there. The library of the DRY patterns called its helpers without the language of
  the request, which each of them takes first. The guide of the Web UI and the README of `gorev-web` told of
  routes under `/api`, of the templates `test` and `doc`, of a `VITE_API_URL` which nothing reads, of files
  which are not there and of a build which copies `dist/` by hand, and gave browser versions which nothing in
  the repository determines. The page of the Markdown linting showed a workflow of its own in place of
  `docs-quality.yml` and left four rules out of its table
- Six pages which describe the work of an older release say so at their top, in a note; five of the notes name
  the page of today. They are the record of the multi-workspace work of v0.16.0, the report of a documentation
  update made for v0.11.1, the guide of the DRY patterns, the migration guide to v0.17.0, the record of the
  first phase of the i18n work and the record of the template wizard of v0.6.14. Nothing told a reader that a
  page is kept as a record
- `CLAUDE.md`, the testing strategy and the testing guide said that CI runs the race detector for 30 minutes:
  it runs it for 60. The comment of `TemplateAlias` in the fixtures of the tests names the nine templates which
  exist, and the snippet of the testing strategy which quotes it follows
- The README of the website calls its `2.0 (Redesigned)` a release, where its line said a version of Gorev
- `gorev daemon-status` no longer removes the lock file of a process which runs and answers nothing. It took
  the file of a daemon which was hung, or busy for more than two seconds, and with it the way to find the
  daemon and to stop it. The file is kept, and the reason names the process. A start replaces it only where
  nothing listens at its address, which heals the lock of a daemon which crashed and whose PID another process
  has since. Where something takes connections there without answering, the start is refused with the reason,
  and `gorev daemon --detach` and the local mode of `gorev mcp-proxy` answer with it at once
- A lock file is the lock of a running daemon only when what answers at its address names the process of the
  lock, or no process as a daemon of an older version does. Whatever answered counted: after a daemon crashed
  and its PID was given to another process, a daemon started under another home directory passed for the
  daemon of the lock, and `gorev daemon-status` reported it with the PID of that other process. Such a lock
  file is removed by `gorev daemon-status` and gives way to the next start
- A daemon which ends removes only the lock file it wrote. It removed whatever file it found there: the lock
  of a daemon which took over while it ran, and a file it could not read, whose writer is not known. Such a
  file stays, and the daemon logs the error of the read
- `CLAUDE.md` said that the production build goes to `gorev-mcpserver/binaries/web-ui/`: the configuration of
  Vite writes it to `gorev-mcpserver/cmd/gorev/web/dist/`, which the binary embeds
- A look at a lock file reaches the daemon it names directly. The request went through a proxy which the
  environment names and followed redirects. Where `GOREV_API_HOST` names an address other than the loopback, a
  proxy which refused the connection passed for an address where nothing listens, and the lock file of a daemon
  which was hung gave way to the next start; one which answered passed for a daemon which may be hung, and a
  daemon behind a redirect passed for the daemon of the lock. The health check of the other callers is as it was
- The reason a start is refused is the answer as it is: a daemon runs already, or a process which may be the
  daemon, hung, holds the lock file. The second came wrapped in two steps which did not fail,
  `failed to create the lock file: failed to write the lock file:`, and the first was unwrapped in a special
  case of the command
- A daemon answers a request of the REST API which names no workspace with `400`, and one which names a
  workspace which is not registered with `404`, in the language of the request. Every handler of a daemon took a
  manager which was not there, and the request ended in a 500. The MCP bridge ran the tool on handlers made for
  no workspace, with the same end. A server started in the directory of a workspace answers for it as before.
  The middleware of the workspace writes nothing to the log now: it wrote three lines for every request of
  the API
- A workspace of the centralized mode leaves the shared database open when it is unregistered. Each of them
  closed it, so the first to go took the database of every other with it, and each failed from then on with
  `sql: database is closed`
- `initialize` names the version of the build, on the bridge and on the server of stdio. The bridge answered
  0.16.1 and the server of stdio 1.0.0, whatever the build was
- A file watcher takes an instance of `inotify` when its first path is watched. Every registered workspace made
  a watcher, and each took an instance when it was made: a user may hold 128, and the workspace after those
  found no file watcher
- The pages say which values of a template give the task its own fields: `priority`, `due_date`, `tags` and
  `project_id`, whether or not the template has fields of those names. The template guide said it of `due_date`
  alone, and the three documents of the tools said it of none
- The usage of `gorev template list` names its argument `[category]`, the one placeholder written in Turkish,
  and `gorev template show` says that it takes the alias of a template too: `<template-id-or-alias>`
- `gorev mcp call` gives every value the type which the schema of the tool declares for its name. It guessed
  the type from the text: a query for `404` reached `gorev_search` as a number, and the tool answered that the
  query was missing. An object or an array is JSON of that kind, a boolean is `true` or `false`, a number is
  written as JSON writes it, and a text stays as it is written. An argument which is not `name=value`, a tool
  which is not registered and a value of another type are refused by name before anything is opened: the
  argument was ignored in silence, and a tool which is not registered was answered only after the database
  was opened, and so made
- A tool builds its whole answer in the language of the call. 121 messages of the handlers were read from the
  process at each message, while the rest of the answer took the language once: a daemon which changed its
  language while an answer was built could answer in two languages. Nine or ten of ten tools answered in two
  languages before the change
- A command which ran is reported once, without the usage. Every failure of the command line was printed
  twice, by cobra and by the process, and the usage followed the failure of a command which had run. A command
  line which is not well formed is reported by cobra with its usage, as before
- The local mode names what the daemon printed when it refused to start, as the docker mode names the output
  of a compose which fails. It threw the output away and answered `exit status 1` with the hint to install
  gorev. The hint is for a binary which is not there now
- `~` in the path of an export or of an import is the home directory of the process, as the rest of the
  server reads it. It was read from the entry of the user: with a `HOME` of its own, as a service or a
  container sets, an export to `~/backup.json` went to another directory, and where the user has no entry it
  failed to say which directory `~` is
- `gorev mcp call`, `list-tasks`, `task-detail` and `projects` make no database when they find none. They left
  an empty `gorev.db` in the directory, and answered from it with no template and no project. Without a
  database they say so, and that `gorev init` makes one
- On Windows the lock file of a running daemon was read as stale, and `gorev daemon-stop` failed: a process
  was asked for with a signal, which Windows does not give. A process is asked whether it has ended there now,
  and a connection which is refused is known there. `gorev daemon-stop` kills the daemon at once on Windows,
  since no signal reaches it, and leaves the lock for the next look to find stale. Nothing of this ran on
  Windows: the module and its tests are built for it
- A key of an AI provider which an older version wrote in clear is sealed when its database is opened, and no
  longer at the first read of its record. A record whose key cannot be sealed keeps it, and is named in the log
  once: it was named at every read
- The 91 links of the three pages under `docs/legacy/tr` lead to the pages which hold their content today.
  `scripts/check-links.sh` says that it counts the external links and does not check them, takes a directory
  for a target and reads the link of a badge. It goes on past a broken link, and it runs in
  `scripts/validate-docs.sh` and as a step of the documentation workflow: a link between the pages which leads
  nowhere fails the check now
- The docker mode of the extension runs the compose file of `gorev.dockerComposeFile`. It read
  `gorev.serverPath` for the file, the path of the binary of the local mode, and fell back to
  `./docker-compose.yml`
- The form of a task in the Web UI gives the description of a template its four rows. It knew the field by its
  Turkish name, `aciklama`, and the fields of the templates are named in English
- A query in natural language is answered as its phrase asks, and the same way at every run. `yüksek öncelik`
  gave the pending tasks, of any priority: it gives the tasks of high priority. `tamamlanmamış` gave the pending
  tasks alone: it gives the tasks which are not completed, pending or in progress. `blokaj` gave no task and no
  error when the data layer failed: it gives the error. Where a query held two of its phrases, the one answered
  was chosen in the order of a map, which changes at every run: the one which the query names first answers
- The action a query names is read from one table, by the phrase the query names first, as a word of its own.
  The single words were tried in the order of a map, and a phrase of several words named an action only when a
  list apart held it, wherever it stood in the query: `revize et`, `iptal et`, `look for` and `how is` name one
  now. A word inside a longer one named an action, as `ekle` did in `bekleyen`, and so did the key of a
  `key:value` form: neither does now
- Of two time words in one query for the advanced search, the time was chosen in the order of a map, which
  changes at every run: the one which the query names first names the time
- A path which a task watched before and which nothing can watch any more, as one whose directory is gone,
  was listed among the paths of the task although the file system did not watch it: it is not listed now

### Tests

- A test reads the two release workflows and fails when a job which publishes depends on no job which validates
  the registry entry
- A test reads the files which hold the version and which nothing read: the manifests of the Web UI and of the
  extension, the two lock files, the literal of the command line, the user agent of the AI providers and the
  install scripts
- `install.ps1` is tried on a Windows runner, in Windows PowerShell 5.1 and in PowerShell 7: the binary it
  installs names the latest release, and a failed install leaves the shell and the install directory as they
  were. A VERSION which no release has and a download which the server closes before its end are tried
- A test runs the version check of the repository on a tree of its own, with a holder changed, emptied or removed
- `TestTheVersionBannersNameTheNewestVersion` reads every page in Markdown which states a version and fails
  naming each page which does not state the newest release, the pages of history excepted. The test named
  sixteen pages on the day it was written
- `TestThePagesOfHistorySaySoAtTheirTop` reads the pages which the tests leave out as history and fails naming
  one which does not say so at its top; the test of the commands checked it as it went
- The tests which read the pages share their readers, in the package `internal/testing`, in place of a copy in
  each package: one splitter of Markdown serves the tests of the commands, of the banners and of the tools,
  one reader of the banner serves the tests of the banners and of the homepages, and one runner of
  `scripts/release-notes.sh` reads the newest release for every package. The tests of the commands no longer
  walk the instance of VS Code which the tests of the extension download
- `TestTheRepositoryTracksNoExecutable` reads the first bytes of every file which git tracks and fails on an
  executable, ELF, Mach-O or PE. It named the binary of v0.15.5 before it left
- The look at a lock file, which every reader of it goes by, is pinned in its eight cases, and a daemon which
  runs in the test process is ended with the signal of `gorev daemon-stop` after another lock file was put in
  the place of its own
- The look at a lock file is tried with a proxy of the environment set and a redirect to another daemon: it
  asked the proxy and followed the redirect before. A request whose connection is ended without an answer, and
  one where the client gives up, say that the connection was not refused
- The client of `gorev mcp-proxy` in the local mode is tried to answer with the reason in both languages, after
  one request to the daemon, and to run no binary
- A test of a detached start gives it a script in place of the binary it forks, and ends with the assertion
  that nothing was forked: without it, a failing check forked the test binary as a daemon, with the whole test
  suite in it
- The release of a lock file leaves one which is no lock file and one which cannot be read, with the error of
  the read, and both refusals of a claim are the answer of the claim as they are, in the package and at the
  command
- A test changes the language of the process without pause while ten tools answer, and wants every line of an
  answer in one language
- A test vets the module and its tests for Windows. The tests of the command line did not compile there: one
  sent a signal with `syscall.Kill`. A test of the Windows files stops a daemon there; it was compiled and ran
  nowhere
- A test opens a database which an older version left with two keys in clear and reads both sealed, and another
  reads that a record whose key cannot be sealed is named in the log once
- A test of the Web UI reads the rows which the form of a task gives to the description of a template and to
  its title
- The health check is asked of the route of the server: a stand-in application with a health route of its own
  was asked before
- A test pins that a query in natural language changes no task: six queries which read as an action make,
  change and remove none
- Tests pin that a phrase of a query in natural language is answered as it asks, at every run, and that the
  action of a query is the one it names first, as a word of its own

## [v0.18.1] - 2026-12-25

The REST API listens on `127.0.0.1` from this version on: a program on another machine reaches it only
when `GOREV_API_HOST` names another address. The key of an AI provider is sealed before it is stored, with
a key file next to the lock file of the daemon: a workspace database which is copied alone gives no usable
key, so the provider is configured again there.

### Changed

- `npm-publish.yml` publishes through trusted publishing: npm exchanges the OIDC token of the job
  for a short-lived token, so the workflow reads no npm token. The settings of the package on npm
  name the repository and the workflow as its trusted publisher, with "Allow npm publish" on:
  without that switch the publication fails with `E403`. The publication and the registry job run
  on Node 24, as trusted publishing needs its npm, 11.5.1 or later, and a manual run checks it. The
  secret `NPM_TOKEN` and its token, which bypassed the two-factor authentication of the account,
  are no longer needed: revoke the token and delete the secret once a tag has published through the
  trusted publisher
- The manifest of the VS Code extension names the keys of its language files. The Turkish text of 44 command titles
  and 26 setting descriptions existed and never showed, because the manifest held the English text itself; two titles
  were Turkish in the English manifest, and five keys named settings which do not exist. The description of the
  Marketplace counts 27 tools, not 48. The package of the extension leaves the folder of the Playwright runs out
- Both readmes and the page of the npm package present v0.18.0: the AI integration, the 27 tools and the nine
  templates of two languages. Three of them sent the user to `gorev task create` or `gorev project list`, and no page
  links to Discussions or to the wiki, which hold nothing
- The page of the npm package names v0.18.1 and `GOREV_API_HOST`, the variable which opens the REST API to
  another machine. npm shows the README of the newest published version only, and the README of v0.18.0 was
  renewed after that version was published: the page said "What's New in v0.16.3" until this version
- Both pages of the VS Code extension present the extension of v0.18.0. They showed twenty commands and seven settings
  which its manifest does not have; every command and every setting is read from the manifest and from its language
  files
- The website shows the commands of v0.18.0 in its terminal, and its cards name the AI integration, the two languages
  and the extension, the Web UI and the REST API
- `server.json` names `GOREV_DB_PATH`, which the server reads, in place of `GOREV_DATA_DIR`, which nothing reads.
  Its description names the 27 tools, the two languages, the Web UI and the REST API within the 100 characters
  the registry takes: a longer one, written with the pages of v0.18.0, was refused at the publication of this
  version
- The guide of the template system describes the nine templates of today, their fields and their commands; it listed a
  `test` and a `doc` template and the field names of an older version. It names the five defaults and options which
  the Turkish templates translate, where it said that both versions were the same. One line of the guide of multiple
  workspaces names `gorev mcp list-tasks`, in place of a command which never existed
- The guide of the installation starts the server with `serve`: its MCP configurations ran the binary without
  arguments, which prints the help and exits. It names `GOREV_DB_PATH` and the other variables the server reads, in
  place of `GOREV_DATA_DIR` and `GOREV_LOG_LEVEL`, which it does not read, and it promises neither a `gorev update`
  command nor packages for Homebrew, Scoop, apt and AUR, nor a Docker image which no workflow publishes
- The checks run on every pull request and on every push to `main`, whatever the change: the tests of the
  server read the pages of the repository, and the checks of the documents read every Markdown file, while
  the two workflows ran only on a change under the folders they named. A third workflow compiles, lints and
  tests the VS Code extension, which no workflow did: its 732 tests ran only by hand
- One `Dockerfile`, at the root of the repository, builds the image: it compiles the Web UI and the server, and the
  binary comes from `scripts/build-binary.sh` as in a release, with the version of the Makefile and the time of the
  build. The `docker-compose.yml` next to it runs the image, and `make docker-build` at the root builds it ahead of a
  start. The Dockerfile of the server and the two files of the release set under `docker/` are gone: they set
  `GOREV_DATA_DIR`, which the server never reads. No registry holds an image; it is built from a clone. The compose
  file publishes the port on the host only, since the REST API has no login; `5082:5082` publishes it on every
  interface
- A Docker Guide takes the place of the Docker passages of the installation guide, of the MCP configuration and of the
  guide of the Web UI: the steps, the settings of the compose file, the configuration of an assistant on the host, the
  backup and the restore, each checked against a container built from the `Dockerfile`
- The guide of the quick start, the guide of multiple workspaces, the guide of troubleshooting and the examples of the
  quick start describe the binary of v0.18.0, with the answers it gives. They sent the user to commands which do not
  exist, as `gorev project create`, `gorev task create` and `gorev export`, to flags it refuses, as
  `gorev init --force` and `gorev serve --test`, and to variables it does not read
- The guide of development, the guide of the migration to v0.17, the reference of the REST API, the guide of the MCP
  configuration and seven pages of development and of use name the commands and the flags the binary has, in place of
  `gorev migrate`, `gorev serve --stdio` and the tool `gorev_set_active`, and build the whole package in place of its
  first file. The reference of the REST API said that the port comes from its flags only: `GOREV_API_PORT` sets it
  when the flag is left out. Both readmes call the architecture v2 a design, and the Turkish readme no longer tells
  the user to set `GOREV_ROOT` after an error which the variable does not cure
- Six pages which show the commands of an older version or of a design on purpose say so at their top: the guide of
  the migration from v0.15 to v0.16, the two documents of the architecture v2, a record of the refactor of the English
  field names and two records of fixes of the extension
- The guide of the quick start shows one block of configuration for every assistant. The table of the environment
  variables is in the reference of the REST API, in both languages, with the names the server does not read; the order
  in which the database is looked for is in the guide of multiple workspaces; the other pages link to them
- The page of the system architecture describes v0.18.0. It described v0.11.1: the packages and the tree of an older
  layout, the schema with the names of its columns before migration 11, a request which goes through a tool the server
  does not register, and plans in place of what the code does. It is written again from the code: the components and
  the way of a request through `gorev serve`, the daemon, the proxy, the REST API and the WebSocket, the layers and
  the rule of a change of status, the storage and the migrations, the build, the configuration, the health endpoints,
  the languages, the AI integration and the file watcher
- The usage guide describes the daily use of v0.18.0 in Turkish. It was written for v0.11.1, with three statuses and
  tasks named by a number. It knew three commands, `gorev serve`, `gorev version` and `gorev template`, and backed a
  database up from `~/.gorev/data/`, which nothing reads: it had no word on the tools of an assistant, on the daemon,
  on the Web UI or on the extension. Its answers are the ones the binary gives: the concepts and the nine templates,
  the command line, the work with an assistant through the 27 tools, the Web UI and the extension, a sprint, a bug and
  a day seen from the tasks, the export and the import, and the errors of every day
- The contributor guide describes v0.18.0: the setup, the packages, the standards, and how to add an MCP tool, a REST
  route, a command, a migration and a test, each naming the functions, the keys and the tests of the code. The root
  and `docs/development/contributing.md` held two copies of one guide, written for an earlier layout of the code, with
  examples through `veriYonetici.GorevOlustur` and the fields `gorev.Baslik` and `gorev.Aciklama`. The page under
  `docs/development` keeps its address for the old links and points to the guide at the root, in place of the second
  copy
- `GOREV_API_HOST` names the address of the REST API everywhere: the address the server listens on, and the one the
  lock file, `gorev mcp-proxy` and `gorev daemon-status` use for a daemon on this machine. It named the host where
  `gorev mcp-proxy` looks for a remote daemon. The automatic mode of the proxy goes to the remote mode only when the
  variable names another machine: `127.0.0.1` and `0.0.0.0` made it choose remote, which starts nothing when no daemon
  answers. A daemon which was told to listen on another address is found by `gorev daemon --detach`, which waited for
  it on `localhost` and reported that it did not start. The log of the daemon names the Web UI, the API and the
  WebSocket at that address. The remote mode of the guide of the MCP configuration starts the daemon with the variable
  and reaches a daemon on the loopback interface of another machine through an SSH tunnel

### Removed

- `gorev-mcpserver/gorev-linux`, a binary of 24 MB which the repository tracked since v0.16.3. Nothing refers to it,
  and the releases ship `gorev-linux-amd64` and `gorev-linux-arm64`. `.gitignore` ignores the binaries a cross build
  leaves next to the module

### Fixed

- The health check of the compose file asks `127.0.0.1`: the server listens on IPv4 only and, in the image,
  `localhost` resolves to `::1` first, so the check failed while the server ran
- The install scripts install the latest release, on Linux and macOS for ARM64 too. They installed v0.15.4, refused
  ARM machines, and put a wrapper, a copy of the migration files and `GOREV_ROOT` around the binary, which needs
  neither: it embeds the migrations
- The examples of `gorev --help` sent the user to `gorev task quick`, and every template to `gorev task create`:
  neither command ever existed. Both name `gorev mcp create-task`, and its example in the help is complete, with a
  value for every field its template requires. The hint of a daemon which could not start told the user to run
  `npm install -g gorev`, which is not this package; it names the binary and `GOREV_SERVER_PATH`. A test reads the
  bundles and the pages of the repository: a command which a text names, or which a page shows in code, is a command
  of the binary
- One daemon runs under a home directory. A second `gorev daemon` took the lock file of the daemon which runs and,
  failing to take the port, removed it on its way out: `gorev daemon-status` then said that no daemon runs while one
  does, and `gorev daemon-stop` could not stop it. The claim is exclusive now and leaves the lock file of a daemon
  which runs as it is; `gorev daemon --detach` names that daemon, with its PID and its URL, and starts nothing. One
  rule says whether a lock file names a daemon which runs (its process is there, and it answers or was written less
  than ten seconds ago): a daemon which is still starting keeps its lock file, where `gorev daemon-status` removed it
  before, and the client of `gorev mcp-proxy` waits for it in place of starting a second one. The daemon a detached
  start reports is the one the lock file names, which is the daemon that answers: the process the command forked was
  reported, with its PID, after it had ended
- The server opens every workspace database with the migrations the binary carries, wherever it runs. The daemon of
  v0.18.0, started outside a source tree, found none to run: it logged `Found 0 migration files` and opened a database
  with no table, and a tool then answered `no such table: gorevler`. A directory which holds no migration is refused
  now, so that no database is opened without its tables in silence. A database which v0.18.0 left empty gets its
  tables and its templates the first time the daemon opens it
- The REST bridge built new MCP handlers for every request, with a file watcher and an AI context manager in each, and
  closed none. A daemon which served its clients through the bridge gathered a goroutine and a watcher of the file
  system per request, and after `gorev_file_watch_remove` the watcher of the request which had added the path still
  saw the file change and started the task. Each registered workspace has one set of handlers from its registration to
  its end, closed with it, and when the server shuts down, with the database of its workspace; a request which names
  no registered workspace runs on one set of handlers, closed with the server
- The switcher of the language in the Web UI sent its request to `http://localhost:5082`, an address fixed in the
  page, whatever the address and the port of the server which served it. On another port the request failed, and a
  page opened on another machine asked the machine of the browser for a server. The request goes to the server of the
  page
- The description of `gorev_guncelle` offered three of the four statuses: `iptal` was left out, and so was the
  priority the tool changes. `gorev_bagimlilik_ekle` named two of its four connection types and not the default one
- A field of a template which is not required and has no default took no value when the caller left it out, so its
  placeholder stayed in the title and the description of the task: a bug made from the `bug` template with its
  required fields alone carried `{{attachments}}` and `{{solution}}`. Such a field takes an empty value
- `gorev_listele` showed nothing of a subtask which a filter kept when the filter kept none of its parents: under the
  quick filter `urgent`, a subtask due this week under a parent without a due date was missing from the answer, which
  said `Tasks (0)`. The answer carries such a subtask under its parent, and that one under its own, up to a root task,
  after the tasks which are kept; the parent tells of the tasks it waits for as a task which is kept does. The same
  holds for `overdue`, for a status and for a tag
- A daemon which claimed the lock file made it first and wrote it after, so a process which read the file in between,
  a daemon starting at the same moment or `gorev daemon-status`, found a file which was no lock file. The lock file
  appears whole or not at all
- `gorev daemon-stop` sent SIGTERM to whatever process the lock file named. The lock file of a daemon which crashed
  stays until the next start, and the PID it names may have been given to another process since. The health check of
  the server names its process, and the command signals the process of the lock only when the daemon answers at the
  address of the lock with that PID, or as one of an older version, which names none, or when the lock was written
  less than ten seconds ago. A lock which names a process that is gone is reported as stale; one which names a process
  that answers nothing is left as it is, and the message says so

### Security

- The REST API listens on the loopback interface, `127.0.0.1`, unless `GOREV_API_HOST` names another address. It
  listened on every interface and it has no login: whoever reached the port could read and change the tasks, and
  `gorev_export` wrote a file wherever the user of the daemon could. `0.0.0.0` and `::` listen on every interface, as
  before. The image of Docker sets the variable to `0.0.0.0`, so that a port published on the host reaches the server
  in the container, and the compose file goes on publishing the port on the host only
- The key of an AI provider is sealed before it is stored. `gorev_ai` with its action `configure` wrote the key into
  the column `api_key_encrypted` of the workspace database as the tool was given it, and that database sits in the
  folder of a project, where it is copied and committed. The key is sealed with AES-256-GCM. The key which seals it is
  32 random bytes in `~/.gorev-daemon/ai.key`, a file which only its owner reads, outside the database: a database
  which is copied alone gives no key away. `GOREV_SECRET_KEY_FILE` names another file; the image of Docker names one
  in its volume, where the key outlives the container. A record which an older version wrote with its key in clear is
  sealed the first time it is read. An action which needs a key that cannot be opened, on another machine or for
  another user, names the file and says to configure the provider again, and `gorev_ai` with its action `status` says
  so in a line of its own

### Tests

- The pages of the project are read against the code: the npm page names the tools the registry registers, the pages
  of the extension show the commands, their groups and the settings of the manifest with the texts of their language,
  and the guide of the template system shows the fields, the defaults and the options of the built-in templates, in
  both languages. The pages were false for two versions and nothing noticed
- The homepages name the newest version of the changelog: the banner of each readme and the news of the npm page.
  The npm page also names the defaults of the server in its table of variables: the language, the port of the REST
  API and its address
- A test reads the description of `server.json` against the 100 characters of the registry
- A test reads every page of the repository, in place of a list of nineteen: a command which a page shows in code is a
  command of the binary, with its subcommands and its flags, and a tool named after `gorev mcp call` is one the server
  registers. A page which shows the commands of an older version on purpose is named apart and has to say so at its
  top
- A test opens a workspace and the database of the centralized mode from outside a source tree, and one refuses a
  directory without migrations. The claim of the lock file is tried against a daemon which runs, one which is gone and
  one which is still writing its lock file
- A test reads the description of every tool against the enums of its schema, in both languages, so that a description
  which names one value of an enum names them all, and another makes a task from the `bug` template through the tool
  with its required fields alone and checks that it holds no placeholder. The tests of the fixes above failed before
  them: the database is read for the key of a provider in clear, a file whose path was removed through the bridge is
  changed, `gorev daemon-stop` is tried against a plain process, a reader looks at the lock file while it is claimed,
  and the end-to-end suite of the Web UI opens the page under the other name of the loopback interface and asks which
  server the switcher of the language calls

## [v0.18.0] - 2026-12-20

A client which upgrades from v0.16.3 reads the section of v0.17.0 too: the tools of the MCP
server it calls are not all there anymore.

### Added

- `gorev_ai` has an eighth action, `status`: it says whether the project has an AI configuration and
  names its provider and its model. The key is never shown and no provider is called, so the action
  works offline
- The AI status bar of the VS Code extension asks the server for the configuration of the active
  project when the extension activates and whenever the active project changes, and shows the provider
  and the model the server stores. It showed only what its own panel had configured in the session
- Two tests keep the message bundles honest: no object of a locale file may list a key twice, and
  every command of the `gorev` binary describes itself in both languages
- A test reads the three tool documents, the reference, the user guide and the Turkish reference, and
  compares their tools, parameter names and allowed values with the registry of the MCP tools
- A task is named by its full ID or by the start of its ID: the first 8 or more characters of
  it when exactly one task has them, in every tool and every route which takes the ID of a
  task. A start which more than one task has is refused, naming them; one which no task has is
  a task that is not found. What a tool writes and answers names the task by its full ID
- The changelog of the VS Code extension has an entry for 0.18.0: it stopped at 0.16.1, and the
  extension was not published in between

- **AI Multi-Provider Integration**: Complete AI-powered task management with OpenRouter and Anannas support
  - **Unified AI Tool**: Single `gorev_ai` tool with 7 actions (configure|chat|suggest|analyze|decompose|search|estimate)
  - **Centralized Prompt Management**: `internal/ai/prompts.go` - Single source for all AI prompts with i18n support
  - **Project Analytics**: AI-powered critical path analysis, risk assessment, bottleneck detection
  - **Task Decomposition**: Break complex tasks into hierarchical subtasks with dependencies
  - **Search over tasks**: the `search` action runs the full-text search of `gorev_search` and adds
    the description of every result when a provider is configured; it is no embedding search
  - **Time Estimation**: AI-powered duration prediction with confidence scoring
  - **Natural Language Chat**: Interactive AI chat with full task context
  - **Smart Suggestions**: AI-powered task suggestions based on context

- **Database Schema: AI Configuration** (migration 000014): AI provider settings per project
  - `ai_providers` table: Project-level AI configuration (provider, api_key, model, temperature, max_tokens)
  - `ai_models` table: Cached model catalogs (provider, model_id, context_window, pricing)
  - `ai_operations` table: Cost tracking and audit log (tokens, costs, duration, success/failure)
  - `ai_prompt_templates` table: Prompt template system (operation, language_code, templates)

- **AI Provider Abstraction**: DRY-compliant provider architecture
  - `internal/ai/providers/provider.go`: Base provider interface and implementation
  - `internal/ai/providers/registry.go`: Thread-safe provider registry
  - `internal/ai/providers/openrouter.go`: OpenRouter provider implementation
  - `internal/ai/providers/anannas.go`: Anannas provider implementation
  - `internal/ai/http_client.go`: Shared OpenAI-compatible HTTP client

- **Comprehensive AI Testing**: Full test coverage with graceful degradation scenarios
  - `internal/ai/service_test.go`: 13 test functions covering enabled/disabled/failing AI scenarios
  - Mock provider with configurable delays and failures
  - Timeout and concurrent access testing
  - i18n prompt management testing

- **VS Code Extension: AI Integration** (Phase 4 Complete)
  - **AI Panel Webview**: Full-featured AI chat and configuration UI (`gorev-vscode/src/panels/aiPanel.ts`)
    - 6 tabs: Chat, Analyze, Decompose, Estimate, Search, Configure
    - CSP-compliant HTML with VS Code theming
    - Real-time AI responses and streaming support
    - Type-safe TypeScript interfaces (zero `any` types)
  - **AI Status Bar Indicator**: Shows AI configuration status (`gorev-vscode/src/statusbar/aiStatusBar.ts`)
    - Displays "AI not configured" or provider info (e.g., "OR: gpt-4o-mini")
    - Click to open AI panel or configure
    - Automatic status updates on project changes
  - **AI API Endpoints**: 10 new AI methods in `gorev-vscode/src/api/client.ts`
    - `configureAI()`, `getAIConfig()`, `aiChat()`, `aiSuggest()`
    - `aiAnalyze()`, `aiDecompose()`, `aiSearch()`, `aiEstimate()`
    - `testAIConnection()`, `getAIModels()`
  - **AI Commands**: 5 new VS Code commands registered in `extension.ts`
    - `gorev.ai.showPanel` - Open AI panel
    - `gorev.ai.configure` - Open AI configuration
    - `gorev.ai.chat` - Send chat message
    - `gorev.ai.analyzeProject` - Analyze active project
    - `gorev.ai.estimateTask` - Estimate task time

### Changed

- `VeriYonetici.GorevGetir` names a task by the start of its ID itself and reads a task by
  its full ID in one query; the start is looked for in the index of the IDs. The business layer
  and the batch processor read a task through it, in place of a helper which resolved the ID first
- What the caller of the business layer or of the data layer gets wrong is an `InvalidInputError`:
  a status or a priority a task cannot have, a date in another form, a start over a task that is
  not completed, a completion over subtasks, a deletion over subtasks, or a move that would close
  a circle. The REST API answers it with 400, and a tool with its message
- The REST routes wrap the error of what they call, so that the error handler keeps its type
- `IsYonetici.GorevDuzenle` answers the task it edited; a subtask takes the middle priority when
  the call gives none
- The parameter validators of the MCP server answer in the language of the process at the call;
  the handlers no longer refresh a language the validators cached
- `gorev_guncelle` checks a status and a priority with the validators of the schema, and a status
  that is given empty is refused like one outside the enum; it reads the ID of the task alone
- The pages of `proje_gorevleri` are written in one pass, and the counts of the detail of a task
  come from the links it reads once, in place of three count queries and one more read
- One renderer of a template serves the server and the seeder; the actions of the suggestions,
  the icons of the seed report and the validators of the batch processor name what the constants
  hold, in place of their own copies
- A link between two tasks can be made with seven types only: the four the schema of
  `gorev_bagimlilik_ekle` offers (`depends_on`, `related`, `iliskili`, `blocker`) and the three written
  before this rule (`onceki`, `bagimli`, `blocks`). Any other type is the mistake of the caller: the
  tool answers an error, the REST route answers 400, an import leaves the link out and its warning
  names all three reasons a link is left out. A link written before with another type stays as it is
- "Blocks" in the drag and drop of the VS Code extension makes a `depends_on` link. It sent `blocks`,
  a type of an earlier version
- The commands `init`, `serve`, `daemon`, `daemon-stop`, `daemon-status`, `mcp-proxy`,
  `seed-test-data` and `mcp` of the `gorev` binary answer through the message bundles in Turkish and
  English, as the IDE commands do since v0.18.0
- The three tool documents name the parameters the tools take. The reference gave eleven tools the
  parameter names of an older schema (`durum`, `oncelik`, `baslik`, `onay`); the tools take the English
  names of their schema (`status`, `priority`, `title`, `confirm`). The user guide claimed 48 tools
  and described four that are not registered, and the Turkish reference described 24, six of them
  under names that no longer exist
- The readmes count the 27 tools of the server and sort them as the reference does, and six of their
  links lead to files that exist
- Three methods of the task detail panel of the VS Code extension that nothing called are gone
- The links of a task are read with the tasks at their ends in one query, in the detail of a
  task and in the task and the dependencies of the REST API, instead of one query per link
- The handlers read the parameters their schemas declare, and the schemas declare what the
  handlers read. `gorev_listele` reads `sort` and `filter`, which had no effect, and its status
  enum has the fourth status, `iptal`; `change_parent` moves the task under the `parent_id` of
  its schema, where a call that followed the schema moved the task to the root level;
  `create_subtask` declares `priority`, `due_date` and `tags`; `gorev_search` declares the five
  options of its advanced mode; `gorev_duzenle` declares `project_id`; `gorev_suggestions`
  declares `limit` and `types`; the `uninstall` action of `gorev_ide` declares `extension_id`;
  `data` of `gorev_bulk` and `task_id` of `gorev_file_watch_list` are required, as their
  handlers expect
- `IsYonetici.GorevUstDegistir` ran the same check for a circle in the hierarchy that the data
  layer runs before it writes. The check stays where the write is
- The texts of the suggestion engine come from the message bundles, in the language of the
  request
- The commands of the `gorev` binary open the database through one function, and the text of
  the answer of a tool is read through one function
- Eleven keys of the message bundles that no code reads are gone
- `proje_gorevleri` lists the cancelled tasks of a project, last, and counts them
- The three tool documents say that a required field of a template is given even when it has a
  default, and that a field which is not required takes its default when it is left out
- The readmes and CLAUDE.md show `gorev serve --api-port`, which is the flag; `--port` is the
  flag of the daemon
- Six more documents that the readmes present as current guides describe the server of today:
  both API references, the MCP configuration examples, the AI context guide, the search guide
  and the interactive demos. The documentation index lists every reference with its language
- `IsYonetici.GorevOlustur` had no caller left outside the tests, and nothing used the eight
  exports of `internal/config/shared_config.go`. Both are gone: a test which needs a task and
  does not test how one is made from a template stores it through `testinghelpers.StoreTask`
- Migration 000018 drops `gorevler_search`, the table migration 000010 made for a search
  which never ran on it: nothing read or wrote it. The rollback of 000010 drops it too
- `IsYonetici.GorevGuncelle` writes the fields of a change in one update, with the rules of a
  change of status; `GorevDurumGuncelle` goes through it. The REST API sends the fields of its
  request through it
- A tool of the MCP server and a route of the REST API read a task once to change it:
  `IsYonetici.GorevGuncelle` takes the task its caller has read
- One rule decides whether a task may start wherever a status is written, and one function parses
  a date for the fields of a template, for the edit of a task and for a subtask
- Every change of a status goes through one gate in the business layer, the automatic starts among
  them; the second implementation of the update of many tasks, `BatchProcessor.ProcessBatchUpdate`,
  which no tool called, is gone
- The release workflows build the Web UI before the Go binaries, which embed it, so a tag
  no longer fails at the build. The GitHub Release is made by `build-release.yml` only, with
  the five binaries, `checksums.txt` and the notes read from the section of the version in
  this changelog and from the sections of every version after the previous release
  (`scripts/release-notes.sh`); `npm-publish.yml` no longer makes a second release
  with a fixed text. A manual run of either workflow publishes nothing and keeps what it built
  as artifacts. The npm package names its binary as its wrapper looks for it, and a version
  which is on npm already is not published twice
- A tag publishes the npm package and the MCP Registry entry. `npm-publish.yml` checks that
  the Makefile, `package.json`, `server.json` and the newest version of the changelog name
  the version of the tag, instead of rewriting two of them; the rewrite of `package.json`
  failed when the file named the version already. The manifest is validated by a publisher
  taken from one release of the registry, whose signature is verified; the registry job
  waits until npm serves the version and can be repeated. A manual run makes the same
  checks without publishing. `server.json` names the current schema of the registry; the
  publisher warned that the one it named is deprecated
- `npm-publish.yml` keeps the binaries of a failed run, so that its failed jobs can be re-run;
  its cleanup job deleted them even when the tests or either publication had failed
- The Web UI is built by one action for the three workflows which need it, and one script builds a
  binary with its version, its build time and its commit. The npm package is built in one job, which
  cross-compiles its five binaries, instead of five jobs which each built the Web UI
- `server.json` names the npm package 0.18.0, as it names the server; it still said 0.16.3.
  The version check of the documentation workflow reads that number too

- **Enhanced Fallback Strategy**: All AI features gracefully degrade to existing functionality
  - Search: the full-text search in both cases; the description of each result needs a provider
  - Analytics: Unavailable when AI not configured (proper error message)
  - Chat: Returns proper error when AI not configured
  - **Rule 15 Compliance**: Zero degradation of existing functionality


- **One model for the links between tasks**: the source task of a link is done first and the
  target task waits for it. A link of type `related` or `iliskili` only says that two tasks
  have to do with each other and holds nothing back; a link of any other type holds its
  target back until its source is completed. Before, only a link of type `onceki` held a
  task back, so the links the extension made (`bagimli`, `blocks`, `depends_on`) and the
  links the MCP tool made never did. The counts of a task's dependencies, the tasks the REST
  detail of a task says wait for it, and the links `gorev_detay` shows follow the same
  rule, as do the dependency checks of `gorev_bulk` and of the automatic state changes.
  A task cannot wait for itself, and a link that would close a circle, in which no task
  could be started, is refused (`400` from the REST API). A link the workspace holds
  already is not added a second time. An import writes the links of its file through
  the same checks: one that would make a task wait for itself, or for a task that
  waits for it, is left out while the others are written, and the warnings of the
  import name it.
- **`gorev_bagimlilik_ekle` stores what the reference says**: `bagli_gorev_id` is the task
  that is done first and `gorev_id` the task that waits for it. The tool stored them the
  other way round, gave a link the type `blocks` when none was given, a type its own
  listing did not show, and described the waiting task as the source in its schema. The
  type is `depends_on` when it is left out, on this tool and on
  `POST /api/v1/tasks/:id/dependencies` (`onceki` there before; a link of that type keeps
  holding its target back).
- **Upgrade note**: a link made through `gorev_bagimlilik_ekle` before this version was
  stored with the waiting task as its source and holds the other task back now. Such a
  link cannot be told from a link the extension made with the same type, so nothing is
  converted: remove a link that holds the wrong task back and make it again.
- `gorev_ai` is described and answered in the language of the client, like the other
  unified tools: about seventy of its texts were English or Turkish literals.
- The REST bridge of the MCP tools routes only the tools the registry registers:
  `gorev_file_watch` and `gorev_intelligent_create`, which `tools/list` has not offered
  since v0.17.0 and v0.16.0, are gone with the task creator behind the second one. The
  bridge logs through `slog` instead of printing to stderr.
- `proje_aktif_yap` no longer answers: `aktif_proje` with `action: set` took its place in
  v0.16.0. The two guides that still named the old tool name `aktif_proje` now.
- `make lint` also lints the Web UI (`web-lint`), and `make deps` installs its dependencies
  (`web-deps`).
- The Playwright suites run against the real server (`gorev serve`, which serves the Web UI too) and
  register a workspace of their own.
- CI runs `go test` with `-timeout 30m`: `internal/mcp` alone needs up to 15 minutes
  under the race detector, longer than the default timeout.
- `docs/api/rest-api-reference.md` is rewritten from the answers of a running server:
  English field names, both field name conventions, paging, the error shapes, and the
  endpoints that were missing. `cspell.json` learns the Turkish field names of the API.
- `make lint` reports nothing. It reported 673 findings; the output caps of `golangci-lint`
  (50 per linter, 3 per message) showed about 100 of them, and `.golangci.yml` removes the
  caps. Unchecked errors are handled, and code without a caller is gone: `ensureDaemonRunning`,
  `stopDaemon`, `getDaemonStatus`, `Proxy.unregisterClient` and two methods of
  `IntelligentTaskCreator`.
- `make fmt` formats the extension: `gorev-vscode` has prettier and a `format` script, and
  the Makefile no longer prints that the script is not available.
- Code without a caller is gone from the extension: the `GorevTreeProvider` class,
  `databaseCommands.ts`, `testDataSeederWithTemplates.ts`, and the commands `gorev.cancelEdit`
  and `gorev.onTreeItemDoubleClick`, which were registered but declared nowhere.
- The extension has no `test-watch` script any more: it ran the tests once.
- The extension has no disabled lint rule and compiles against the types that axios ships.
  `@types/axios`, the stub of version 0.x, was still a devDependency and shadowed them, and
  ten comments switched `no-explicit-any` off to get through. The performance decorator that
  nothing applied is gone, with its tests.
- More code without a caller is gone from the extension: the connection manager
  (`connectionManager.ts`), which was the last source of lint warnings, 25 types, the
  reporting half of the performance monitor (it collects no metrics any more, it times the
  operations and warns about a slow one), the constants, enum members and helpers nobody
  read, and 22 `export` keywords on what only its own module uses.
- Code without a caller is gone from the server: `filter_profile_manager.go`, which held
  two overlapping families of functions for a table no product code reached, the response
  builder that answered with placeholders, and the list of tools written by hand.
- `docs/api/MCP_TOOLS_REFERENCE.md` describes `gorev_export` and `gorev_import` by the
  schema they register. It listed a markdown format and an inline `data` object that neither
  tool has.
- The language of a context is decided in one place, `i18n.FromContext`: the context, then
  `GOREV_LANG`, then Turkish. The package `internal/context` held a second copy of that
  rule, under another key, and is gone.
- `gorev_import` with `dry_run` lists what the file holds instead of four counts of zero.
- The documentation checks pass in CI: the workflow runs on Node 22 with a lock file at the
  root, the spell check knows Turkish and checks prose only, and the markdown findings and
  the broken links are fixed. `validate-docs.sh` runs past its first check, and the version
  check reads only the manifests.
- The test download of the extension (`.vscode-test/`) is left out of the spell check.
- **`gorev_ide` answers like the other tools**: a missing or unknown `ide_type` is a tool result
  that names the valid values (it was a protocol error), `all` is refused for `uninstall`, a
  failed install, uninstall or update is a tool result instead of an error of the protocol,
  with no IDE on the machine nothing is asked from GitHub, and the status of an IDE without
  the extension names the extension that is missing. Every text follows `GOREV_LANG` and
  `--lang`. On the command line `gorev ide update` for every IDE goes on when one of them
  fails, like `gorev ide install` does, and `gorev ide status` prints what the detector says.
- Code without a caller is gone from the IDE management: `ListInstalledExtensions`,
  `getIDEVersion` and a version field nothing set. The address of the GitHub API is a field of
  the installer, so that its tests run against a local server, and the extension ID and the
  repository are written once.

- The setting `gorev.performance.maxMetricsPerOperation` is gone: nothing read it.
  `gorev.performance.enableMonitoring` is described as what it does, it times the
  operations and warns about a slow one. The extension imports its translations once
  instead of four times in the same function.

### Fixed

- `PUT /api/v1/tasks/:id` wrote a status or a priority a task cannot have, and a subtask created
  through the REST API took an empty priority. Both are refused now
- The AI status bar item of the extension asked the server again at every update while the answer
  of its last question was still on its way
- `gorev ide config set` was described in the help by the message of its result in both languages
  (`✅ <no value> set to: <no value>`): the message is stored under a key of its own
- `gorev seed-test-data` wrote its three links the other way around since the links got one model:
  the completed "Redis cache entegrasyonu" waited for two tasks that had not started, and "Raporlama
  modülü", which waits for a task in progress, could start. The seeder makes its links the way the
  link tool does
- The task detail panel of the VS Code extension says "1 task" for one dependent task and escapes
  its HTML through the one function of the codebase
- The `search` action of `gorev_ai` is a full-text search in every case. Its description, the header
  of its answer and a function of the extension called it a semantic search
- `gorev mcp call` refused a `values` parameter that was no JSON object as "the degerler parameter"
- An answer of the AI provider wrapped in a markdown code block is parsed: one function extracts the
  JSON for the decomposition, the analysis and the estimation (`internal/ai/response_cleaner.go`)
- `gorev mcp create-task` and `gorev mcp list-tasks` could not do what they promised. The first
  passed its values under names no field of a template carries, so every call answered that
  the required fields were missing; the second passed its flags under the names of an older
  schema, so none had an effect. Both call their tool with the names of its schema now, and
  `create-task` takes every other field of a template as `--value name=value`; its `--project`
  flag is gone, the task goes to the active project
- `/api/health` answered `v0.16.1` whatever the build was. It names the version `gorev version`
  prints
- `gorev_listele` answered a status its schema does not offer with an empty list, as if the
  workspace had none, and `create_subtask` stored any text as the priority of the subtask.
  Both refuse a value outside their schema, the way a sort order or a quick filter is refused,
  and nothing is listed or stored
- The queries of the task hierarchy never returned on a circle in the `parent_id` links. The
  tools refuse to write one, but a file imported with its IDs kept can; the detail, the
  hierarchy and every move of such a task hung from then on. The queries stop once no new row
  is found
- `gorev_suggestions` counted the days to a due date in fractions of 24 hours: a task due today
  was reported "0 days overdue" from midnight on, and a task due in three days was a deadline
  risk only in the later hours of the day. The suggestions count whole days by date, the way
  the task list does
- A command of `gorev mcp` answered an error of its tool with the exit code 0. It exits with 1
  and prints the message of the tool; `mcp call --json` still prints the whole answer
- `GOREV_API_PORT` was overridden by the default of the flag and mattered for the proxy in the
  remote mode only. It names the port of `serve` and of `daemon` now, unless a flag does
- No answer carries the text of the database any more. A tool which could not find a task
  answered `task not found: sql: no rows in result set`, and the hierarchy of a task the bare
  text. Every tool and every route answers `task not found: <ID as given>`; a REST route
  answers 404 for it, 400 for a start two tasks share and 500 when the lookup fails for
  another reason. The subtasks and the dependencies of a task that is not there were an empty
  list, a move under a parent that is not there a 500, and the file watch tools worked on a
  task that is not there
- `gorev_sil` asked for `'onay'`, a parameter no schema declares, when the confirmation was
  missing. The message names `confirm`
- A task created from a template could change from one call to the next: the values replaced
  the placeholders of the title and of the description one field after the other, in the order
  of a map, so a value which holds the placeholder of another field was expanded in one run
  and written as it is in the next. The values go in place in one pass
- `gorev_context` with `action=summary` never listed a blocker, and the query of the AI
  context for blocked tasks answered none: both read a count of the links which the query of
  the tasks leaves at zero. A task which a link that is not completed holds back is a blocker
- `proje_gorevleri` wrote `(61-60 / 60)` for a page beyond the last task, listed every
  completed task on a page that ended before the completed ones whatever the limit, repeated
  the tasks of its second group on a page that started in it, and left the cancelled tasks
  out. The pages hold each task of the project once, in the order `devam_ediyor`, `beklemede`,
  `tamamlandi`, `iptal`, and a page beyond the last answers as `gorev_listele` does
- The action a suggestion of `gorev_suggestions` tells the assistant to take named the
  parameters of an older schema, `durum` and `kategori`, which the tools do not read. It
  names `id`, `status` and `category`
- `gorev_detay` wrote a task which the task waits for as a list item inside a list item
  (`- ⏳ - Title`). It is one line, `- ⏳ Title (`status`)`, with the status of the task
- A database which lost the records of its migrations could not open again: the repair of
  the migration state knew the migrations up to 10 only, and named tables for 1 and 8 which
  they never made. The repair knows every migration which cannot run twice by what it left
  behind, a table, an index or a column. A test opens a database again at every version a
  database can be at
- A migration ran statement by statement, and its record was written after it. A migration
  which failed halfway, or whose process ended before its record was written, left the
  database between two versions, where the next start failed on what its first statements
  had made. A migration and its record are written in one transaction
- `PUT /api/v1/tasks/:id` wrote a status without the rules of a change of status, and
  `DELETE /api/v1/tasks/:id` deleted a task under its subtasks: a subtask kept the ID of a
  parent which was gone, and no list showed it any more. Both routes go through the business
  layer now, as a tool of the MCP server does, and answer 400 with nothing written. Migration
  000019 makes the subtasks which were lost that way root tasks of their project again
- `gorev_detay` and `gorev_context` with `set_active` moved a pending task to `devam_ediyor`
  even while it waited for a task that is not completed, a move `gorev_guncelle` refuses. The
  rule of a change of status is read in one function now, by every writer of a status
- `POST /api/v1/tasks/from-template` made a task from a required field which was blank and
  from a select value outside the options of its field, stored any text as the priority of
  the task, and left the due date out when its date was in another form. The rules of the
  fields of a template are the rules of the data layer now, `VeriYonetici.TemplatedenGorevOlustur`,
  which `templateden_gorev_olustur` goes through too; a value which breaks one is the
  mistake of the caller, answered with 400 and stored nowhere
- `gorev_context` with `action=summary` always counted zero created and zero completed tasks:
  no tool recorded that it created, edited or completed one. `templateden_gorev_olustur`,
  `gorev_hierarchy` with `create_subtask`, `gorev_duzenle` and `gorev_guncelle` record it now,
  and the operations of `gorev_bulk` count too. `gorev_guncelle` writes a status and a
  priority in one update
- A task card of the Web UI said nothing when the server refused to delete a task under its
  subtasks or to change its status. It shows the message of the server now, and a test of the
  Playwright suite pins it
- The Web UI says what the server refused for every change, the creation of a task included. Only
  a task card did, so a task which was not created from a template vanished without a word
- `gorev_context`: the summary counts a task moved under another one as updated, and an update of
  `gorev_bulk` which completes the tasks as completed. Neither counted as it should
- `gorev_bulk` (`update`), the file watcher and a query of natural language write a status through
  the rules of a change of status, as `gorev_guncelle` does. A change of a watched file, the update of
  many tasks and a query through `gorev_search` started a task which waits for a task that is not
  completed, and the update and a query completed a task with a subtask that is not completed; such a
  task stays as it was, and is among the failed ones with the reason

- **A natural language action reached the first task only**: the update, complete, delete
  and status actions of the auto state manager acted on the first task reference of a query;
  the tasks the other references named never changed and nothing said so. Every reference is
  resolved before anything changes, the action is applied to each task once, and a reference
  that names no task comes back in the outcome with its reason.
- **The filters of a natural language search never reached the results**: the NLP mode read
  `status: open`, `priority: high` or a category the task does not have, which the search
  does not know, and the `durum:`, `oncelik:` and `etiket:` forms were stripped from the
  text and lost. The filters are read in the shape `gorev_search` applies, and applied.
- **An IDE's output reached the server's stdout**: the extension installer ran the IDE's command
  line with the output of the server as its own, so that the IDE could corrupt the MCP stream
  over stdio; it ignored the context of the request. The command line runs with its output
  captured and ends when the request is cancelled, and a failed install, uninstall or update
  says what the IDE printed.
- **An installed extension was matched loosely**: `IsExtensionInstalled` and
  `GetExtensionVersion` panicked on an ID without a dot and took any directory that contained
  the bare name of the extension for it; a version like `1.2.3-beta` was cut at its first dash.
  An extension is found by its full ID and the version is what follows it. The detected IDEs
  are read under the lock of the detector (a data race).

- **The AI panel and the AI status bar could not reach the AI tool**: they called
  `gorev.mcp.call`, a command that was registered nowhere, so every message of the panel
  failed. The command exists and calls a tool of the server through the bridge of the REST
  API (`POST /api/v1/mcp/<tool>`). The panel sends `gorev_ai` with the parameter names of the
  server and reads its answer, and the status bar shows the provider and the model. A tool
  call is logged with the names of its parameters only, and the logger masks the value of a
  key, token, secret or password in what it logs.
- **The tree of the extension showed nothing of a task**: the decoration provider was
  written and never registered. A task has a badge in the tree (overdue, due today, due
  this week, held back by a task it waits for, the progress of its subtasks) and the color
  of its due date or of its priority.
- A group of the tree described itself as `2 2 tasks`: its badge counted the tasks a
  second time.
- The HTML summary of the workspace escaped after it cut, so that an HTML entity could be
  cut in two, and it ended short texts with `...`. The definition of the active project is
  cut before it is escaped, and the dots come only when something was cut.
- **Drag and drop made the opposite link of what its sentence said**: `Depends on` stored
  the dragged task as the one that is done first. It is the one that waits now; the message
  after the link says the link that was made. The palette command sends `depends_on`
  instead of `bagimli`, and the three types are named in Turkish in the Turkish bundle.
- The IDE commands of the command line printed English literals while the rest of the
  command line follows `--lang`: `gorev ide detect`, `install`, `update`, `status` and
  `config`, with `gorev init` and `gorev version`, answer in both languages. Install and
  update were two copies of one command and share their code. A setting the command fails
  to write is no longer reported as set, the detected IDEs are listed by type, and the hint
  of `gorev ide config` names every key the command takes.

- **`gorev_ai configure` answered `configured` for a key or a provider that cannot be
  used**: it stored the configuration first and only logged that the running process
  could not register the provider, so every action after it failed to load it. The
  provider is registered first, which checks it, the key and the network; a failure
  answers with the cause of the provider and nothing is stored.
- The REST bridge named a tool it does not dispatch three times
  (`Unknown tool: unknown tool: unknown tool: gorev_file_watch`). It names it once.

- **Task lists could block the whole server**: `GorevleriGetirWithWorkspace`, `AltGorevleriGetir` and
  `TumAltGorevleriGetir` looked tags and project names up while their result cursor was still open.
  With every pooled connection held by such a cursor the lookups never returned. The cursor is
  closed before the lookups now.
- **File watcher handled events after it stopped**: debounced events that were still waiting are
  discarded once the watcher is stopped.
- **Workspaces**: the last accessed time was written while only a read lock was held, a data race
  that `go test -race` reported. It and the task count are guarded by their own mutex now, and
  `ListWorkspaces` lists workspaces in registration order instead of map order.
- **REST API task lists**:
  - The status filter never worked (the handler passed `durum`, the data layer read `status`).
    Status, priority, project, tag and search filters are applied now.
  - `limit` and `offset` page the result, and `total` counts the tasks before paging. A request
    without them still receives the whole list.
  - `/projects/:id/tasks` returned the tasks of every project. It returns the tasks of that project.
  - Empty lists are `[]` instead of `null`.
- **REST API request fields**: request bodies and queries accept the English field names that the
  responses use, next to the Turkish names that older clients send (`status`/`durum`,
  `title`/`baslik`, `isim`/`name`, `values`/`degerler`, ...). A task created from a template goes to
  the project the request names, also when no project is active.
- **Web UI**: creating projects and tasks, editing a task, filtering and searching did not reach
  the API because of the field names above. The edit dialog saves the title once it is confirmed
  instead of after the first keystroke.
- **Full-text search never worked**: every search fell back to the fuzzy search. The
  query addressed the FTS table under an alias that SQLite does not know, every row
  failed to read because tasks without a project or a parent store NULL, and
  punctuation and operators reached FTS5 as syntax. Search returns full-text matches
  with their tags now, and looks the tags up after it closed its cursor.
- **REST API answered 500 for what is not its fault**: a task, project, workspace or
  template that does not exist gets `404` on every endpoint that addresses it. A due
  date in another form, a missing value of a template, a workspace path that is no
  directory and an unknown MCP tool get `400` or `404`.
- `PUT /api/v1/tasks/:id` applies `due_date` and `tags` (`son_tarih`, `etiketler`);
  both were ignored. A change of a field sets `updated_at`.
- `make extension-lint` and `make extension-package` stop on a failure instead of
  printing that the script is not available.
- **Binary builds lacked a database migration**: the server embedded a second copy of the
  migrations that stopped at version 13, so a database created by a binary install never
  got the AI configuration tables. The migrations are embedded from one directory now
  (`internal/veri/migrations`), and a test fails when the binary does not carry all of them.
- **Tags added to a task were missing from the full-text search**: only writing the task
  itself refreshed the search index. Migration `000015_sync_fts_tags` keeps it in step with
  the tags of a task.
- **Lists could come back shortened without an error**: the database reads behind the task,
  project, template, link, profile and AI interaction lists did not look at the error of the
  read and returned what they had read before it failed. They return the error now.
- **A failed setup left the database open**: when the configuration or the migrations of a
  database failed, its connection stayed open. It is closed now.
- An error message that contains a `%` is no longer garbled: it went through a format function.
- The best-effort steps of the server (recording a task view, recording a bulk operation) log
  a failure instead of dropping it.
- **An import with new IDs lost the references between the records**: `gorev_import` and
  `POST /api/v1/import` gave every project, tag, template and task a new ID but left the
  references on the IDs of the file, so the tasks had no project, a subtask named a parent that
  did not exist, and the tags and the dependencies were never written. The references are
  rewritten to the new IDs now, a task is written after its parent, and the task-tag links and
  the dependencies are imported. Overwrite updates a project, a template or a task that exists
  instead of inserting it again, and an export lists a dependency once, not once per task it
  names.
- **A file with templates could not be imported into a workspace with the same templates**:
  the database allows one template per alias and language, so the import of a file that holds
  the default templates failed on them. A template of the file is known by its alias now: it
  is skipped, overwritten or reported like a project or a task, and a template new to the
  workspace names the base template it has there.
- **A dry run reported conflicts that the import could not run into**: it looked the records
  up under the IDs of the file, while the import gives them new IDs unless asked otherwise.
  The dry run and the import use the same IDs now.
- `import_mode: replace` was accepted and ignored. `merge` is the only mode an import has,
  and any other value is rejected.
- **Export and import over the REST API never worked**: `POST /api/v1/export` and
  `POST /api/v1/import` answered `503` from the day they were added, because the handlers
  were never given the business layer. They write and read the file now, and answer `400`
  for what they cannot work with: a path that is missing, an unknown format, mode or
  conflict resolution, a file that does not exist or is not JSON.
- **Setting the tags of a task wrote every link again**: each call deleted and created all
  the links of the task again, which also rewrote its row in the search index once per tag.
  Only the links that change are written, and a tag given twice is one link instead of an
  error.
- **The search index was rewritten on every update of a task**: a change of the status or
  of the priority rewrote the row of the task. Migration `000016_refresh_fts_on_text_change`
  refreshes the row only when the title or the description change.
- **Subtasks stayed behind when a task moved to another project**: `PUT /api/v1/tasks/:id`
  with `project_id` moves the tasks below the task with it, in one statement.
- **The import wizard of the extension showed wrong numbers**: it read them out of the
  message of the server, in Turkish. It reads the result of the server now and names what
  the file holds, what a dry run would import and what an import did.
- **Placeholders in translations were shown as written**: `t()` replaced only `{0}`, so the
  places that pass an object showed `{error}` and the like to the user. A `{name}`
  placeholder takes its value from the object now.
- **The extension package shipped the download of a test run**: `.vscodeignore` included
  `.vscode-test/` again on a machine that ran the extension tests. The package has 790
  files instead of 938.
- **A deactivated default template broke its seeding**: the seeder of the default templates
  asked for active templates only, so a deactivated one was inserted again and failed on the
  one-template-per-alias rule of the database. It asks the lookup the import uses, which
  ignores the flag as the unique index does.
- **A failed read during an import was taken for a missing record**: a template lookup that
  failed for any reason counted as "no such template", and the import went on to write. The
  import returns the error now.
- **The extension connected to a server that is not healthy**: `connect()` resolved when
  `/health` answered with any status, so the connect command, the server manager and the
  health check took an unhealthy server for a connected one. `checkHealth()` is the one place
  that decides what a healthy server is; at start-up a server that answers without being
  healthy is logged as such and no longer offers to seed test data.
- **Four commands of the palette did not exist**: `gorev.toggleDebugMode`,
  `gorev.showDebugLogs`, `gorev.clearDebugLogs` and `gorev.testConnection` are declared in
  the manifest and were never registered.
- **A bulk update or delete reported success before the work was done**, and both success and
  failure when it failed; its progress grew by the whole percentage for every task.
- **A template without fields broke the template list, the quick pick and the wizard**: the
  server sent `fields` as `null` for such a template. The server answers `[]` and `{}` for a
  template without fields or sample values now; the extension keeps reading what an older
  server sends.
- **The project tree kept its old counts after a quick status change**: the command refreshed
  a tree provider that nothing ever assigned.
- **Dates in the extension**: a task due today counted as overdue, and due dates were read as
  midnight UTC, which moved them by a day in many time zones. A due date that carries a time
  of day is put in its bucket by the calendar day everywhere: the tooltip of the tree called
  15:00 today "tomorrow". One rule in `src/utils/date.ts` decides for the seven places.
- **`debounce` did not do what it promised**: `maxWait` never fired, the immediate mode
  returned nothing, and a flush left its promise pending.
- **Smaller ones in the extension**: a drop on a group without a project did not move the task
  out of its project; the detail panel swapped the two tasks of a dependency; "clear test
  data" deleted nothing and reported success; the progress of the test data seeder summed to
  110 %; an `Error` was logged as `{}`; two refresh requests in a row were never dropped from
  the pending list.
- **The progress bars of the extension ran past 100 percent**: the export, the quick export,
  the export dialog, the import wizard and the test data seeder added 170 to 220 percent, and
  the drag and drop reported the cumulative percentage of every item. One helper owns the
  budget and the steps add up to 100.
- **Three texts of the extension showed their key**: `selectAll.allCleared`,
  `selectAll.currentlySelected` and `wizard.installDocker` were in no bundle. They are in
  both, and a test fails when the code uses a key that a bundle lacks.
- **The task tree kept listening for configuration changes after it was disposed**: the
  provider dropped the disposable of the listener.
- **The task panel and the template wizard answered before their first load**: a command
  that opened them could not know when the content was there. The commands await it now.
- **An export wrote over the file at its path before it knew that it could write**: a
  failed export left half a file in place of the backup that was there. The file is written
  under a temporary name next to its path and put in place once it is whole, and the new
  file is readable by its owner only. The package of the extension is downloaded the same
  way, so nothing installs half of it under its name.
- **A CSV export broke on what CSV is for**: the writer was written by hand and quoted
  three of its nine columns, so a project name or a tag with a comma or a quote spoiled the
  row. The standard library writes the file, and the tags of a task stand in one column in
  alphabetical order, separated by `;`.
- **The installer of the extension printed a warning when it could not create its
  directory and went on**: the directory is created with the first download, where the
  failure is reported, and a failed checksum keeps its cause.
- **Messages came back in Turkish whatever language the client asked for, and some came
  back as their key**: `i18n.T()` was always Turkish, and it built 414 keys, among them the
  answers of the tools. A message built for a request is in the language of the request
  now (`Accept-Language` for the REST API, `GOREV_LANG` for an MCP client), and a message
  outside a request follows `GOREV_LANG`. Sixty keys that the code used were in no bundle
  at all, the descriptions of the nine unified tools among them. They are in both bundles
  now, with the 70 that had no English text.
- **Texts of the extension ignored the language of the user**: the names of the task
  groups, the special filters of the filter menu, the decorations of a task, the breadcrumb
  of the task panel, the messages of the general and the AI commands, the messages of the
  server start, the status items and the placeholder of the tag input were written in one
  language in the code. They go through the translation now, and the 15 messages that
  added a detail after a translated text are one sentence each. A test reads the source
  and fails on a notification or a quick pick that shows a literal.
- **The extension did not finish activating**: `activate` stopped at a second registration
  of `gorev.ai.configure`, so everything after that line never ran: the AI status bar, the
  listener for configuration changes, the watcher of the database file. The six AI commands
  are declared in the manifest and registered once.
- **A server that ignored the request to stop outlived the extension**: the server manager
  never reached the hard kill, and a spawn that failed left a process to wait five seconds
  for. A second start of the database file watcher leaked the first watcher.
- **`gorev_filter_profile` saved nothing and answered with made-up profiles**: the four
  actions work on the table now, in the workspace of the client. The filters a profile
  holds are the ones `gorev_search` applies, and what cannot be used is refused. The
  profiles the database was seeded with held a shape that no search read; migration
  `000017` converts them.
- **`gorev_search` with mode `history` answered with two made-up entries**: it answers with
  the searches that were made in the workspace, newest first. A search is stored with its
  workspace now; the searches made before were all stored under `default`.
- **The command line listed tools that do not exist**: `mcp list` printed a list written by
  hand, with the tools of v0.15. It prints what the registry registers.
- **`--lang` changed nothing**: the language was detected before any flag was parsed. The
  flag is resolved once the flags are parsed (the flag, `GOREV_LANG`, `LANG`, Turkish), a
  detached daemon starts in that language, and `POST /api/v1/language`, which the
  extension and the Web UI call, changes the language of the server.
- **Nine tools described their parameters in English for every client**, and an action
  they do not know was refused without a word. Every parameter description and every
  answer of the action-routed tools is in the language of the client.
- **The AI context of an export was never exported**: `include_ai_context` is offered by
  the tool, by the REST API and by the export dialog of the extension, and the export
  wrote an empty list and printed a warning to the output of the server. It holds the AI
  interactions about the exported tasks now, and an import adds them for the tasks it
  creates, with their timestamps and in one transaction; a task that exists already keeps
  its history, so that a file can be imported again. The messages of a failed import step
  are in the language of the request instead of English.

### Performance

- **Shared HTTP Client**: Single OpenAI-compatible client for all providers (DRY principle)
- **Prompt Caching**: Centralized prompt manager reduces redundant prompt definitions
- **Provider Registry**: Singleton pattern with thread-safe operations

### Tests

- A task read by the start of its ID made SQLite go through every row of the table: a test pins
  that the query searches the index of the IDs
- `TestMCPHandlers_TaskDependencies` accepted a refusal to start a task that waits and the absence
  of one alike. It makes a task wait for two tasks now and checks every step
- The docker, local and automatic modes of `gorev mcp-proxy` are tested with scripts in place of
  `docker-compose` and of the server binary, so that nothing is started
- `internal/daemon` had no test: the lock file and the health check are tested in both
  languages, and every wrapped cause is still reached with `errors.Is` and `errors.As`.
  `useTempHome`, the loop over the two languages and the check of a wrapped cause are helpers
  of `internal/testing` now (`UseTempHome`, `InTheLanguages`, `CauseOf`)
- `TestCircularDependencyPrevention` created its chain of tasks from a template the workspace
  does not have and named the parameters of its moves the way the dispatcher does not read, so
  every call failed on a missing parameter and its five cases asserted nothing. It runs through
  `gorev_hierarchy` now and checks that a refused move leaves the task where it was;
  `TestGorevDetay_EdgeCases` has real tasks, with their tags and their link
- `TestTheToolsNameATaskByAShortID`, `TestTheRoutesNameATaskByAShortID`,
  `TestAShortIDTwoTasksShareIsTheMistakeOfTheCaller` and `TestAStartThatNamesNoTaskIsNotFound`
  run over every tool and every route which takes the ID of a task, on a shared fixture of
  `internal/testing`
- Eight tests created their tasks from templates that do not exist, three IDs that name no
  template of a production package, and passed because they ignored the refusal. They create
  real tasks now, and the three IDs are gone
- The tests of the summary and of the blocked query gave the count of the links by filling a
  field of a task of the mock, which hid the defect. They give the links through the data
  layer, and the hand-written mock counts the links the way the server does
- `TestHierarchyQueriesEndOnACircleInTheTable`, `TestDeadlineSuggestionsCountCalendarDays`,
  `TestTemplateValuesGoInPlaceOnce`, `TestProjeGorevleriPagesHoldEachTaskOnce`,
  `TestSuggestedActionsNameTheParametersOfTheirTool` and
  `TestTemplatedenGorevOlusturGivesAnOptionalFieldItsDefault` each fail on the code they were
  written for
- `TestADatabaseWhichLostItsMigrationRecordsOpensAgain` empties the records of a database at
  every version a database can be at and opens it again, and
  `TestAFailedMigrationLeavesTheDatabaseWhereItWas` runs a migration which fails halfway.
  Both fail on the code they were written for
- `TestGorevGuncelleWritesAStatusThroughItsRules`, `TestAViewDoesNotStartATaskWhichWaits` and
  `TestGorevDetayStartsAPendingTaskOnlyWhenNothingHoldsItBack` each fail on the code they were
  written for
- `TestTheRoutesKeepTheRulesOfTheBusinessLayer` and `TestASubtaskWhoseParentIsGoneBecomesARootTask`
  each fail on the code they were written for
- `TestTheFieldsOfATemplateKeepTheirRules` goes through every rule of the fields of a
  template in the data layer, and fails on the code it was written for
- `TestTheSummaryOfTheSessionCountsWhatTheToolsDid` and
  `TestAnInteractionCountsInTheSummaryOfTheSession` fail on the code they were written for
- The fixtures of the Playwright suites give a select field one of its options, as the REST
  API requires since the rules of the fields of a template hold in the data layer
- The tests of the migrations and of the links share their setup, and the end-to-end tests share
  the values they give to the required fields of a template
- The Go check of GitHub Actions builds the Web UI before it lints and tests, with
  golangci-lint 2: it could not compile `cmd/gorev` on a fresh checkout, and ran version 1
  of the linter against a configuration written for version 2. The version check reads a
  Makefile with CRLF line endings, and the report of the documentation check is an
  artifact, in place of a comment the job could not write

- **The unit tests of the extension tested nothing**: 25 of their files loaded the extension
  from `out/`, a directory that no build emits, inside `try { require } catch`, and returned
  from every test when the module was missing, so they passed without an assertion. Every
  test loads the compiled extension from `dist/` now, a module that cannot be loaded fails
  its test, and the suite has 717 tests instead of 165. The test files that nothing ran are
  gone, with a coverage report that claimed 100 % of 43 files from them.
- The test host of the extension starts no server: in `ExtensionMode.Test` the extension
  skips it, and the runner fails the run when the extension did not activate. One root, one
  initialization of the translations and helpers for what was sent through the mock replace
  what every test file did for itself. An expected message comes from the English bundle and
  not from `t()`, which had made the three missing keys invisible.
- The REST API and the MCP tools have tests that answer in English when asked in English
  and in Turkish otherwise. The bundles have tests for the keys both languages have, for
  their placeholders, and for every key the code uses.
- The tests of the extension installer and of the `gorev_ide` tools run against a script that
  stands in for an IDE and a local server that stands in for GitHub; three of them called the
  real API and asserted nothing, and four tested the mock instead of the installer. One test
  holds that the output of an IDE never reaches the stdout of the process.

- The extension has tests for the badge and the color of a task in the tree, for the count
  of a group, for the direction of a dragged link and its message, for the cut and escaped
  summary and for the masked log. Each of them was shown to fail without its fix.

- The coverage the project claims is the one `make test-coverage` measures: 61.6% of the
  statements of the server, against the goal of 80%. The extension has no coverage report,
  its suite runs inside the extension host; `CLAUDE.md` and the testing guide say so where
  they claimed 100%.

- The extension tests the modules that had no test: the AI panel, the AI status bar, the
  server manager, the WebSocket client, the watcher of the database file, the registration
  of the commands and `activate` and `deactivate`. A contract in both directions fails on
  a command the manifest declares and nothing registers, and on a `gorev.*` command that is
  registered and not declared.
- `gorev_filter_profile`, the search history and the language of an export and of an
  import have tests through the tool and at the data layer; the command line has tests
  for the language it resolves.
- The Playwright suites have a test that carries the tasks of one workspace into another over
  an export file; the fixtures no spec uses are gone.
- `TestMCPHandlers_Performance` takes ten times the time under the race detector, as
  `TestMCPServerPerformance` does: creating 100 tasks had to take less than 10 seconds with
  and without the detector, and took 10.2 seconds under it on a busy machine.
- The `internal/gorev` test package compiles again: both `VeriYonetici` mocks were missing the AI
  provider methods.
- Regression tests cover the task list deadlock, the file watcher stop and the workspace ordering.
- `TestMCPServerPerformance` works on a busy machine: it takes the fastest of three batches
  and compares it with a budget of 50 ms, 500 ms under the race detector. Before, 7 ms on
  an idle machine met a budget of 10 ms, and any other work on the machine failed it.
- The test files pass the linter as well. Tests check the errors they dropped, close what they
  open in `t.Cleanup`, and take temporary directories and databases from `t.TempDir()`.
- The `cmd/gorev` tests no longer rename the database under the real home directory out of
  their way and no longer write the IDE configuration into it: they run with a temporary
  home directory.
- The benchmarks run again. `go test` does not run them, and nobody had: the update benchmark
  still used the column name `durum`, and the MCP benchmarks set up a database without any
  table and asserted wall-clock times. They use a database file and report their times now.
- `TestHierarchyWithPagination` created no task and compared its counts with zero. It
  creates ten root tasks and checks the size of every page now. The same went for
  `TestIsYonetici_GorevListele_WithBulkDependencies`: it builds real links and checks
  the three dependency counts of every task.
- The test helpers of the MCP package live in a test file. They were compiled into the
  server, the `testing` package included.


## [v0.17.0] - 2025-12-24

This version has no release of its own: it ships with v0.18.0.

### Added

- **Client Tracking**: the daemon knows the clients connected to it, so that one of them
  does not stop it under the others
  - `GET /api/v1/daemon/clients/count` says how many clients are active; a client
    registers with `POST /api/v1/daemon/clients/register` and leaves with
    `POST /api/v1/daemon/clients/unregister`
  - A registration lasts five minutes and `POST /api/v1/daemon/heartbeat` extends it; a
    client which stops extending it is forgotten
  - The MCP proxy registers when it starts and extends its registration every minute
  - Files: `gorev-mcpserver/internal/daemon/client_tracker.go`,
    `gorev-mcpserver/internal/api/server.go`, `gorev-mcpserver/internal/mcp/proxy.go`
- **Smart Shutdown**: the VS Code extension asks the daemon for its active clients before
  it stops it, and leaves the daemon running while another client is connected, an MCP
  proxy of another editor or assistant. It stopped the daemon whatever was connected
  - File: `gorev-vscode/src/managers/unifiedServerManager.ts`
- **Summary Dashboard**: the summary command of the VS Code extension shows an HTML panel
  with a progress bar of the statuses, the tasks past their due date, due today and due in
  the week, and the recent tasks. It was a text
  - File: `gorev-vscode/src/commands/index.ts`
- **Docker and the Modes of Connection**: the server runs in a container with the
  `Dockerfile` and the `docker-compose.yml` of the repository, and the extension connects
  in four modes with the setting `gorev.connectionMode`: `auto` (the default), `local`,
  `docker` and `remote`
  - Files: `Dockerfile`, `docker-compose.yml`, `gorev-vscode/package.json`

- **Multilingual Template Support**: Templates now support multiple languages (TR/EN)
  - Database schema extended with `language_code` and `base_template_id` fields (migration 000012)
  - Template pairs created for common templates (bug, feature) in Turkish and English
  - Language-aware template selection based on `GOREV_LANG` environment variable
  - Backward compatibility maintained for existing Turkish-only templates
  - Files: `internal/gorev/template_yonetici.go`, `internal/veri/migrations/000012_add_template_multilang.*.sql`

- **i18n Phase 3**: Context-aware language propagation system
  - Per-request language selection for MCP handlers with fallback hierarchy
  - Environment variable `GOREV_LANG` propagates through CLI, MCP, and API layers
  - Enhanced i18n helper functions with improved error handling and validation

- **Subtasks API Endpoint**: New `GET /api/v1/tasks/:id/subtasks` endpoint for retrieving task subtasks
  - Returns all direct subtasks for a given parent task
  - Includes full task details (title, status, priority, tags, etc.)
  - File: `gorev-mcpserver/internal/api/server.go`

- **Comprehensive E2E Testing Infrastructure**: Complete Playwright-based testing framework
  - CLI `seed-test-data` command for database seeding with options (`--lang`, `--minimal`, `--force`)
  - Test data seeder with configurable options (`SeedTestData`, `SeederConfig` in testing helpers)
  - Page Object pattern implementation (`TaskListPage`, `CreateTaskModal`, `BasePage`)
  - E2E test scripts in package.json: `test:e2e`, `test:e2e:api`, `test:e2e:ui`
  - Manual test guide with 79 test scenarios (`docs/MANUAL_TEST_GUIDE.md`)
  - Files: `gorev-mcpserver/cmd/gorev/seed.go`, `gorev-mcpserver/internal/testing/seeder.go`

- **Web UI Test Attributes**: Added `data-testid` attributes for E2E testing
  - TaskList, TaskCard, Header components enhanced with test identifiers
  - Files: `gorev-web/src/components/TaskList.tsx`, `gorev-web/src/components/TaskCard.tsx`, `gorev-web/src/components/Header.tsx`

- **Database Schema: Workspace ID Support** (migration 000013): Multi-tenant isolation for centralized mode
  - Added `workspace_id` column to all 10 core tables (`gorevler`, `projeler`, `baglantilar`, `etiketler`,
    `gorev_templateleri`, `ai_interactions`, `ai_context`, `aktif_proje`, `filter_profiles`, `search_history`)
  - Created indexes for efficient workspace filtering on all tables
  - Added composite indexes for common queries (workspace+status, workspace+project)
  - Enables multi-workspace support in centralized Docker deployments
  - Files: `internal/veri/migrations/000013_add_workspace_id.up.sql`, `internal/veri/migrations/000013_add_workspace_id.down.sql`

- **Heavy Development Warnings**: Added prominent warnings across all platforms
  - Added warning banners to README.md (English) and README.tr.md (Turkish)
  - Added warning banner to public website https://gorev.work
  - Added warning banner to embedded web UI with animated CSS styling
  - All warnings clearly state project is under active development

#### 🚀 DevOps Improvements

- **Automated Testing Workflow**: New GitHub Action `go-test.yml` for automated Go testing and linting
  - Runs `golangci-lint` for code quality
  - Executes `go test` with coverage reporting
  - Triggers on push and pull requests to main/develop branches

### Changed

- **The Tools of the MCP Server Are Unified**: the server registers 26 tools in place of
  the 41 of v0.16.3. Twenty-three tools give way to seven which take an `action`, or a
  `mode` for `gorev_search`, and `gorev_suggestions` is new. A client which calls a
  removed tool calls the unified one
  - `aktif_proje` (`set`, `get`, `clear`) in place of `aktif_proje_ayarla`,
    `aktif_proje_goster` and `aktif_proje_kaldir`
  - `gorev_bulk` (`transition`, `tag`, `update`) in place of `gorev_batch_update`
  - `gorev_context` (`set_active`, `get_active`, `recent`, `summary`) in place of
    `gorev_set_active`, `gorev_get_active`, `gorev_recent` and `gorev_context_summary`
  - `gorev_filter_profile` (`save`, `load`, `list`, `delete`) in place of
    `gorev_filter_profile_save`, `gorev_filter_profile_load`, `gorev_filter_profile_list`
    and `gorev_filter_profile_delete`
  - `gorev_hierarchy` (`create_subtask`, `change_parent`, `show`) in place of
    `gorev_altgorev_olustur`, `gorev_ust_degistir` and `gorev_hiyerarsi_goster`
  - `gorev_ide` (`detect`, `install`, `uninstall`, `status`, `update`) in place of
    `gorev_ide_detect`, `gorev_ide_install`, `gorev_ide_uninstall`, `gorev_ide_status`
    and `gorev_ide_update`
  - `gorev_search` (`nlp`, `advanced`, `history`) in place of `gorev_nlp_query`,
    `gorev_search_advanced` and `gorev_search_history`
  - The parameters are named in English since this version too, see MCP Tool Parameter
    Migration under Fixed
- **gorev_guncelle** takes a `priority` next to a `status`

- **VS Code Extension**: Refactored 13 TypeScript files for type safety
  - Updated `ui/taskDetailPanel.ts`, `providers/*.ts`, `commands/*.ts` with proper typing
  - Maintained 100% test pass rate (104/104 tests) throughout refactoring
- **Version Alignment**: Updated all modules to v0.17.0 for consistency
- **Enhanced Debug Logging**: Improved task loading logs in EnhancedGorevTreeProvider
  - Now shows count and names of tasks with subtasks
  - File: `gorev-vscode/src/providers/enhancedGorevTreeProvider.ts`

- **Website**: Updated to v0.17.0 with warning banner
  - New warning banner at top of site with pulse animation
  - Updated version badge to v0.17.0
  - Enhanced contrast and visibility of warning message

#### 📚 Documentation

- Updated all documentation to reflect v0.17.0 version
- Synchronized version numbers across all components (VS Code, NPM, Web, Server)

### Fixed

- **gorev_search**, advanced mode: a query of `key:value` pairs, as `durum:devam_ediyor
  oncelik:yuksek`, is parsed into filters when `filters` is not given
- **VS Code tree view**: the counters of the links of a task are shown. The REST API left
  a counter out of its answer when it was zero, so the tree could not show it
- **MCP Tool Parameter Migration**: Complete migration of MCP tool parameters from Turkish to English
  - All schema definitions updated: `isim`→`name`, `tanim`→`definition`, `durum`→`status`, `onay`→`confirm`
  - Handler parameter extraction uses `constants.ParamXxx` for consistency
  - Additional parameters migrated: `kategori`→`category`, `etiket`→`tag`, `sirala`→`order_by`, `filtre`→`filter`, `tum_projeler`→`all_projects`
  - All test files updated to use English parameter names (handlers_test.go, handlers_coverage_test.go,
    handlers_edge_cases_test.go, integration_test.go)
  - Files: `internal/mcp/handlers.go`, `internal/mcp/tool_registry.go`, `internal/api/mcp_bridge.go`, `internal/mcp/test_helpers.go`

- **i18n**: CLI template commands now properly respect `GOREV_LANG` environment variable
- **VS Code Extension**: Eliminated all 242 ESLint warnings achieving Rule 15 compliance
  - Fixed 179 `no-explicit-any` warnings using proper TypeScript types
  - Fixed 48 `no-non-null-assertion` warnings with null checks and type guards
  - Fixed 10 `array-type` warnings using consistent `T[]` notation
  - Fixed 5 `no-useless-catch` warnings by removing unnecessary try-catch wrappers

- **Subtask Loading in API**: `getTask` handler now includes nested subtasks
  - Single task endpoint now returns subtasks in `subtasks` field
  - Tree view expansion works correctly for tasks with subtasks
  - File: `gorev-mcpserver/internal/api/server.go`

- **Subtask Field Mapping**: Added `subtasks` → `alt_gorevler` mapping in VS Code client
  - API client now properly maps nested subtasks for tree view display
  - Recursive mapping handles multi-level subtask hierarchies
  - File: `gorev-vscode/src/api/client.ts`

- **Docker Workspace Registration**: Fixed workspace not found errors after Docker rebuild
  - Workspace must be registered via `/api/v1/workspaces/register` in centralized mode

- **Critical Workspace Isolation Bug**: Fixed workspace_id not being set on task creation
  - Template-based task creation now properly assigns workspace_id
  - Subtask creation now includes workspace_id from parent task
  - Project creation now stores workspace_id in database
  - Files: `internal/gorev/is_yonetici.go`, `internal/gorev/template_yonetici.go`, `internal/gorev/veri_yonetici.go`

- **API Field Mapping**: Fixed English→Turkish field mapping for v0.17.0 API
  - Added `mapApiTaskToTask()` function in VS Code API client
  - All task operations now properly map: title→baslik, description→aciklama, status→durum, priority→oncelik
  - Fixed getTasks(), getTask(), createTaskFromTemplate(), updateTask(), createSubtask()
  - File: `gorev-vscode/src/api/client.ts`

- **VS Code Extension**: Added gorev_altgorev_olustur tool support
  - Added missing case in callTool switch
  - Fixed parameter name mapping: etiketler→tags for subtask creation
  - Added graceful handling for MCP-only tools (set_active, nlp_query, context_summary, batch_update)
  - Files: `gorev-vscode/src/api/client.ts`, `gorev-vscode/src/debug/testDataSeeder.ts`


## [0.16.3] - 2025-10-07

### Added

#### 🚀 Daemon Architecture (Major Feature)

- **Background Daemon Process**: Gorev now runs as a persistent background service
  - Single daemon serves multiple MCP clients simultaneously (Claude, VS Code, Cursor, Windsurf)
  - Lock file mechanism at `~/.gorev-daemon/.lock` ensures single instance
  - Multi-client MCP proxy with JSON-RPC 2.0 protocol handling
  - **Files**: `cmd/gorev/daemon.go`, `cmd/gorev/mcp_proxy.go`, `cmd/gorev/process_manager.go`

- **Multi-Client Support**: Multiple AI assistants can connect to same workspace
  - Each client gets unique ID for request routing
  - Shared workspace state across all clients
  - Concurrent MCP request handling
  - **Files**: `internal/api/mcp_bridge.go`

- **Real-Time Updates**: WebSocket-based task synchronization
  - WebSocket hub broadcasts updates to all connected clients
  - VS Code extension receives real-time task changes
  - Database file watcher detects external modifications
  - **Files**: `internal/websocket/hub.go`, `gorev-vscode/src/managers/websocketClient.ts`

- **VS Code Auto-Start**: Extension automatically detects and starts daemon
  - Checks for running daemon via lock file
  - Starts daemon if not running
  - Registers workspace automatically
  - **Files**: `gorev-vscode/src/managers/unifiedServerManager.ts`

- **Multi-Workspace Support**: SHA256-based workspace isolation
  - Each workspace gets unique ID (first 16 chars of SHA256 hash)
  - Separate databases per workspace
  - Workspace context in HTTP headers (`X-Workspace-Id`, `X-Workspace-Path`, `X-Workspace-Name`)
  - **Files**: `internal/api/workspace_manager.go`, `internal/api/workspace_models.go`

#### 🔧 Commands

- `gorev daemon` - Daemon lifecycle management
- `gorev daemon-status` - Check daemon status
- `gorev daemon-stop` - Stop running daemon

### Changed

#### ⚡ Architecture Changes

- **MCP Server**: Now runs as background daemon (port 5082)
  - Old: `npx gorev serve` (foreground)
  - New: `npx gorev daemon --detach` (background) or VS Code auto-starts
- **VS Code Extension**: Uses REST API + WebSocket instead of direct MCP
  - Better performance with async operations
  - Real-time updates without polling
  - Reduced resource usage

#### 📚 Documentation

- Added comprehensive daemon architecture documentation
- Updated MCP configuration examples
- Added multi-workspace usage guide

### Fixed

#### 🐛 Bug Fixes

- **NPM Package Upgrade Reliability** (CRITICAL): Version-aware binary checking prevents upgrade issues
  - **Problem**: v0.16.3 initially regressed v0.16.2 fix by blindly using bundled binaries
  - **Impact**: Users upgrading from older versions would keep outdated binaries
  - **Solution**: Implemented version detection via `binary version` command
  - **Behavior**:
    - Fresh install: Uses bundled binary (offline support)
    - Upgrade: Detects version mismatch, downloads new binary
    - Offline: Falls back to bundled binary if version check fails
  - **Best of Both Worlds**: Offline installation + reliable upgrades
  - **Files**: `gorev-npm/postinstall.js` (lines 179-209)
- **NPM Wrapper**: Fixed `bin/gorev-mcp` missing `wrapper.main()` call
- **Binary Installation**: Improved postinstall.js reliability
- **VS Code**: Fixed extension not connecting to freshly started server

### Technical Details

**Core Architecture:**

- Lock File: `~/.gorev-daemon/.lock` (JSON format with PID, port, start time)
- Health Check: `http://localhost:5082/api/v1/health`
- WebSocket: `ws://localhost:5082/ws?workspace_id=<id>`
- REST API: 23 endpoints for CRUD operations

**Dependencies Added:**

- `github.com/gofiber/contrib/websocket` v1.3.4
- WebSocket support for real-time updates

**Performance:**

- Multi-client support with minimal overhead
- Shared database connections
- Efficient workspace context caching


## [0.16.2] - 2025-10-05

### Changed

#### 📦 NPM Package Improvements

- Binaries now always downloaded from GitHub releases (no bundled binaries)
- Package size dramatically reduced: 78.4 MB → 6.9 KB
- Faster installation due to smaller package download
- More reliable updates (always gets correct binary version)

### Fixed

#### 🐛 Critical NPM Package Bug Fix

- **NPM Binary Update Issue** (CRITICAL): Fixed bug where NPM package upgrades preserved old binaries
  - **Root Cause**: `postinstall.js` had logic "Skip if binary already exists" which prevented updates
  - **Impact**: Users upgrading from v0.16.1 or earlier were stuck on v0.15.24 (September 2025)
  - **Solution**: Modified `postinstall.js` to ALWAYS remove old binary before downloading new one
  - **Package Size**: Reduced from 78.4 MB to 6.9 KB (removed bundled binaries)
  - **Benefit**: All users now get latest features (REST API, Web UI, VS Code auto-start)
  - **Files**: `gorev-npm/postinstall.js` (lines 171-175), `gorev-npm/package.json` (version bump)

### Documentation

- Updated README.md with v0.16.2 notes and critical bug fix details
- Updated CLAUDE.md with v0.16.2 release information
- Added comprehensive bug fix documentation in this CHANGELOG


## [0.16.1] - 2025-10-05

### Added

#### 🚀 VS Code Extension Auto-Start Feature

- **Automatic Server Startup**: VS Code extension now automatically starts Gorev server on activation
  - Checks if server is already running on port 5082
  - Starts server automatically if not running
  - No manual `npx gorev serve` required
  - **Files**: `gorev-vscode/src/managers/unifiedServerManager.ts` (+300 lines)

#### 🗄️ Database Path Configuration

- **Smart Database Location**: Proper database path configuration for VS Code extension
  - Priority: Workspace folder (.gorev/gorev.db) → User home directory (~/.gorev/gorev.db)
  - Automatic directory creation with `fs.mkdirSync`
  - Set via `GOREV_DB_PATH` environment variable
  - Fixes SQLite "out of memory" errors (actually file permission issues)

#### 🔧 Server Lifecycle Management

- **Process Management**: Complete server process lifecycle handling
  - Spawns server with proper stdio configuration (`['pipe', 'pipe', 'pipe']`)
  - Keeps stdin open (required for MCP server operation)
  - Logs server output to VS Code output panel
  - Port availability checking before server start
  - Graceful server shutdown on extension deactivation
  - SIGTERM for graceful stop, SIGKILL fallback after 5 seconds

### Changed

#### 📝 Code Quality Improvements

- `unifiedServerManager.ts` refactored with comprehensive lifecycle management
- Added helper methods: `isServerRunning()`, `startServer()`, `waitForServerReady()`, `stopServer()`
- Extension `dispose()` method now async to properly await server shutdown
- Cross-platform compatibility (Windows uses `npx.cmd`, Unix uses `npx`)

### Fixed

#### 🐛 VS Code Extension Bug Fixes

- **Server Exit Issue**: Fixed server exiting immediately after startup
  - Changed stdio from `['ignore', 'pipe', 'pipe']` to `['pipe', 'pipe', 'pipe']`
  - MCP server requires open stdin pipe to prevent EOF exit
- **Flag Compatibility**: Removed unsupported `--api-port` flag from server startup
  - Server defaults to port 5082 anyway
  - Ensures compatibility with all binary versions

### Documentation

- Updated VS Code extension documentation with auto-start feature
- Added troubleshooting section for common server startup issues


## [0.16.0] - 2025-09-30

### Added

#### 🌐 Gorev Web UI (NEW MODULE)

- **React + TypeScript web application** for visual task management
- **Vite-based modern build system** with hot reload and fast refresh
- **Full-featured task management interface**:
  - Project-based task organization with real-time filtering
  - Task CRUD operations via template system
  - **Subtask hierarchical display** with collapse/expand functionality
  - **Dependency visualization** with status indicators (🔗 count + ⚠️ incomplete)
  - Status and priority management with inline dropdowns
  - Search and multi-criteria filtering
  - **🌍 Language switcher** (🇹🇷 Turkish / 🇬🇧 English) with MCP server synchronization
- **Real-time project statistics**: Task counts per project with automatic updates
- **Responsive design** with Tailwind CSS and modern UI components
- **Component architecture**:
  - `TaskCard` - Individual task display with subtask/dependency support
  - `ProjectSelector` - Project grid view with statistics
  - `Sidebar` - Navigation, project list, and template shortcuts
  - `CreateTaskModal` - Multi-step task creation wizard
  - `FilterToolbar` - Advanced search and filtering controls
  - `LanguageSwitcher` - Globe icon dropdown for language selection with API sync
  - `LanguageContext` - React context for language state management

#### 🔌 REST API Server (internal/api)

- **Fiber-based HTTP server** providing backend for web UI
- **Complete RESTful API endpoints**:
  - `GET /api/v1/tasks` - List tasks with filtering
  - `POST /api/v1/tasks/from-template` - Create tasks from templates
  - `GET /api/v1/tasks/:id` - Get task details
  - `PUT /api/v1/tasks/:id` - Update task
  - `DELETE /api/v1/tasks/:id` - Delete task
  - `GET /api/v1/projects` - List all projects with task counts
  - `POST /api/v1/projects` - Create new project
  - `GET /api/v1/projects/:id/tasks` - Get project tasks
  - `GET /api/v1/templates` - List available templates
  - `GET /api/v1/summary` - System-wide statistics
  - **`GET /api/v1/language`** - Get current MCP server language
  - **`POST /api/v1/language`** - Change MCP server language (tr/en)
- **CORS support** for local development
- **Structured JSON responses** with success/error handling
- **CLI Integration**: `--api-port` flag to start API server alongside MCP server

#### 📊 Enhanced Backend Data Models

- **`Proje.GorevSayisi`** field for accurate task count tracking
- **Gorev.AltGorevler** subtask array automatically populated in API responses
- **Dependency count fields** in task responses:
  - `bagimli_gorev_sayisi` - Total dependencies
  - `tamamlanmamis_bagimlilik_sayisi` - Incomplete dependencies
  - `bu_goreve_bagimli_sayisi` - Tasks depending on this task

### Changed

#### Backend Improvements

- **ProjeleriGetir()**: Now uses SQL LEFT JOIN to calculate task counts efficiently
- **GorevListele()**: Automatically fetches subtasks for parent tasks (performance optimized)
- **API Server Integration**: Seamless integration in main.go with optional `--api-port` flag
- **Database Schema**: Enhanced with task count calculations

#### Frontend Architecture

- **Modern React Stack**: React 18+ with TypeScript for type safety
- **State Management**: React Query (TanStack Query) for server state
- **Routing**: React Router for SPA navigation
- **Styling**: Tailwind CSS with custom component library
- **Icons**: Lucide React for consistent iconography
- **Build Tool**: Vite for lightning-fast HMR and optimized production builds

#### 🔌 VS Code Extension API Migration

- **Complete REST API Integration**: Migrated from MCP (stdio + markdown parsing) to REST API (HTTP + JSON)
- **New API Client**: `src/api/client.ts` with 30+ methods for all REST endpoints
- **Type-Safe Responses**: Eliminated ~300 lines of fragile markdown parsing code
- **Enhanced Error Handling**: `ApiError` class with helper methods (isNotFound, isBadRequest, isServerError)
- **Zero TypeScript Errors**: Achieved through ClientInterface-based design (0 errors from 11 errors)
- **TreeView Migration**: All 3 providers (gorev, proje, template) migrated to REST API
- **Command Migration**: All 10 command handlers migrated to REST API
- **Comprehensive Testing**: 74 new tests (~85% coverage) - 35 unit, 22 integration, 17 command tests
- **Backward Compatibility**: MCPClient and MarkdownParser deprecated but maintained

### Fixed (October 4, 2025 - Critical Bug Fixes)

#### 🐛 MCP Server Bug Fixes

- **Batch Update Handler** (CRITICAL): Fixed schema mismatch in `gorev_batch_update`
  - Changed from nested format `{id: "x", updates: {durum: "y"}}` to flat format `{id: "x", durum: "y"}`
  - Now correctly processes all update fields without "Geçerli güncelleme bulunamadı" error
  - Enhanced error reporting with detailed success/failure counts
  - File: `internal/mcp/handlers.go:2134-2194`

- **File Watching Persistence** (HIGH): Implemented database persistence for file watches
  - Added 4 new database methods: `GorevDosyaYoluEkle`, `GorevDosyaYoluSil`, `GorevDosyaYollariGetir`, `DosyaYoluGorevleriGetir`
  - Implemented `loadFromDatabase()` to restore file watches on server startup
  - File watches now survive server restarts (previously lost with in-memory-only storage)
  - Added nil database check for test compatibility
  - Files: `internal/gorev/veri_yonetici.go` (+268 lines), `internal/gorev/file_watcher.go` (+79 lines)

- **Filter Profile Display** (MEDIUM): Enhanced profile list output
  - Now shows complete profile information in detailed markdown format
  - Includes: ID, name, description, default status, use count, all filter criteria
  - Previously only showed minimal text output
  - File: `internal/mcp/handlers.go:3117-3196`

#### 📚 Documentation Updates

- **MCP Tools Documentation**: Fixed batch_update examples in all documentation files
  - Updated Turkish docs: `docs/tr/mcp-araclari-ai.md`
  - Updated English docs: `docs/api/MCP_TOOLS_REFERENCE.md`
  - Corrected format from nested to flat structure

#### ✅ Test Improvements

- Added comprehensive test helpers: `internal/testing/helpers_test.go` (+107 lines)
- Added i18n test coverage: `internal/i18n/helpers_test.go` (+173 lines)
- All FileWatcher tests passing (15/15)
- All BatchUpdate tests passing (4/4)
- Maintained ~71% backend test coverage

### Technical Details

#### New Dependencies (gorev-mcpserver)

```text
github.com/gofiber/fiber/v2 v2.52.5
github.com/gofiber/cors/v2 v2.2.2
```

#### New Dependencies (gorev-vscode)

```text
axios ^1.7.9            # HTTP client for REST API
axios-mock-adapter ^2.1.0  # HTTP mocking for tests
```

#### New Packages and Modules

- `gorev-mcpserver/internal/api/` - Complete REST API server implementation
  - `handlers.go` - HTTP request handlers for all endpoints
  - `router.go` - Route definitions and middleware setup
  - `middleware.go` - CORS, logging, error handling middleware
- `gorev-web/` - Full-featured React + TypeScript web application
  - `src/components/` - Reusable UI components
  - `src/api/` - API client with React Query integration
  - `src/contexts/` - React context providers (language, etc.)
  - `src/types/` - TypeScript type definitions
  - `public/` - Static assets
- `gorev-vscode/src/api/` - REST API client for VS Code extension
  - `client.ts` - ApiClient class with 30+ endpoint methods
  - `types.ts` - TypeScript interfaces for API responses
- `gorev-vscode/src/interfaces/` - Unified interfaces
  - `client.ts` - ClientInterface for MCP/API compatibility
- `gorev-vscode/test/` - Comprehensive test suite
  - `unit/apiClient.test.js` - 35 unit tests for API client
  - `integration/apiProviders.test.js` - 22 integration tests for providers
  - `integration/apiCommands.test.js` - 17 integration tests for commands

#### Testing and Validation

- ✅ Web UI manually tested with Chrome DevTools MCP integration
- ✅ Subtask creation, display, and expand/collapse verified
- ✅ Dependency relationships confirmed working with visual indicators
- ✅ Project task counts accurately calculated and displayed
- ✅ All REST API endpoints responding correctly
- ✅ Template-based task creation workflow validated
- ✅ Real-time updates and filtering working as expected
- ✅ **VS Code Extension API Tests**: 74 new tests (~85% coverage)
  - 35 unit tests for API client (all methods, error handling)
  - 22 integration tests for providers (data loading, refresh, errors)
  - 17 integration tests for commands (user interactions, error scenarios)
- ✅ **TypeScript Compilation**: 0 errors (from 11 errors)

#### Development Setup

- **Web UI Dev Server**: `npm run dev` in gorev-web/ (runs on http://localhost:5001)
- **API Server**: `./gorev serve --api-port 5082` (runs on http://localhost:5082)
- **Concurrent Development**: Both servers can run simultaneously for full-stack development

### Breaking Changes

None - All changes are additive. Existing functionality remains unchanged.

### Migration Notes

#### For End Users

- No migration required - all changes are backward compatible
- Web UI is an optional interface alongside MCP and VS Code extension
- All three interfaces (MCP, VS Code, Web) share the same database and backend
- VS Code extension automatically uses REST API when available, falls back to MCP

#### For Developers

- **VS Code Extension**: MCPClient and MarkdownParser marked as `@deprecated`
  - Will be removed in v0.18.0
  - Use `ApiClient` from `src/api/client.ts` instead
  - Update dependencies to accept `ClientInterface` instead of concrete `MCPClient`
- **MCP Server**: No changes to existing MCP tools
  - REST API is additive, does not affect MCP functionality
  - Both protocols can run simultaneously

---


## [v0.15.24] - 2025-09-28

### Added

- **MCP Registry Integration**: Complete automated publishing to MCP Registry
  - **New File**: `server.json` - Official MCP Registry configuration file
  - **Schema Compliance**: Full validation against MCP Registry schema
  - **GitHub Actions**: Automated MCP Registry publishing workflow with OIDC authentication
  - **Package Enhancement**: Added `mcpName` field to NPM package.json for registry validation
  - **Discovery**: Server now discoverable in MCP-compatible tools via registry
  - **Dual Deployment**: Supports both NPM package and Docker deployment methods
  - **Enhanced Release Process**: Integrated MCP publishing into release automation

- **Enhanced Test Coverage**: Comprehensive test suite expansion
  - **New Test Files**:
    - `gorev-mcpserver/cmd/gorev/main_test.go` - CLI command testing
    - `gorev-mcpserver/internal/mcp/tool_helpers_test.go` - MCP tool validation testing
    - `gorev-mcpserver/test/mcp_server_integration_test.go` - Full MCP server integration tests
  - **Improved Coverage**: Enhanced test coverage for `ide_detector_test.go` and `veri_yonetici_test.go`
  - **Quality Assurance**: Strengthened reliability and maintainability

### Changed

- **Documentation Optimization**: CLAUDE.md size reduced by 76% while preserving critical information
- **Release Automation**: Enhanced `.claude/commands/release.md` with MCP Registry publishing steps
- **GitHub Workflow**: Extended CI/CD pipeline with comprehensive MCP Registry integration
- **Version Management**: Synchronized version handling across server.json, package.json, and Makefile

### Fixed

- **Database Compatibility**: Resolved SQLite compatibility issues across different environments
- **VS Code Extension**: Fixed infinite loop protection and auto-refresh stability issues
- **Test Reliability**: Enhanced test stability and coverage accuracy

### Security

- **OIDC Authentication**: Secure GitHub Actions integration for MCP Registry publishing
- **Schema Validation**: Automated validation against official MCP Registry schema


## [v0.15.23] - 2025-09-22

### Fixed

- **Critical Task Listing Bug**: Fixed incorrect total task count in `gorev_listele` MCP handler
  - **Problem**: API showed 18 tasks instead of actual 20 tasks in database
  - **Root Cause**: Pagination logic only counted root tasks (parent_id empty), excluding subtasks
  - **Solution**: Updated handlers.go to use `toplamGorevSayisi` (all tasks) instead of `toplamRootGorevSayisi`
  - **Changed Lines**: handlers.go:484, 487, 490 - fixed task count calculations
  - **User Impact**: API now correctly displays total task count including subtasks
  - **Affected Components**: MCP server `gorev_listele` handler


## [v0.15.22] - 2025-09-21

### Changed

- **Version Synchronization**: Updated all components to v0.15.22 for consistency
  - **gorev-mcpserver**: v0.15.20 → v0.15.22
  - **gorev-npm**: v0.15.20 → v0.15.22
  - **gorev-vscode**: v0.15.21 → v0.15.22
  - **VSIX Package**: Created gorev-vscode-0.15.22.vsix (325.75 KB, 147 files)

### Fixed

- **Critical i18n System Enhancement**: Fixed remaining untranslated keys for NPX package environments
  - **Root Cause**: Missing `error.noArguments` and `error.parameterRequired` keys in locale files
  - **Solution**: Added missing error keys to both Turkish and English locale files
  - **Implementation**: Updated embedded locale system with missing keys for NPX compatibility
  - **Fallback Enhancement**: Added fallback strings in handlers for all error keys
  - **User Impact**: Complete i18n coverage ensures robust operation across all deployment methods
  - **Affected Components**: MCP server, NPX package, VS Code extension


## [v0.15.20] - 2025-09-21

### Added

- **Linux ARM64 Support**: Added native binary support for ARM64 Linux platforms
  - **New Binary**: `gorev-npm/binaries/linux-arm64/gorev` for Raspberry Pi and ARM64 servers
  - **Cross-platform Build**: Complete multi-architecture support (Windows x64, macOS x64/ARM64, Linux x64/ARM64)
  - **NPM Package**: Automatic platform detection and binary download

### Changed

- **Version Update**: NPM package version bumped to v0.15.20 for proper semver tracking

### Fixed

- **Migration State Repair**: Fixed "table already exists" errors in NPX package environments
  - **Root Cause**: Existing databases had tables but missing migration state records
  - **Solution**: Added `repairMigrationStateIfNeeded()` function to auto-detect and repair migration state
  - **Implementation**: Checks for existing core tables (`projeler`, `gorevler`, `baglantilar`) and
    reconstructs migration history
  - **Safety**: Non-destructive repair that only adds missing migration records
  - **User Impact**: NPX package now works seamlessly with existing databases


## [v0.15.19] - 2025-09-21

### Fixed

- **Critical VS Code Extension Bug**: Fixed task dependency display issue where dependencies weren't showing in VS Code extension
  - **MCP Server Fix**: Expanded dependency type support in `handlers.go` to include "blocker" and "depends_on" types
    alongside "onceki"
  - **Parser Enhancement**: Fixed VS Code markdown parser format detection for mixed format with emoji status
    icons (⏳, 🔄, ✅)
  - **Regex Update**: Updated legacy parser regex to support both emoji and text status formats
  - **Priority Support**: Added support for priority letters (Y, O, D) in addition to Turkish text priorities
  - **Result**: All 8 tasks now display with real UUIDs (no fallback IDs) and dependencies show correctly
- **Localization**: Added missing i18n keys for better consistency in Turkish and English interfaces


## [v0.15.8] - 2025-09-20

### Added

- **Windows Support**: Complete Windows binary support with .exe packaging
- **Multi-Architecture macOS**: Support for both Intel (amd64) and Apple Silicon (arm64) Macs
- **Automated Checksums**: SHA256 checksum generation for all release artifacts

### Changed

- **Version Standardization**: Standardized versions across all components to v0.15.8
- **Build System Improvements**: Enhanced cross-platform build process
- **Release Process**: Automated release artifact generation and publishing

### Fixed

- **Build Script Issues**: Fixed truncated build scripts and improved reliability
- **Version Consistency**: Ensured all components use consistent version numbering


## [v0.15.5] - 2025-09-18

### Added

- **Embedded Migrations Architecture**: Complete migration embedding system
  - New `cmd/gorev/migrations_embed.go` with embedded filesystem support
  - `YeniVeriYoneticiWithEmbeddedMigrations()` function for embedded FS support
  - `migrateDBWithFS()` extracts embedded migrations to temporary directory
  - `createVeriYonetici()` unified helper with embedded/filesystem fallback
  - All template commands updated to use embedded migrations

### Changed

- **Binary Size**: Slight increase due to embedded migration files
- **Performance**: Temporary directory extraction during first migration

### Fixed

- **Critical NPX Fix**: Resolved "error.dataManagerInit" issue in NPX package environments
  - NPX package couldn't find migration files, causing database initialization failures
  - Embedded all migration files directly into Go binary using `//go:embed`
  - NPX package now works without GOREV_ROOT environment variable

### Technical

- Maintains backward compatibility with existing filesystem migrations
- Enhanced `internal/gorev/veri_yonetici.go` with embed.FS support
- Updated package versions: gorev-mcpserver v0.15.5, gorev-npm 0.15.5


## [v0.15.4] - 2025-09-18

### 🚀 Features

- **NPX Easy Installation System** - Complete NPM package distribution for effortless setup
  - **@mehmetsenol/gorev-mcp-server Package**: New NPM package enabling `npx @mehmetsenol/gorev-mcp-server@latest` usage
  - **Cross-Platform Binary Support**: Automatic binary download for Windows, macOS, Linux (amd64/arm64)
  - **Zero Installation Setup**: Users can run Gorev without manual binary installation steps
  - **Simple MCP Configuration**: Easy addition to `mcp.json` with `"command": "npx", "args": ["@mehmetsenol/gorev-mcp-server@latest"]`
  - **GitHub Actions Pipeline**: Automated NPM publishing with multi-platform binary builds
  - **Platform Detection**: Intelligent platform and architecture detection for correct binary selection
  - **Fallback Mechanisms**: Robust error handling and fallback to latest releases

### 🔧 Implementation

- **gorev-npm Module**: Complete NPM wrapper package structure
  - `package.json`: NPM package configuration with cross-platform support
  - `index.js`: Platform detection and binary wrapper with stdio passthrough
  - `postinstall.js`: Automatic binary download from GitHub releases
  - `bin/gorev-mcp`: Executable entry point for NPX usage
- **CI/CD Enhancement**: Multi-stage GitHub Actions workflow
  - Cross-platform binary building (Windows, macOS, Linux)
  - NPM package testing on multiple Node.js versions
  - Automated NPM publishing with artifact management
  - Release automation with GitHub releases

### 🔧 VS Code Extension NPX Integration (v0.6.11)

- **New Server Mode Configuration**: Added `gorev.serverMode` setting ("npx" | "binary")
- **NPX Mode as Default**: Zero-installation setup for users
- **MCP Client Enhancement**: Automatic NPX vs binary mode detection
- **Smart Path Validation**: Server path only required for binary mode
- **Localization Support**: Turkish/English messages for NPX configuration
- **User Experience**: Eliminates need for manual binary installation

### 📚 Documentation

- **Installation Guides Updated**: Both Turkish and English README files updated
  - Added NPX installation as the primary, recommended method
  - Comprehensive MCP configuration examples for Claude Desktop, VS Code, Cursor
  - Platform-specific installation paths and configuration locations
- **CLAUDE.md Enhancement**: Added NPM package development commands and architecture

### 🎯 User Experience

- **Windows Users**: Eliminates complex installation steps and PATH configuration
- **MCP Clients**: Universal compatibility with single configuration format
- **Developers**: Easy testing with `npx @mehmetsenol/gorev-mcp-server@latest --help`
- **CI/CD**: Simple integration without binary management complexity

### 🚀 Added - NPX Integration

- **NPX Easy Installation**: Zero-config setup via `npx @mehmetsenol/gorev-mcp-server@latest`
- **NPM Package Wrapper**: @mehmetsenol/gorev-mcp-server with automatic binary downloads
- **Cross-platform Support**: Windows/macOS/Linux, AMD64/ARM64 architecture support
- **GitHub Actions CI/CD**: Automated NPM publishing pipeline

### 🎨 Added - VS Code Extension NPX Mode

- **serverMode Configuration**: NPX as default mode (npx/binary options)
- **Smart MCP Client**: Automatic command/args selection based on server mode
- **Backward Compatibility**: Full support for existing binary installations
- **Version 0.6.11**: Enhanced NPX integration with localization updates

### 📚 Added - Comprehensive Documentation

- **Turkish Documentation Suite**: Complete Turkish docs (`kurulum.md`, `kullanim.md`, `mcp-araclari.md`)
- **Documentation Standardization**: All docs updated to v0.15.4
- **NPX Installation Guides**: Updated installation instructions for all MCP clients
- **Go Version Standardization**: Updated to Go 1.23+ across all documentation

### 🔧 Changed

- **Installation Methods**: NPX as primary installation method
- **VS Code Extension Default**: NPX mode as default server configuration
- **Documentation Structure**: Enhanced organization with Turkish localization
- **Test Coverage Reporting**: Updated from 84.6% to 90%+ in documentation

### 🐛 Fixed

- **PowerShell Syntax**: Fixed install.ps1 syntax error with VERSION variable
- **Documentation Versions**: Standardized version references across all files
- **MCP Tools Count**: Consistent 48 tools reference across documentation


## [v0.15.3] - 2025-09-18

### 🔧 Fixed

- **VS Code Extension Dependency Display** - Critical fix for dependency visualization in VS Code extension
  - **Root Cause**: MCP handlers (`gorev_listele`, `gorev_detay`) were not including dependency count information in
    markdown output
  - **Solution**: Enhanced `GorevListele` and `GorevDetay` handlers to include dependency information using
    `gorevBagimlilikBilgisi` helper
  - **Impact**: VS Code extension now displays 🔒/🔓 icons, dependency counts, and proper task blocking indicators
  - **Fields**: Now properly transmits `bagimli_gorev_sayisi`, `tamamlanmamis_bagimlilik_sayisi`, `bu_goreve_bagimli_sayisi`
- **Compilation Fix** - Resolved missing `log` import in `export_import.go`
  - Fixed build failure due to undefined log package in import/export logging statements

### 🧪 Tests

- **Enhanced Test Coverage** - Added comprehensive dependency parsing tests
  - New MarkdownParser tests for task list dependency parsing
  - New MarkdownParser tests for task detail dependency parsing
  - Validates proper extraction of all dependency count fields

### 🛡️ Quality Assurance

- **Rule 15 Compliance** - Complete root cause analysis without workarounds
- **Architecture Reuse** - Leveraged existing dependency calculation infrastructure
- **Regression Prevention** - Comprehensive test coverage added


## [v0.15.2] - 2025-09-18

### 🔧 Fixed

- **Import/Export System Logging** - Fixed logging inconsistencies in data import/export operations
  - Replaced `fmt.Printf` with `log.Printf` for proper log formatting
  - Added detailed import conflict logging with task IDs and resolution strategies
  - Enhanced error logging for failed task creation during import
  - Fixed task-tag association and dependency creation log messages
- **AI Interaction Error Handling** - Improved file watcher AI interaction error reporting
  - Fixed AI interaction save error message to use proper i18n key `error.interactionSaveFailed`
  - Enhanced error context for file change interaction recording
- **VS Code Extension Duplicate Task Handling** - Resolved duplicate task display issues
  - Added `removeDuplicateTasks()` method to filter duplicate tasks by ID
  - Implemented intelligent duplicate resolution keeping most recently updated tasks
  - Enhanced task loading with automatic duplicate filtering
  - Added debug logging for duplicate detection and removal

### 🛡️ Security & Quality

- **Rule 15 Compliance** - All fixes maintain zero technical debt approach
- **Logging Standardization** - Consistent logging patterns across all modules
- **Error Message Localization** - Proper i18n integration for user-facing error messages


## [v0.15.0] - 2025-09-17

### ✨ Added

- **Advanced Search and Filtering System** - Major new feature
  - FTS5 full-text search with SQLite virtual tables for high-performance searching
  - 6 new MCP tools: `gorev_search_advanced`, `gorev_search_suggestions`, `gorev_search_history`,
    `gorev_filter_profile_save`, `gorev_filter_profile_load`, `gorev_filter_profile_list`
  - Fuzzy string matching using Levenshtein distance algorithm
  - NLP integration for intelligent query parsing
  - Thread-safe concurrent access with comprehensive error handling
  - Filter profile management system for saved search combinations
  - Search history tracking with analytics
- **VirtualBox Linux VM Setup Scripts** - Complete development environment automation
  - 7 comprehensive setup scripts for Ubuntu/Debian/Fedora/CentOS
  - Modular design with error handling and comprehensive logging
  - Automated Go, Node.js, VS Code installation
  - Project building, testing, and extension compilation
  - Debug tools and troubleshooting helpers
- **Database Migration 000010** - FTS5 search infrastructure
  - `gorevler_fts` virtual table for full-text search
  - `filter_profiles` table for saved filter combinations
  - `search_history` table for search analytics

### 🔧 Fixed

- **MCP Schema Validation Error** - Fixed missing `items` property in `gorev_batch_update` tool array schema
- **Localization Compliance** - Added 30+ new i18n keys for search functionality
- **Thread Safety** - Enhanced SearchEngine and FilterProfileManager with proper mutex protection

### 📚 Changed

- **Tool Count Update** - Updated from 31 to 42 MCP tools in documentation
- **Version Bump** - Updated to v0.15.0 across all project files
- **Documentation** - Enhanced README.md with advanced search features
- **ROADMAP** - Marked Advanced Search as completed

### 🏗️ Technical

- New packages: `internal/gorev/search_engine.go`, `internal/gorev/filter_profile_manager.go`
- Comprehensive test coverage: `search_engine_test.go`, `filter_profile_manager_test.go`, `search_integration_test.go`
- Enhanced error handling with proper i18n message formatting
- SQLite FTS5 integration with content synchronization triggers


## [v0.14.2] - 2025-09-14

### Added

- **Complete Workspace Database Support**: Project-specific database functionality without VS Code dependency
  - Automatic workspace detection: Server detects `.gorev/gorev.db` in current directory and parent directories
  - New `gorev init` CLI command: Initialize workspace (`gorev init`) or global (`gorev init --global`) databases
  - Database path logging: Server logs which database file is being used on startup
  - MCP client agnostic: Works with Claude Desktop, Cursor, Windsurf, and any MCP-compatible client
- **VS Code Extension Enhancements**: Smart database mode selection with visual indicators
  - New configuration: `gorev.databaseMode` replaces `gorev.databasePath` (auto/workspace/global modes)
  - Status bar indicator: Shows current database mode (📁 Workspace / 🌐 Global) with path tooltip
  - New commands: "Initialize Workspace Database" and "Switch Database Mode"
  - Auto-detection: Extension automatically detects workspace databases and switches modes

### Changed

- Database priority logic enhanced with comprehensive fallback system:
  1. `GOREV_DB_PATH` environment variable (any MCP client can set this)
  2. Current directory `.gorev/gorev.db`
  3. Parent directories `.gorev/gorev.db` (monorepo support)
  4. User home `~/.gorev/gorev.db` (global)
  5. Standard fallback locations
- `getDatabasePath()` comment updated to reflect MCP client agnostic nature
- Server version updated to v0.14.2

### Technical Details

- **Files Added**:
  - `gorev-vscode/src/commands/databaseCommands.ts`: New database management commands
- **Files Modified**:
  - `gorev-mcpserver/cmd/gorev/main.go`: Enhanced workspace detection, init command, logging
  - `gorev-vscode/package.json`: New database mode configuration and commands
  - `gorev-vscode/src/mcp/client.ts`: Workspace database detection and mode switching
  - `gorev-vscode/src/ui/statusBar.ts`: Database mode visual indicator
  - `gorev-vscode/src/extension.ts`: Database mode event handling
  - `gorev-vscode/src/utils/constants.ts`: New command constants
  - All localization files: Database mode translations (TR/EN)
- **Documentation**: CLAUDE.md updated with comprehensive v0.14.2 feature documentation

### Usage Scenarios

- **Single Project**: Auto-detects `.gorev/gorev.db`
- **Monorepo**: Each package can have its own `.gorev/` directory
- **Global Mode**: Shared database across all projects
- **VS Code-Free**: Full functionality without VS Code extension


## [v0.14.1] - 2025-09-14

### Added

- **VS Code Extension Database Path Configuration**: Users can now specify a custom database file path in VS Code
  extension settings
  - New configuration setting: `gorev.databasePath` in VS Code extension settings
  - Server enhancement: Added `GOREV_DB_PATH` environment variable support with priority over automatic detection
  - Automatic directory creation for custom database paths
  - Full localization support (Turkish and English) for new configuration option

### Changed

- `getDatabasePath()` function now prioritizes `GOREV_DB_PATH` environment variable as first choice for database location
- VS Code extension MCP client enhanced to read database path configuration and set appropriate environment variables

### Technical Details

- **Files Modified**:
  - `gorev-mcpserver/cmd/gorev/main.go`: Enhanced database path detection logic with environment variable support
  - `gorev-vscode/package.json`: Added `gorev.databasePath` configuration property
  - `gorev-vscode/src/mcp/client.ts`: Added configuration reading and `GOREV_DB_PATH` environment variable setting
  - `gorev-vscode/l10n/bundle.l10n*.json`: Added `config.databasePath` localization keys
- **Backward Compatibility**: Maintains existing database location logic as fallback when custom path is not configured
- **Rule 15 Compliance**: Complete implementation without workarounds or technical shortcuts


## [v0.14.0] - 2025-09-13

### Added

- Thread safety enhancement with comprehensive mutex protection
- 8 new test suites for 90%+ coverage expansion
- Performance optimizations: 30% faster startup
- Enhanced NLP processor with improved AI interactions
- Auto state manager with better file system integration

### Fixed

- Race conditions in AI Context Manager
- File system integration issues in auto state manager
- NLP processor error handling edge cases
- Auto state manager state transition reliability
- TypeScript compilation errors in VS Code extension

### Performance

- 15-20% memory footprint reduction
- 30% faster application startup
- Optimized database queries and connections
- Enhanced concurrent access patterns

### Security

- 100% production-ready security audit compliance
- Enhanced defensive programming patterns
- Improved error handling without information leakage

### Changed  

- Modernized string handling across all modules
- Standardized error handling patterns with proper context
- Improved resource management and cleanup patterns
- Updated testing infrastructure to eliminate duplicate patterns


## [v0.13.1] - 2025-09-04 - Test Infrastructure Standardization

### Added

- **New Testing Package**: `internal/testing/helpers.go` with standardized test infrastructure
  - `TestDatabaseConfig` `struct` for unified database configuration
  - `SetupTestEnvironmentWithConfig()` centralized helper function
  - `DefaultTestDatabaseConfig()` with sensible defaults
  - Support for memory DB, temp files, custom paths, migrations, templates, i18n

### Changed

- **Test Infrastructure Modernization**: Migrated 50+ duplicate patterns to standardized helpers
  - `handlers_test.go`: 30+ pattern migrations across template and performance tests
  - `integration_test.go`: 11 comprehensive test function migrations  
  - `server_coverage_test.go`: 7 patterns with various database configurations
  - `concurrency_test.go`: Concurrent testing patterns standardized
  - `handlers_edge_cases_test.go`: Complex scenarios including read-only database tests
- **Code Quality**: Net -17 lines despite adding comprehensive infrastructure
- **Import Cleanup**: Removed unused imports from test files

### Fixed

- **i18n Key Corrections**: Fixed incorrect error.* prefixes
  - `parentTaskNotFound` instead of `error.parentTaskNotFound`
  - `circularDependency` instead of `error.circularDependency`
- **Test Expectations**: Updated format expectations to match current markdown output
- **Tool List**: Added missing `gorev_export` and `gorev_import` tools to server tests
- **Concurrency Tests**: Fixed database setup for concurrent testing scenarios

### Technical Details

- **98% Pattern Elimination**: YeniVeriYonetici duplicates reduced from 50+ to 1
- **40%+ Code Reduction**: Database setup boilerplate eliminated
- **Rule 15 Compliance**: Zero shortcuts, comprehensive solution
- **Zero Breaking Changes**: Internal refactoring with preserved functionality


## [0.12.0] - 2025-08-20 - VS Code Data Export/Import Integration

### Added

- **🎨 VS Code Extension v0.6.0 - Complete Data Export/Import Integration**
  - **4 New Commands**: Export Data, Import Data, Export Current View, Quick Export
  - **Multi-Step Export Dialog**: WebView-based 4-step export configuration wizard
  - **Multi-Step Import Wizard**: WebView-based 4-step import process with conflict resolution
  - **Progress Tracking**: Real-time progress reporting with VS Code progress API
  - **File Format Support**: JSON (structured) and CSV (tabular) export/import formats
  - **Advanced Filtering**: Project-specific filtering, date range support, data type selection
  - **Conflict Resolution**: Skip, overwrite, merge strategies with dry run preview
  - **70+ Localization Strings**: Complete Turkish/English localization for all export/import UI

- **🔧 MCP Server Enhancements**
  - **Template Alias System**: 9 memorable shortcuts (`bug`, `feature`, `research`, etc.)
  - **CLI Command**: `gorev template aliases` for easy discovery
  - **DRY Compliance**: Eliminated 700+ code duplication violations across 7 phases
  - **Enhanced Error Handling**: Improved i18n error messages and validation

### Changed

- **⚡ Performance & Quality Improvements**
  - **Thread-Safety**: Added comprehensive mutex protection to AI Context Manager
  - **Code Architecture**: Refactored handlers.go from 3,060 to 2,362 lines (-23% reduction)
  - **Test Coverage**: Enhanced VS Code extension to 100% test coverage
  - **Documentation Structure**: Optimized CLAUDE.md and enhanced user guides

### Fixed

- **🐛 Critical Fixes**
  - **Race Conditions**: Resolved AI context manager concurrency issues
  - **TypeScript Compilation**: Fixed ESLint and compilation errors in WSL environment
  - **Template Usage**: Complete migration from deprecated `gorev_olustur` to template-based creation

### Breaking Changes

- **🚨 Template System Mandatory**: All task creation must use `templateden_gorev_olustur` with templates
- **Deprecated Tool Removal**: `gorev_olustur` tool completely removed from MCP registry

### Technical Achievements

- **Complete Feature Integration**: VS Code extension now provides full visual interface for all MCP server
  export/import capabilities
- **Production-Ready UI**: WebView security, proper error handling, user experience optimization
- **Rule 15 Compliance**: Zero technical debt, comprehensive solution without shortcuts
- **Bilingual Excellence**: Consistent Turkish/English support across all components


## [0.11.1] - 2025-07-21 - Documentation Optimization Release

### Added

- **📚 Enhanced Documentation Structure**
  - Added `CLAUDE.en.md` - English version for international developers
  - Added `docs/DEVELOPMENT_HISTORY.md` - Complete project history archive
  - Added `docs/MCP_TOOLS_REFERENCE.md` - Detailed MCP tools documentation
  - Added "AI Assistant Documentation" section to README files

### Changed

- **🎯 CLAUDE.md Token Optimization**
  - Reduced from ~40KB to 8KB for Claude Code token efficiency
  - Restructured to focus on essential development guidance only
  - Moved detailed history and tool documentation to separate files
- **📖 Improved Cross-References**
  - Enhanced README.md and README.en.md with proper documentation links
  - Better navigation between Turkish and English documentation
  - Modular documentation structure for improved maintainability

### Technical Details

- Documentation restructuring improves Claude Code performance by reducing token usage
- Maintains complete information in separate, focused files
- No functional changes to codebase - documentation-only release


## [0.11.0] - 2025-07-21 - Full Internationalization Release

### Added

- **🌍 Complete MCP Server Internationalization**
  - Added `go-i18n/v2` library for professional internationalization support
  - **270+ strings converted** from hardcoded Turkish to internationalization system
  - Full Turkish (default) and English language support
  - Dynamic language switching without server restart
  - Language detection hierarchy: CLI flag → GOREV_LANG env → LANG env → Turkish default

### Changed

- **MCP Server** now fully internationalized with professional i18n system
- **Language preference** can be set via environment variables or CLI flags
- **User experience** enhanced for international users
- VS Code extension now supports both English and Turkish interfaces
- All hardcoded strings replaced with localized versions using vscode.l10n.t() API

### New Translation Infrastructure

- **`internal/i18n/manager.go`** - Complete translation management system
- **`locales/tr.json`** - 270+ Turkish translation keys with organized structure
- **`locales/en.json`** - Complete English translations matching Turkish functionality
- Template data support for dynamic values using {{.Variable}} syntax

### Files Internationalized

- **`internal/mcp/handlers.go`** - All 25 MCP tools with error messages and descriptions
- **`internal/gorev/is_yonetici.go`** - Business logic error messages (25+ strings)
- **`internal/gorev/template_yonetici.go`** - Template system messages (15+ strings)
- **`internal/gorev/veri_yonetici.go`** - Database operation errors (8+ strings)
- **`internal/gorev/ai_context_yonetici.go`** - AI context management messages (5+ strings)
- **`cmd/gorev/main.go`** - CLI command descriptions and help text
- **`cmd/gorev/mcp_commands.go`** - Debug command interfaces (10+ strings)

### Language Features

- **`--lang` CLI flag** for explicit language selection (tr, en)
- **`GOREV_LANG` environment variable** support for configuration
- **Automatic fallback** to system `LANG` environment variable
- All error messages, success messages, and UI text translated
- **Backward compatibility** - No breaking changes to existing Turkish interfaces

### VS Code Extension Updates (from previous release)

- **Bilingual Support (English/Turkish)** for VS Code Extension
  - Automatic language detection based on VS Code language setting
  - Complete localization of all UI strings (500+ translations)
  - Localized command palette, menus, and notifications
  - English and Turkish README files
  - Package.nls files for marketplace localization

### Technical Details

- Added dependencies: `go-i18n/v2 v2.6.0`, `golang.org/x/text v0.23.0`
- Maintains 100% backward compatibility
- No breaking changes to MCP tool APIs
- Ready for easy addition of more languages in the future


## [0.10.3] - 2025-07-18 - Test Infrastructure & Stability Release

### Added

- Enhanced MCP Debug System with CLI commands
- `gorev mcp list` - List all available MCP tools
- `gorev mcp call <tool> <args>` - Direct tool invocation for testing

### Changed

- VS Code Extension v0.4.6 published to marketplace
- Fixed TypeScript version compatibility issue (5.7.0 → 5.8.3)

- **Business Rules**
  - Tasks cannot be deleted if they have subtasks
  - Tasks cannot be completed unless all subtasks are completed
  - Moving a task to a different project moves all its subtasks
  - Subtasks inherit parent's project

### 🚀 Major Features

- **Circular Dependency Detection**: Added comprehensive task hierarchy circular dependency prevention
- **Enhanced Task Detail Display**: Parent task information now visible in task details (`GorevDetay`)
- **Active Project Auto-Setup**: Template-based task creation now automatically handles project context
- **Enterprise-Level Test Infrastructure**: Massive test coverage improvements across both modules

### 📊 Test Infrastructure Enhancement

- **MCP Server**: Coverage improved 66.0% → 84.6% (+18.6 percentage points)
  - 3 new comprehensive test files (2,334 lines)
  - `handlers_coverage_test.go` (1,525 lines) - complete MCP handler coverage
  - `handlers_hierarchy_test.go` (523 lines) - task hierarchy and pagination testing
  - `server_coverage_test.go` (286 lines) - MCP server infrastructure testing
- **VS Code Extension**: Coverage improved 55.6% → 100.0% (+44.4 percentage points)
  - 15 new unit test files (~3,000 lines)
  - Complete test coverage for all 36 source files
  - Advanced mock implementations for VS Code APIs

### 🔧 Bug Fixes & Enhancements

- Fixed circular dependency validation in task hierarchy operations
- Enhanced `GorevUstDegistir` with proper dependency checking
- Added "Üst Görev" field display in task detail view
- Improved test isolation to prevent cross-test interference
- Fixed template validation error messages
- Enhanced error handling with contextual Turkish messages

### 🛠️ Technical Improvements

- All tests migrated from deprecated `gorev_olustur` to template-based creation
- Table-driven tests following Go best practices
- Jest/Mocha patterns for TypeScript testing
- Comprehensive edge case testing: SQL injection, Unicode, concurrent access
- Performance benchmarking for bulk operations
- Production-ready test infrastructure

## MCP Server

### [0.10.1] - 2025-07-11

#### Fixed

- **Critical Pagination Bug**: Fixed duplicate task display issue where subtasks appeared both independently and under
  their parent
  - Changed pagination to only apply to root-level tasks
  - Subtasks now always appear with their parent task
  - Fixed infinite loop in VS Code when offset exceeded available tasks
  - Fixed task count display to show root tasks count instead of total

#### Changed

- **GorevListele Handler**: Completely rewritten pagination logic
  - Removed `paginatedGorevler` processing for all tasks
  - Now uses `kokGorevler` (root tasks only) for pagination
  - Removed orphan task checking that caused duplicates

### [0.10.0] - 2025-07-11

#### ⚠️ BREAKING CHANGES

- **Template Usage Now Mandatory**: Direct task creation via `gorev_olustur` is no longer supported
  - `gorev_olustur` handler now returns error message with migration instructions
  - All tasks must be created using `templateden_gorev_olustur` with appropriate templates
  - This ensures consistency, quality, and better structured task management

#### Added

- **5 New Enhanced Templates** for better task categorization:
  - `Bug Raporu v2` - Advanced bug reports with severity, steps, environment details
  - `Spike Araştırma` - Time-boxed research tasks with clear deliverables  
  - `Performans Sorunu` - Performance optimization tasks with metrics and targets
  - `Güvenlik Düzeltmesi` - Security vulnerability fixes with CVSS scoring
  - `Refactoring` - Code quality improvements with complexity metrics
- **Enhanced Template Validation**: Detailed error messages show missing required fields and examples
- **Comprehensive Test Coverage**: Added tests for deprecated handler and template workflow

#### Changed

- **GorevOlustur Handler**: Now deprecated with helpful error message guiding users to templates
- **Template System**: Enhanced with better validation and user-friendly error messages

#### Migration Guide

**Old Usage (No Longer Works):**

```bash
gorev_olustur baslik="Bug fix" aciklama="..." oncelik="yuksek"
```

**New Usage (Required):**

```bash
# 1. List available templates
template_listele

# 2. Create task from template  
templateden_gorev_olustur template_id='bug_report_v2' degerler={
  'baslik': 'Login bug',
  'aciklama': 'User cannot login',
  'modul': 'auth',
  'severity': 'high',
  ...
}
```

### [0.9.2] - 2025-07-10

#### Fixed

- **Enhanced Pagination to Show ALL Descendants**: Fixed critical issue where subtasks weren't displayed if their parent
  task wasn't in the current paginated set
  - Added `gorevHiyerarsiYazdirVeIsaretle` and `gorevHiyerarsiYazdirInternal` functions to track displayed tasks
  - Tasks without visible parents are now shown as root-level tasks
  - Ensures complete task hierarchy is always visible regardless of pagination boundaries

#### Added

- **MCP Debug CLI Commands**: New debugging tools for testing MCP functionality
  - `gorev mcp list` - Lists all available MCP tools
  - `gorev mcp call <tool> [params]` - Calls any MCP tool directly with parameters
  - `gorev mcp list-tasks`, `create-task`, `task-detail`, `projects` - Convenient shortcuts
  - Added `CallTool` method to Handlers for programmatic tool invocation
- **Enhanced Database Path Resolution**: Now checks `~/.gorev/gorev.db` first before relative paths

### [0.9.1] - 2025-07-09

#### Fixed

- **Critical Pagination Bug**: Fixed issue where pagination was counting all tasks (147) but only paginating through
  root tasks (38)
  - Second page (offset 100+) was returning empty responses
  - Now correctly paginates through all tasks including subtasks
  - VS Code extension now displays all tasks correctly

#### Changed

- Improved pagination logic in `GorevListele` handler to handle both root and subtasks
- Better task organization in paginated responses

### [0.9.0] - 2025-07-09

#### Added

- **AI Context Management & Automation System**
  - 6 new MCP tools for AI-optimized task management
  - Automatic state transitions when AI views tasks (beklemede → devam_ediyor)
  - Persistent AI context across sessions
  - Natural language query support for Turkish
  - Batch operations for efficient bulk updates
  - AI-optimized context summary dashboard

- **New MCP Tools**
  - `gorev_set_active` - Set and track active task with auto-state management
  - `gorev_get_active` - Get current active task with full details
  - `gorev_recent` - List recently interacted tasks (limit parameter)
  - `gorev_context_summary` - AI-optimized session overview with statistics
  - `gorev_batch_update` - Bulk update multiple tasks in single operation
  - `gorev_nlp_query` - Natural language task search (Turkish support)

- **Database Changes**
  - Added migration 000006 for AI context tables
  - New tables: `ai_interactions`, `ai_context`
  - New columns in `gorevler`: `last_ai_interaction`, `estimated_hours`, `actual_hours`
  - Tracking for AI interactions: viewed, created, updated, completed, set_active, bulk_operation

- **Code Architecture**
  - Added `internal/gorev/ai_context_yonetici.go` - AI context manager
  - Added `AIContextYonetici` field to MCP Handlers
  - Integrated auto-state management into `GorevDetay` handler
  - Added comprehensive unit tests (`ai_context_yonetici_test.go`)
  - Added integration tests (`handlers_ai_test.go`)

#### Changed

- `GorevDetay` now automatically transitions tasks from "beklemede" to "devam_ediyor" when viewed
- Updated total MCP tools count from 19 to 25
- Enhanced `is_yonetici.go` with `VeriYonetici()` method for AI context access

#### Documentation

- Updated CLAUDE.md with v0.9.0 features
- Updated ROADMAP.md with AI Context Management as priority 5
- Added comprehensive AI feature documentation

### [0.8.1] - 2025-07-09

#### Fixed

- Fixed token limit errors in MCP tools (`gorev_listele` and `proje_gorevleri` exceeding 25k tokens)
- Implemented pagination support with `limit` and `offset` parameters
- Optimized response formatting to reduce token usage by ~60%
  - Priority shown as Y/O/D instead of full words (yuksek/orta/dusuk)
  - Task details condensed to single line with pipe separators
  - Descriptions truncated to 100 chars, IDs to 8 chars
  - Removed empty fields and unnecessary newlines
  - Simplified section headers (removed ### markdown)
- Added response size estimation to prevent token limit errors
- Maximum response size set to 20K characters to stay under 25K token limit

#### Changed

- Updated MCP tool schemas for `gorev_listele` and `proje_gorevleri` to include pagination parameters

## VS Code Extension

### [0.4.0] - 2025-07-11

#### ⚠️ BREAKING CHANGES

- **Template Usage Now Mandatory**: Task creation commands now redirect to template wizard
  - `gorev.createTask` (Ctrl+Shift+G) now opens Template Wizard instead of direct creation dialog
  - `gorev.quickCreateTask` now opens Quick Template Selection instead of simple input
  - Direct task creation via deprecated `gorev_olustur` is no longer supported

#### Changed

- **Updated Task Creation Flow**: All task creation now uses template system for better consistency
- **Enhanced Error Handling**: Better user guidance when attempting deprecated operations
- **TestDataSeeder Modernization**: Development test data now uses template-based creation

#### Added

- **Breaking Change Documentation**: Comprehensive migration guide in README and CHANGELOG
- **Template System Integration**: Seamless integration with MCP server v0.10.0 template requirement

#### Migration Guide

**Old Workflow:**

1. Press `Ctrl+Shift+G` → Simple task creation dialog
2. Fill basic fields (title, description, priority)
3. Task created directly

**New Workflow:**

1. Press `Ctrl+Shift+G` → Template Wizard opens
2. Select appropriate template (Bug Report, Feature Request, etc.)
3. Fill template-specific required fields
4. Task created with consistent structure and quality

**Benefits:**

- **Better Quality**: Required fields prevent incomplete tasks
- **Consistency**: All tasks follow established patterns
- **Automation**: Template-based workflow automation
- **Reporting**: Better metrics and categorization

### [0.3.9] - 2025-07-10

#### Added

- **"Show All Projects" Toggle Feature**: Easy switching between viewing all tasks vs. active project only
  - New configuration: `gorev.treeView.showAllProjects` (default: true)
  - Keyboard shortcut: `Ctrl+Alt+P` / `Cmd+Alt+P` to toggle views
  - Visual indicator in status bar with globe/folder icon
  - New command: `gorev.toggleAllProjects`

#### Fixed

- **Enhanced Markdown Parser**: Better parsing of MCP server responses
  - Fixed parsing of Turkish priority names (düşük/orta/yüksek) alongside short forms (D/O/Y)
  - Better handling of tasks with emojis in titles
  - Improved subtask parsing with └─ prefix
  - Fixed "X adet" tag count format parsing
- **Filter Toolbar Improvements**:
  - Added "Tüm Projeler" toggle button to filter options
  - Fixed `clearAllFilters` to properly reset showAllProjects state
  - Visual feedback for active filter state

#### Changed

- Replaced console.log with Logger.debug for better debugging
- Template wizard now passes values as object instead of JSON string

### [0.3.4] - 2025-07-09

#### Added

- Added `gorev.pagination.pageSize` configuration option (default: 100)
- Extension now passes pagination parameters to MCP tools

#### Changed

- Updated `enhancedGorevTreeProvider` to use pagination when calling MCP tools

## VS Code Extension (continued)

### [0.3.3] - 2025-06-30

#### Fixed

- Fixed progress percentage display issue in task detail panel
- Circular progress chart percentage was not visible
- Implemented CSS overlay solution with absolute positioning
- Progress percentage now displays correctly in the center of the progress indicator
- Enhanced hierarchy progress parsing with more flexible pattern matching
- Added fallback calculation when server response doesn't include percentage
- Fixed potential NaN values in progress display with proper validation
- Fixed dependency section not showing in task detail panel when task has no dependencies
- Dependencies section now always visible with proper fallback messages
- Enhanced dependency information display with clear status indicators

### [0.3.2] - 2025-06-30

#### Added

- Enhanced TreeView with grouping, multi-select, and priority-based color coding
- Drag & Drop support for moving tasks, changing status, and creating dependencies
- Inline editing with F2/double-click, context menus, and date pickers
- Advanced filtering toolbar with search, filters, and saved profiles
- Rich task detail panel with markdown editor and dependency visualization
- Template wizard UI with multi-step interface and dynamic forms
- Hierarchical task display with tree structure
- Progress indicators showing subtask completion percentage

#### Fixed

- Fixed filter state persistence issue
- Fixed tag display when tasks created via CLI
- Fixed project task count showing as 0 in TreeView
- Fixed task detail panel UI issues in dark theme
- Fixed single-click task selection in TreeView

## MCP Server (continued)

### [0.8.0] - 2025-06-30

#### Added

- Implemented subtask system with unlimited hierarchy
  - Added `parent_id` column to tasks table with foreign key constraint
  - Created recursive CTE views for efficient hierarchy queries
  - New MCP tools:
    - `gorev_altgorev_olustur` - Create subtask under a parent task
    - `gorev_ust_degistir` - Move task to different parent or root
    - `gorev_hiyerarsi_goster` - Show complete task hierarchy with statistics
  - Circular dependency prevention
  - Parent task progress tracking based on subtask completion

- **VS Code Extension**
  - Hierarchical task display with tree structure
  - Progress indicators showing subtask completion percentage
  - Visual hierarchy with indentation and tree connectors


## [0.7.1] - 2025-06-30

### Added

- **Test Infrastructure**
  - MCP Server test coverage improved from 75.1% to 81.5%
  - VS Code Extension achieved 50.9% file coverage
  - Created comprehensive test suites for both components
  - Added test coverage analysis tools

- **VS Code Extension Features**
  - Enhanced TreeView with grouping, multi-select, and priority-based color coding
  - Drag & Drop support for moving tasks, changing status, and creating dependencies
  - Inline editing with F2/double-click, context menus, and date pickers
  - Advanced filtering toolbar with search, filters, and saved profiles
  - Rich task detail panel with markdown editor and dependency visualization
  - Template wizard UI with multi-step interface and dynamic forms

### Fixed

- **VS Code Extension**
  - Fixed filter state persistence issue
  - Added `clearFilters()` method to `EnhancedGorevTreeProvider`
  - Fixed `clearAllFilters()` in FilterToolbar to properly reset state
  - Added keyboard shortcut `Ctrl+Alt+R` / `Cmd+Alt+R` for quick filter clearing

## [0.7.0-beta.1] - 2025-06-30

- **MCP Server**
  - Fixed path resolution for database and migrations
  - Enhanced `GorevListele` and `ProjeGorevleri` handlers to include tags and due dates

- **VS Code Extension**
  - Fixed tag display when tasks created via CLI
  - Fixed project task count showing as 0 in TreeView
  - Fixed task detail panel UI issues in dark theme
  - Fixed single-click task selection in TreeView

### Removed

- Non-functional dependency graph feature


## [0.6.0] - 2025-06-29

### Added

- Task dependency system with `gorev_bagimlilik_ekle` tool
- Due dates functionality for tasks
- Enhanced filtering with date-based filters (urgent/overdue)


## [0.5.0] - 2025-06-29

### Added

- Task template system with predefined templates
- Tagging system for task categorization
- Database schema version control with golang-migrate
- New MCP tools:
  - `template_listele` - List available templates
  - `templateden_gorev_olustur` - Create tasks from templates

