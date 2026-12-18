package fixtures

import (
	"testing"

	"github.com/msenol/gorev/internal/constants"
	"github.com/stretchr/testify/assert"
)

// TestSampleDependenciesHoldToTheLinkModel pins that every link of the sample
// data is one the server makes: it names two tasks that exist, a task does not
// wait for itself, and its type is one the server knows. A link of a type nobody
// defined was stored by earlier versions and is refused now
func TestSampleDependenciesHoldToTheLinkModel(t *testing.T) {
	assert.NotEmpty(t, SampleDependencies)
	for _, link := range SampleDependencies {
		assert.Less(t, link.SourceIndex, len(SampleTasks), "source index %d", link.SourceIndex)
		assert.Less(t, link.TargetIndex, len(SampleTasks), "target index %d", link.TargetIndex)
		assert.NotEqual(t, link.SourceIndex, link.TargetIndex, "a task does not wait for itself")
		assert.True(t, constants.IsKnownDependencyType(link.Type), "type %q", link.Type)
	}
}
