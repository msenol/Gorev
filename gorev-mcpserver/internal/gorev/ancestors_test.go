package gorev

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/msenol/gorev/internal/constants"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// countingReads counts how often a task is read through the data layer
type countingReads struct {
	VeriYoneticiInterface
	reads map[string]int
}

func (c *countingReads) GorevGetir(ctx context.Context, id string) (*Gorev, error) {
	c.reads[id]++
	return c.VeriYoneticiInterface.GorevGetir(ctx, id)
}

func (c *countingReads) GorevGetirWithWorkspace(ctx context.Context, id, workspaceID string) (*Gorev, error) {
	c.reads[id]++
	return c.VeriYoneticiInterface.GorevGetirWithWorkspace(ctx, id, workspaceID)
}

// storedTask stores a task which waits, under its parent when it has one
func storedTask(t *testing.T, vy VeriYoneticiInterface, parentID string) *Gorev {
	t.Helper()
	task := &Gorev{
		ID:        uuid.New().String(),
		Title:     "A task of the test",
		Status:    constants.TaskStatusPending,
		Priority:  constants.PriorityMedium,
		ParentID:  parentID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	require.NoError(t, vy.GorevKaydet(context.Background(), task))
	return task
}

func idsOf(tasks []*Gorev) []string {
	ids := make([]string, len(tasks))
	for i, task := range tasks {
		ids[i] = task.ID
	}
	return ids
}

// TestTheAncestorsAreReadLikeTheTasksKept pins that the ancestors of a subtask come
// after the tasks given, each once, with their tags and with the counts of their
// links. The listing of the tools shows a parent only as the way to a subtask a
// filter keeps, and told nothing of the tasks that parent waits for
func TestTheAncestorsAreReadLikeTheTasksKept(t *testing.T) {
	ctx := context.Background()
	vy := openFileVeriYonetici(t)
	iy := YeniIsYonetici(vy)
	root := storedTask(t, vy, "")
	child := storedTask(t, vy, root.ID)
	grandchild := storedTask(t, vy, child.ID)
	// The root waits for a task which is not completed, and is tagged
	_, err := iy.GorevBagimlilikEkle(ctx, storedTask(t, vy, "").ID, root.ID, constants.DependencyTypeDependsOn)
	require.NoError(t, err)
	etiketler, err := vy.EtiketleriGetirVeyaOlustur(ctx, []string{"release"})
	require.NoError(t, err)
	require.NoError(t, vy.GorevEtiketleriniAyarla(ctx, root.ID, etiketler))

	// Two tasks under the same chain are kept: their ancestors are read once
	sibling := storedTask(t, vy, child.ID)
	kept := []*Gorev{grandchild, sibling}

	all, err := iy.GorevleriAtalariylaTamamla(ctx, kept)

	require.NoError(t, err)
	assert.Equal(t, []string{grandchild.ID, sibling.ID, child.ID, root.ID}, idsOf(all), "the ancestors follow the tasks kept, from the nearest")
	// The tasks kept are given as they were: they were read with what they need
	assert.Same(t, grandchild, all[0])
	assert.Same(t, sibling, all[1])

	read := all[3]
	assert.Equal(t, []string{"release"}, idsOfTags(read.Tags))
	assert.Equal(t, 1, read.DependencyCount, "the root waits for a task")
	assert.Equal(t, 1, read.UncompletedDependencyCount, "which is not completed")
	assert.Zero(t, all[2].DependencyCount)
}

func idsOfTags(tags []*Etiket) []string {
	names := make([]string, len(tags))
	for i, tag := range tags {
		names[i] = tag.Name
	}
	return names
}

// TestAParentWhichIsGoneIsLookedForOnce pins that the tasks which name the same
// parent, which is not there any more, are given as they are, and that the parent is
// looked for once for all of them
func TestAParentWhichIsGoneIsLookedForOnce(t *testing.T) {
	ctx := context.Background()
	counting := &countingReads{VeriYoneticiInterface: openFileVeriYonetici(t), reads: map[string]int{}}
	iy := YeniIsYonetici(counting)
	gone := uuid.New().String()
	orphans := []*Gorev{storedTask(t, counting, gone), storedTask(t, counting, gone), storedTask(t, counting, "")}
	// A parent which is there is looked for once too, for both of its subtasks
	parent := storedTask(t, counting, "")
	kept := append(orphans, storedTask(t, counting, parent.ID), storedTask(t, counting, parent.ID))

	all, err := iy.GorevleriAtalariylaTamamla(ctx, kept)

	require.NoError(t, err)
	assert.Equal(t, append(idsOf(kept), parent.ID), idsOf(all), "the orphans are given as they are")
	assert.Equal(t, map[string]int{gone: 1, parent.ID: 1}, counting.reads)
}
