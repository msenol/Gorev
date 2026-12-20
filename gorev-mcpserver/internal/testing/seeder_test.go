package testing

import (
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/gorev"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/msenol/gorev/internal/testing/fixtures"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewTestDataSeeder(t *testing.T) {
	isYonetici, cleanup := SetupTestEnvironmentBasic(t)
	defer cleanup()

	t.Run("with nil config uses defaults", func(t *testing.T) {
		seeder := NewTestDataSeeder(isYonetici, nil)
		require.NotNil(t, seeder)
		assert.Equal(t, "tr", seeder.config.Language)
		assert.True(t, seeder.config.IncludeSubtasks)
		assert.True(t, seeder.config.IncludeDeps)
		assert.False(t, seeder.config.Minimal)
	})

	t.Run("with custom config", func(t *testing.T) {
		config := &SeederConfig{
			Language:        "en",
			IncludeSubtasks: false,
			IncludeDeps:     false,
			Minimal:         true,
		}
		seeder := NewTestDataSeeder(isYonetici, config)
		require.NotNil(t, seeder)
		assert.Equal(t, "en", seeder.config.Language)
		assert.False(t, seeder.config.IncludeSubtasks)
		assert.False(t, seeder.config.IncludeDeps)
		assert.True(t, seeder.config.Minimal)
	})
}

func TestSeederSeedProjects(t *testing.T) {
	t.Run("creates full projects", func(t *testing.T) {
		isYonetici, cleanup := SetupTestEnvironmentBasic(t)
		defer cleanup()

		config := &SeederConfig{
			Language: "tr",
			Minimal:  false,
		}
		seeder := NewTestDataSeeder(isYonetici, config)

		projects, err := seeder.SeedProjects()
		require.NoError(t, err)
		assert.Len(t, projects, 3)

		// Verify project names
		assert.Equal(t, "Mobil Uygulama", projects[0].Name)
		assert.Equal(t, "Backend API", projects[1].Name)
		assert.Equal(t, "Web Dashboard", projects[2].Name)
	})

	t.Run("creates minimal project", func(t *testing.T) {
		isYonetici, cleanup := SetupTestEnvironmentBasic(t)
		defer cleanup()

		config := &SeederConfig{
			Language: "tr",
			Minimal:  true,
		}
		seeder := NewTestDataSeeder(isYonetici, config)

		projects, err := seeder.SeedProjects()
		require.NoError(t, err)
		assert.Len(t, projects, 1)
		assert.Equal(t, "Test Projesi", projects[0].Name)
	})

	t.Run("creates English projects", func(t *testing.T) {
		isYonetici, cleanup := SetupTestEnvironmentBasic(t)
		defer cleanup()

		// Initialize English i18n
		err := i18n.Initialize()
		require.NoError(t, err)

		config := &SeederConfig{
			Language: "en",
			Minimal:  false,
		}
		seeder := NewTestDataSeeder(isYonetici, config)

		projects, err := seeder.SeedProjects()
		require.NoError(t, err)
		assert.Len(t, projects, 3)

		// Verify English project names
		assert.Equal(t, "Mobile App", projects[0].Name)
		assert.Equal(t, "Backend API", projects[1].Name)
		assert.Equal(t, "Web Dashboard", projects[2].Name)
	})
}

func TestSeederSeedTasks(t *testing.T) {
	t.Run("creates full tasks", func(t *testing.T) {
		isYonetici, cleanup := SetupTestEnvironmentBasic(t)
		defer cleanup()

		config := &SeederConfig{
			Language: "tr",
			Minimal:  false,
		}
		seeder := NewTestDataSeeder(isYonetici, config)

		// First create projects
		projects, err := seeder.SeedProjects()
		require.NoError(t, err)

		// Then create tasks
		tasks, err := seeder.SeedTasks(projects)
		require.NoError(t, err)
		assert.Len(t, tasks, 15)

		// Verify status distribution
		statusCount := make(map[string]int)
		for _, task := range tasks {
			statusCount[task.Status]++
		}
		assert.Equal(t, 5, statusCount[constants.TaskStatusPending])
		assert.Equal(t, 4, statusCount[constants.TaskStatusInProgress])
		assert.Equal(t, 5, statusCount[constants.TaskStatusCompleted])
		assert.Equal(t, 1, statusCount[constants.TaskStatusCancelled])
	})

	t.Run("creates minimal tasks", func(t *testing.T) {
		isYonetici, cleanup := SetupTestEnvironmentBasic(t)
		defer cleanup()

		config := &SeederConfig{
			Language: "tr",
			Minimal:  true,
		}
		seeder := NewTestDataSeeder(isYonetici, config)

		// First create projects
		projects, err := seeder.SeedProjects()
		require.NoError(t, err)

		// Then create tasks
		tasks, err := seeder.SeedTasks(projects)
		require.NoError(t, err)
		assert.Len(t, tasks, 3)

		// Verify status distribution
		statusCount := make(map[string]int)
		for _, task := range tasks {
			statusCount[task.Status]++
		}
		assert.Equal(t, 1, statusCount[constants.TaskStatusPending])
		assert.Equal(t, 1, statusCount[constants.TaskStatusInProgress])
		assert.Equal(t, 1, statusCount[constants.TaskStatusCompleted])
	})
}

func TestSeederSeedSubtasks(t *testing.T) {
	t.Run("creates subtask hierarchy", func(t *testing.T) {
		isYonetici, cleanup := SetupTestEnvironmentBasic(t)
		defer cleanup()

		config := &SeederConfig{
			Language:        "tr",
			IncludeSubtasks: true,
			Minimal:         false,
		}
		seeder := NewTestDataSeeder(isYonetici, config)

		// First create projects and tasks
		projects, err := seeder.SeedProjects()
		require.NoError(t, err)

		tasks, err := seeder.SeedTasks(projects)
		require.NoError(t, err)

		// Then create subtasks
		subtasks, err := seeder.SeedSubtasks(tasks)
		require.NoError(t, err)
		assert.Greater(t, len(subtasks), 0)

		// Verify subtasks have parent IDs
		for _, subtask := range subtasks {
			assert.NotEmpty(t, subtask.ParentID, "subtask should have parent ID")
		}
	})
}

func TestSeederSeedDependencies(t *testing.T) {
	t.Run("creates dependencies", func(t *testing.T) {
		isYonetici, cleanup := SetupTestEnvironmentBasic(t)
		defer cleanup()

		config := &SeederConfig{
			Language:    "tr",
			IncludeDeps: true,
			Minimal:     false,
		}
		seeder := NewTestDataSeeder(isYonetici, config)

		// First create projects and tasks
		projects, err := seeder.SeedProjects()
		require.NoError(t, err)

		tasks, err := seeder.SeedTasks(projects)
		require.NoError(t, err)

		// Then create dependencies
		deps, err := seeder.SeedDependencies(tasks)
		require.NoError(t, err)
		require.Len(t, deps, len(fixtures.SampleDependencies))

		// Every sample link is stored the way it names its tasks: the task of its
		// source index is done first and the task of its target index waits for it.
		// An earlier seeder wrote the link the other way around
		ctx := context.Background()
		heldBack := 0
		for i, sample := range fixtures.SampleDependencies {
			doneFirst, waiting := tasks[sample.SourceIndex], tasks[sample.TargetIndex]

			links, err := isYonetici.VeriYonetici().BaglantilariGetir(ctx, waiting.ID)
			require.NoError(t, err)
			var holding []gorev.Baglanti
			for _, link := range links {
				if link.TargetID == waiting.ID {
					holding = append(holding, *link)
				}
			}
			require.Len(t, holding, 1, "sample link %d: the task that waits has one link that holds it back", i)
			assert.Equal(t, doneFirst.ID, holding[0].SourceID, "sample link %d: the task done first", i)
			assert.Equal(t, sample.Type, holding[0].ConnectionType, "sample link %d: the type", i)

			// The task waits for the tasks done first that are not completed
			var incomplete []string
			for _, other := range fixtures.SampleDependencies {
				if other.TargetIndex == sample.TargetIndex && fixtures.SampleTasks[other.SourceIndex].Status != constants.TaskStatusCompleted {
					incomplete = append(incomplete, tasks[other.SourceIndex].Title)
				}
			}
			canStart, waitingFor, err := isYonetici.GorevBagimliMi(ctx, waiting.ID)
			require.NoError(t, err)
			assert.Equal(t, incomplete, waitingFor, "sample link %d: what the task waits for", i)
			assert.Equal(t, len(incomplete) == 0, canStart, "sample link %d: whether the task can start", i)
			if !canStart {
				heldBack++
			}
		}
		assert.Positive(t, heldBack, "the sample data holds at least one task back")

		// The result names the links the way they are stored
		for i, dep := range deps {
			sample := fixtures.SampleDependencies[i]
			assert.Equal(t, DependencyResult{
				SourceID: tasks[sample.SourceIndex].ID,
				TargetID: tasks[sample.TargetIndex].ID,
				Type:     sample.Type,
			}, dep)
		}
	})
}

func TestSeederSeedAll(t *testing.T) {
	t.Run("seeds all data with full config", func(t *testing.T) {
		isYonetici, cleanup := SetupTestEnvironmentBasic(t)
		defer cleanup()

		config := &SeederConfig{
			Language:        "tr",
			IncludeSubtasks: true,
			IncludeDeps:     true,
			Minimal:         false,
		}
		seeder := NewTestDataSeeder(isYonetici, config)

		result, err := seeder.SeedAll()
		require.NoError(t, err)
		require.NotNil(t, result)

		// Verify counts
		assert.Len(t, result.Projects, 3)
		assert.Len(t, result.Tasks, 15)
		assert.Greater(t, len(result.Subtasks), 0)
		assert.Len(t, result.Dependencies, 3)
	})

	t.Run("seeds minimal data", func(t *testing.T) {
		isYonetici, cleanup := SetupTestEnvironmentBasic(t)
		defer cleanup()

		config := &SeederConfig{
			Language:        "tr",
			IncludeSubtasks: true,
			IncludeDeps:     true,
			Minimal:         true,
		}
		seeder := NewTestDataSeeder(isYonetici, config)

		result, err := seeder.SeedAll()
		require.NoError(t, err)
		require.NotNil(t, result)

		// Verify minimal counts
		assert.Len(t, result.Projects, 1)
		assert.Len(t, result.Tasks, 3)
		assert.Len(t, result.Subtasks, 0)     // Minimal mode skips subtasks
		assert.Len(t, result.Dependencies, 0) // Minimal mode skips dependencies
	})

	t.Run("sets first project as active", func(t *testing.T) {
		isYonetici, cleanup := SetupTestEnvironmentBasic(t)
		defer cleanup()

		config := &SeederConfig{
			Language: "tr",
			Minimal:  true,
		}
		seeder := NewTestDataSeeder(isYonetici, config)

		result, err := seeder.SeedAll()
		require.NoError(t, err)
		require.NotNil(t, result)

		// Check active project is set
		ctx := context.Background()
		activeProje, err := isYonetici.AktifProjeGetir(ctx)
		require.NoError(t, err)
		require.NotNil(t, activeProje)
		assert.Equal(t, result.Projects[0].ID, activeProje.ID)
	})
}

// oneDatabaseEnvironment is an environment whose pool holds one connection:
// every query sees the same in-memory database, so a trigger of the test
// reaches every write. Without the pin, a connection of its own would get a
// database of its own
func oneDatabaseEnvironment(t *testing.T) (*gorev.IsYonetici, func()) {
	t.Helper()
	isYonetici, cleanup := SetupTestEnvironmentBasic(t)
	db, err := isYonetici.VeriYonetici().GetDB()
	require.NoError(t, err)
	db.SetMaxOpenConns(1)
	return isYonetici, cleanup
}

// refusal is what a trigger of the test says when it refuses a write
const refusal = "refused by the test"

// refuseWritesTo makes every write of a kind to a table fail, through a trigger
// that aborts it: the seeder then fails at the step that writes there, and
// nowhere before
func refuseWritesTo(t *testing.T, isYonetici *gorev.IsYonetici, kind, table string) {
	t.Helper()
	db, err := isYonetici.VeriYonetici().GetDB()
	require.NoError(t, err)
	_, err = db.Exec("CREATE TRIGGER refused BEFORE " + kind + " ON " + table +
		" BEGIN SELECT RAISE(ABORT, '" + refusal + "'); END")
	require.NoError(t, err)
}

// refusedByTheTest checks that err is what the data layer says of a write the
// test refused. The data layer embeds the cause in its message
func refusedByTheTest(t *testing.T, err error) {
	t.Helper()
	require.Error(t, err)
	assert.ErrorContains(t, err, refusal)
}

// stdoutOf runs a function and returns what it wrote to stdout
func stdoutOf(t *testing.T, run func()) string {
	t.Helper()
	reader, writer, err := os.Pipe()
	require.NoError(t, err)
	original := os.Stdout
	os.Stdout = writer
	defer func() { os.Stdout = original }()

	written := make(chan string)
	go func() {
		data, _ := io.ReadAll(reader)
		written <- string(data)
	}()
	run()
	require.NoError(t, writer.Close())
	return <-written
}

// TestSeederFailuresAreNamed pins how the seeder names a failure, in the
// language of the process: the step that failed, around the error of the data
// layer, which stays reachable. A write refused by a trigger of the test makes
// the data layer fail at the step that writes the table; the sample data that
// names a task that is not there fails before any
func TestSeederFailuresAreNamed(t *testing.T) {
	InTheLanguages(t, func(t *testing.T) {
		t.Run("a project cannot be created", func(t *testing.T) {
			isYonetici, cleanup := oneDatabaseEnvironment(t)
			defer cleanup()
			refuseWritesTo(t, isYonetici, "INSERT", "projeler")

			_, err := NewTestDataSeeder(isYonetici, DefaultSeederConfig()).SeedAll()

			refusedByTheTest(t, CauseOf(t, CauseOf(t, err, i18n.T("error.seedProjectsFailed")),
				i18n.T("error.seedProjectCreateFailed", map[string]interface{}{"Name": fixtures.SampleProjects[0].NameTR})))
		})

		// The step inside the creation of a task, under the two messages that name it
		insideTaskCause := func(t *testing.T, err error, key string) error {
			return CauseOf(t, CauseOf(t, CauseOf(t, err, i18n.T("error.seedTasksFailed")),
				i18n.T("error.seedTaskCreateFailed", map[string]interface{}{"Title": fixtures.SampleTasks[0].Values["title"]})), i18n.T(key))
		}

		t.Run("a task cannot be saved", func(t *testing.T) {
			isYonetici, cleanup := oneDatabaseEnvironment(t)
			defer cleanup()
			refuseWritesTo(t, isYonetici, "INSERT", "gorevler")

			_, err := NewTestDataSeeder(isYonetici, DefaultSeederConfig()).SeedAll()

			refusedByTheTest(t, insideTaskCause(t, err, "error.seedTaskSaveFailed"))
		})

		t.Run("the status of a task cannot be set", func(t *testing.T) {
			isYonetici, cleanup := oneDatabaseEnvironment(t)
			defer cleanup()
			refuseWritesTo(t, isYonetici, "UPDATE", "gorevler")

			_, err := NewTestDataSeeder(isYonetici, DefaultSeederConfig()).SeedAll()

			refusedByTheTest(t, CauseOf(t, CauseOf(t, err, i18n.T("error.seedTasksFailed")), i18n.T("error.seedStatusUpdateFailed")))
		})

		t.Run("the tags of a task cannot be created", func(t *testing.T) {
			isYonetici, cleanup := oneDatabaseEnvironment(t)
			defer cleanup()
			refuseWritesTo(t, isYonetici, "INSERT", "etiketler")

			_, err := NewTestDataSeeder(isYonetici, DefaultSeederConfig()).SeedAll()

			refusedByTheTest(t, insideTaskCause(t, err, "error.seedTagsCreateFailed"))
		})

		t.Run("the tags of a task cannot be set", func(t *testing.T) {
			isYonetici, cleanup := oneDatabaseEnvironment(t)
			defer cleanup()
			refuseWritesTo(t, isYonetici, "INSERT", "gorev_etiketleri")

			_, err := NewTestDataSeeder(isYonetici, DefaultSeederConfig()).SeedAll()

			refusedByTheTest(t, insideTaskCause(t, err, "error.seedTaskTagsSetFailed"))
		})

		t.Run("the template of a task is not there", func(t *testing.T) {
			// The migrations make the default templates: the one of the first task is removed
			isYonetici, cleanup := oneDatabaseEnvironment(t)
			defer cleanup()
			db, err := isYonetici.VeriYonetici().GetDB()
			require.NoError(t, err)
			_, err = db.Exec("DELETE FROM gorev_templateleri WHERE alias = ?", fixtures.SampleTasks[0].TemplateAlias)
			require.NoError(t, err)
			seeder := NewTestDataSeeder(isYonetici, DefaultSeederConfig())
			projects, err := seeder.SeedProjects()
			require.NoError(t, err)

			_, err = seeder.SeedTasks(projects)

			cause := CauseOf(t, err, i18n.T("error.seedTemplateNotFound", map[string]interface{}{"Alias": fixtures.SampleTasks[0].TemplateAlias}))
			var notFound *gorev.NotFoundError
			assert.True(t, errors.As(cause, &notFound), "the cause stays reachable: %v", err)
		})

		t.Run("a subtask cannot be saved", func(t *testing.T) {
			isYonetici, cleanup := oneDatabaseEnvironment(t)
			defer cleanup()
			seeder := NewTestDataSeeder(isYonetici, DefaultSeederConfig())
			projects, err := seeder.SeedProjects()
			require.NoError(t, err)
			tasks, err := seeder.SeedTasks(projects)
			require.NoError(t, err)
			refuseWritesTo(t, isYonetici, "INSERT", "gorevler")

			_, err = seeder.SeedSubtasks(tasks)

			refusedByTheTest(t, CauseOf(t, CauseOf(t, err, i18n.T("error.seedSubtaskHierarchyFailed")), i18n.T("error.seedSubtaskCreateFailed")))
		})

		t.Run("the status of a subtask cannot be set", func(t *testing.T) {
			isYonetici, cleanup := oneDatabaseEnvironment(t)
			defer cleanup()
			seeder := NewTestDataSeeder(isYonetici, DefaultSeederConfig())
			projects, err := seeder.SeedProjects()
			require.NoError(t, err)
			tasks, err := seeder.SeedTasks(projects)
			require.NoError(t, err)
			refuseWritesTo(t, isYonetici, "UPDATE", "gorevler")

			_, err = seeder.SeedSubtasks(tasks)

			refusedByTheTest(t, CauseOf(t, CauseOf(t, err, i18n.T("error.seedSubtaskHierarchyFailed")), i18n.T("error.seedStatusUpdateFailed")))
		})

		t.Run("a dependency cannot be made", func(t *testing.T) {
			isYonetici, cleanup := oneDatabaseEnvironment(t)
			defer cleanup()
			seeder := NewTestDataSeeder(isYonetici, DefaultSeederConfig())
			projects, err := seeder.SeedProjects()
			require.NoError(t, err)
			tasks, err := seeder.SeedTasks(projects)
			require.NoError(t, err)
			refuseWritesTo(t, isYonetici, "INSERT", "baglantilar")
			first := fixtures.SampleDependencies[0]

			_, err = seeder.SeedDependencies(tasks)

			refusedByTheTest(t, CauseOf(t, err, i18n.T("error.seedDependencyCreateFailed", map[string]interface{}{
				"Source": tasks[first.SourceIndex].ID,
				"Target": tasks[first.TargetIndex].ID,
			})))
		})

		t.Run("the sample data names a project, a parent task and two tasks that are not there", func(t *testing.T) {
			isYonetici, cleanup := SetupTestEnvironmentBasic(t)
			defer cleanup()
			seeder := NewTestDataSeeder(isYonetici, DefaultSeederConfig())
			first := fixtures.SampleDependencies[0]

			_, err := seeder.SeedTasks(nil)
			assert.EqualError(t, err, i18n.T("error.seedInvalidProjectIndex", map[string]interface{}{
				"Index": 0,
				"Title": fixtures.SampleTasks[0].Values["title"],
			}))

			_, err = seeder.SeedSubtasks(nil)
			assert.EqualError(t, err, i18n.T("error.seedInvalidParentIndex", map[string]interface{}{"Index": fixtures.SampleSubtasks[0].ParentIndex}))

			_, err = seeder.SeedDependencies(nil)
			assert.EqualError(t, err, i18n.T("error.seedInvalidDependencyIndices", map[string]interface{}{
				"Source": first.SourceIndex,
				"Target": first.TargetIndex,
			}))
		})

		t.Run("the active project cannot be set", func(t *testing.T) {
			isYonetici, cleanup := oneDatabaseEnvironment(t)
			defer cleanup()
			refuseWritesTo(t, isYonetici, "INSERT", "aktif_proje")
			config := DefaultSeederConfig()
			config.Minimal = true

			// The data is in; the active project is not, and the seeder says so
			var result *SeedResult
			var err error
			out := stdoutOf(t, func() {
				result, err = NewTestDataSeeder(isYonetici, config).SeedAll()
			})

			require.NoError(t, err)
			assert.Len(t, result.Tasks, len(fixtures.MinimalSampleTasks))
			assert.True(t, strings.HasPrefix(out, i18n.T("messages.seedActiveProjectFailed", map[string]interface{}{"Error": ""})), out)
			assert.ErrorContains(t, errors.New(out), refusal)
		})
	})
}
