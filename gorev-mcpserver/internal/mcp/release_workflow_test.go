package mcp

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// registryValidation is the command which decides what the registry takes. A job
// which runs it, or which calls a workflow whose job does, is the one every job
// which publishes a tag waits for
const registryValidation = "mcp-publisher validate"

// releaseWorkflows are the workflows which publish a tag, each with the jobs which
// publish. The registry refused the entry of v0.18.1 after npm held the version, which
// cannot be replaced: nothing is published before server.json is validated. A job
// which publishes and is not named here is not guarded: it is named when it is added
var releaseWorkflows = []struct {
	workflow   string
	publishers []string
}{
	{".github/workflows/build-release.yml", []string{"release"}},
	{".github/workflows/npm-publish.yml", []string{"publish-npm", "publish-mcp-registry"}},
}

// workflowJob is what the test reads of a job of a workflow: the jobs it needs, written
// as a list; the workflow it calls in place of steps; and the commands of its steps.
// A job or a step which goes on after a failure holds nothing back, so that is read too
type workflowJob struct {
	Needs           []string `yaml:"needs"`
	Uses            string   `yaml:"uses"`
	ContinueOnError bool     `yaml:"continue-on-error"`
	Steps           []struct {
		Run             string `yaml:"run"`
		ContinueOnError bool   `yaml:"continue-on-error"`
	} `yaml:"steps"`
}

// workflowJobs are the jobs of a workflow of the repository, by name
func workflowJobs(t *testing.T, path string) map[string]workflowJob {
	t.Helper()

	var workflow struct {
		Jobs map[string]workflowJob `yaml:"jobs"`
	}
	require.NoError(t, yaml.Unmarshal(repositoryFile(t, path), &workflow))
	return workflow.Jobs
}

// validatesRegistryEntry tells whether a job validates server.json, needs a job which
// does, or calls a workflow of the repository in which a job does. A job which goes on
// after a failure counts for nothing. The jobs met on the way are left out, so that a
// circle ends
func validatesRegistryEntry(t *testing.T, path, name string, met map[string]bool) bool {
	if met[path+":"+name] {
		return false
	}
	met[path+":"+name] = true
	job, there := workflowJobs(t, path)[name]
	if !there || job.ContinueOnError {
		return false
	}
	if called, local := strings.CutPrefix(job.Uses, "./"); local {
		for other := range workflowJobs(t, called) {
			if validatesRegistryEntry(t, called, other, met) {
				return true
			}
		}
		return false
	}
	for _, step := range job.Steps {
		if strings.Contains(step.Run, registryValidation) {
			return !step.ContinueOnError
		}
	}
	for _, needed := range job.Needs {
		if validatesRegistryEntry(t, path, needed, met) {
			return true
		}
	}
	return false
}

func TestTheRegistryEntryIsValidatedBeforeAnythingIsPublished(t *testing.T) {
	for _, release := range releaseWorkflows {
		t.Run(release.workflow, func(t *testing.T) {
			for _, publisher := range release.publishers {
				t.Run(publisher, func(t *testing.T) {
					_, there := workflowJobs(t, release.workflow)[publisher]
					require.True(t, there, "%s has no job %s", release.workflow, publisher)
					require.True(t, validatesRegistryEntry(t, release.workflow, publisher, map[string]bool{}),
						"%s publishes before server.json is validated: it needs no job which runs \"%s\", nor one which calls a workflow whose job does",
						publisher, registryValidation)
				})
			}
		})
	}
}
