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

// ikiWorkspace opens the shared database of the centralized mode with the managers
// of the workspaces alpha and beta over it
func ikiWorkspace(t *testing.T) (*VeriYonetici, *IsYonetici, *IsYonetici) {
	t.Helper()
	setupTestI18n()
	vy := openFileVeriYonetici(t)
	return vy, YeniIsYoneticiWithWorkspaceID(vy, "alpha"), YeniIsYoneticiWithWorkspaceID(vy, "beta")
}

// kaydetWorkspaceTask stores a task under the workspace it is given, in the shared
// database of the centralized mode; a status or priority not given is the pending
// task of medium priority and a project not given is no project
func kaydetWorkspaceTask(t *testing.T, vy *VeriYonetici, workspaceID, baslik, projeID, durum, oncelik string) *Gorev {
	t.Helper()
	if durum == "" {
		durum = constants.TaskStatusPending
	}
	if oncelik == "" {
		oncelik = constants.PriorityMedium
	}
	gorev := &Gorev{
		ID:          uuid.New().String(),
		Title:       baslik,
		Status:      durum,
		Priority:    oncelik,
		ProjeID:     projeID,
		WorkspaceID: workspaceID,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	require.NoError(t, vy.GorevKaydet(context.Background(), gorev))
	return gorev
}

// kaydetWorkspaceProje stores a project under the workspace it is given
func kaydetWorkspaceProje(t *testing.T, vy *VeriYonetici, workspaceID, isim string) *Proje {
	t.Helper()
	proje := &Proje{
		ID:          uuid.New().String(),
		Name:        isim,
		WorkspaceID: workspaceID,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	require.NoError(t, vy.ProjeKaydet(context.Background(), proje))
	return proje
}

// TestAWorkspaceReadsATaskByIDOnlyInItsOwnWorkspace pins the isolation of the
// centralized mode for a task named by its ID: a manager of one workspace does not
// read a task of another workspace, by its full ID or by the start of it, and the
// task is reported as one that is not there. A manager without a workspace (local
// mode, one database per workspace) reads every task of its database.
func TestAWorkspaceReadsATaskByIDOnlyInItsOwnWorkspace(t *testing.T) {
	vy, alpha, beta := ikiWorkspace(t)
	ctx := context.Background()

	alphaTask := kaydetWorkspaceTask(t, vy, "alpha", "a task of alpha", "", "", "")
	betaTask := kaydetWorkspaceTask(t, vy, "beta", "a task of beta", "", "", "")

	okunan, err := alpha.GorevGetir(ctx, alphaTask.ID)
	require.NoError(t, err)
	assert.Equal(t, "a task of alpha", okunan.Title)
	assert.Equal(t, "alpha", okunan.WorkspaceID,
		"the read of a task hands out the workspace it is stored under")

	var gone *NotFoundError
	_, err = alpha.GorevGetir(ctx, betaTask.ID)
	require.ErrorAs(t, err, &gone, "alpha does not read the task of beta by its full ID")
	_, err = alpha.GorevGetir(ctx, betaTask.ID[:8])
	require.ErrorAs(t, err, &gone, "alpha does not read the task of beta by the start of its ID")
	_, err = beta.GorevGetir(ctx, alphaTask.ID)
	require.ErrorAs(t, err, &gone, "beta does not read the task of alpha")

	yerel := YeniIsYonetici(vy)
	_, err = yerel.GorevGetir(ctx, betaTask.ID)
	require.NoError(t, err, "a manager without a workspace reads its own database whole")
}

// TestAWorkspaceDoesNotWriteATaskOfAnotherWorkspace pins that the writes which name
// a task by its ID are refused across workspaces: a manager changes no field of a
// task of another workspace, deletes none, and makes no subtask under one, no link
// to one and no hierarchy of one. The task is reported as not there, as on a read.
func TestAWorkspaceDoesNotWriteATaskOfAnotherWorkspace(t *testing.T) {
	vy, alpha, beta := ikiWorkspace(t)
	ctx := context.Background()
	alphaTask := kaydetWorkspaceTask(t, vy, "alpha", "a task of alpha", "", "", "")
	betaTask := kaydetWorkspaceTask(t, vy, "beta", "a task of beta", "", "", "")

	var gone *NotFoundError
	degismedi := func() {
		okunan, err := beta.GorevGetir(ctx, betaTask.ID)
		require.NoError(t, err, "the task of beta is still there")
		assert.Equal(t, "a task of beta", okunan.Title, "and its title is as it was")
		assert.Equal(t, constants.TaskStatusPending, okunan.Status, "and its status is as it was")
	}

	err := alpha.GorevDurumGuncelle(ctx, betaTask.ID, constants.TaskStatusInProgress)
	require.ErrorAs(t, err, &gone, "alpha does not move a task of beta to in progress")
	degismedi()

	_, err = alpha.GorevDuzenle(ctx, betaTask.ID, "changed by alpha", "", "", "", "", true, false, false, false, false)
	require.ErrorAs(t, err, &gone, "alpha does not edit a task of beta")
	degismedi()

	betaTaskRead, err := vy.GorevGetir(ctx, betaTask.ID)
	require.NoError(t, err)
	err = alpha.GorevGuncelle(ctx, betaTaskRead, map[string]interface{}{"title": "changed by alpha"})
	require.ErrorAs(t, err, &gone, "alpha does not update a task of beta it was handed")
	degismedi()

	err = alpha.GorevSil(ctx, betaTask.ID)
	require.ErrorAs(t, err, &gone, "alpha does not delete a task of beta")
	degismedi()

	_, err = alpha.AltGorevOlustur(ctx, betaTask.ID, "subtask by alpha", "", "", "", nil)
	require.ErrorAs(t, err, &gone, "alpha makes no subtask under a task of beta")

	_, err = alpha.GorevBagimlilikEkle(ctx, betaTask.ID, alphaTask.ID, "depends_on")
	require.ErrorAs(t, err, &gone, "alpha links no task of beta as the source")
	_, err = alpha.GorevBagimlilikEkle(ctx, alphaTask.ID, betaTask.ID, "depends_on")
	require.ErrorAs(t, err, &gone, "alpha links no task of beta as the target")

	_, err = alpha.GorevHiyerarsiGetir(ctx, betaTask.ID)
	require.ErrorAs(t, err, &gone, "alpha reads no hierarchy of a task of beta")
	_, err = alpha.AltGorevleriGetir(ctx, betaTask.ID)
	require.ErrorAs(t, err, &gone, "alpha lists no subtasks of a task of beta")
	_, _, err = alpha.GorevBagimliMi(ctx, betaTask.ID)
	require.ErrorAs(t, err, &gone, "alpha asks no links of a task of beta")

	err = alpha.GorevUstDegistir(ctx, betaTask.ID, "")
	require.ErrorAs(t, err, &gone, "alpha moves no task of beta to the root")
	err = alpha.GorevUstDegistir(ctx, alphaTask.ID, betaTask.ID)
	require.ErrorAs(t, err, &gone, "alpha puts no task of beta over its own task")
}

// TestAWorkspaceSeesOnlyItsOwnProjects pins the isolation of the projects in the
// centralized mode: a workspace lists, reads and counts only its own projects, the
// tasks of another workspace's project are not there, the project of another
// workspace cannot become the active project nor receive its task, and a manager
// without a workspace (local mode) sees its whole database.
func TestAWorkspaceSeesOnlyItsOwnProjects(t *testing.T) {
	vy, alpha, beta := ikiWorkspace(t)
	ctx := context.Background()

	alphaProje := kaydetWorkspaceProje(t, vy, "alpha", "project of alpha")
	betaProje := kaydetWorkspaceProje(t, vy, "beta", "project of beta")

	alphaTask := kaydetWorkspaceTask(t, vy, "alpha", "a task of alpha in its project", alphaProje.ID, "", "")
	kaydetWorkspaceTask(t, vy, "beta", "a task of beta in the project of alpha", alphaProje.ID, "", "")
	kaydetWorkspaceTask(t, vy, "beta", "a task of beta in its project", betaProje.ID, "", "")

	okunan, err := alpha.ProjeGetir(ctx, alphaProje.ID)
	require.NoError(t, err)
	assert.Equal(t, "alpha", okunan.WorkspaceID,
		"the read of a project hands out the workspace it is stored under")
	_, err = alpha.ProjeGetir(ctx, betaProje.ID)
	assert.Error(t, err, "alpha does not read the project of beta")

	projeler, err := alpha.ProjeListele(ctx)
	require.NoError(t, err)
	require.Len(t, projeler, 1, "alpha lists its own project only")
	assert.Equal(t, alphaProje.ID, projeler[0].ID)
	assert.Equal(t, 1, projeler[0].TaskCount,
		"the count of a project holds the tasks of its workspace only")

	gorevler, err := alpha.ProjeGorevleri(ctx, alphaProje.ID)
	require.NoError(t, err)
	require.Len(t, gorevler, 1, "the tasks of the project of alpha are the ones of alpha")
	assert.Equal(t, "a task of alpha in its project", gorevler[0].Title)
	_, err = alpha.ProjeGorevleri(ctx, betaProje.ID)
	assert.Error(t, err, "alpha lists no tasks of the project of beta")
	_, err = alpha.ProjeGorevSayisi(ctx, betaProje.ID)
	assert.Error(t, err, "alpha counts no tasks of the project of beta")

	err = alpha.AktifProjeAyarla(ctx, betaProje.ID)
	assert.Error(t, err, "the project of beta does not become the active project of alpha")
	require.NoError(t, alpha.AktifProjeAyarla(ctx, alphaProje.ID))
	aktif, err := alpha.AktifProjeGetir(ctx)
	require.NoError(t, err)
	require.NotNil(t, aktif)
	assert.Equal(t, alphaProje.ID, aktif.ID)
	aktifBeta, err := beta.AktifProjeGetir(ctx)
	require.NoError(t, err)
	assert.Nil(t, aktifBeta, "beta has no active project: the one set is the project of alpha")

	_, err = alpha.GorevDuzenle(ctx, alphaTask.ID, "", "", "", betaProje.ID, "", false, false, false, true, false)
	assert.Error(t, err, "alpha does not move its task into the project of beta")
	okunanTask, err := alpha.GorevGetir(ctx, alphaTask.ID)
	require.NoError(t, err)
	assert.Equal(t, alphaProje.ID, okunanTask.ProjeID, "and the task stays in its project")

	yerel := YeniIsYonetici(vy)
	projeler, err = yerel.ProjeListele(ctx)
	require.NoError(t, err)
	assert.Len(t, projeler, 2, "a manager without a workspace lists its whole database")
}

// TestASummaryCountsOnlyItsOwnWorkspace pins that the summary of a workspace counts
// its own tasks and projects only in the shared database, and that a manager
// without a workspace (local mode) counts its whole database.
func TestASummaryCountsOnlyItsOwnWorkspace(t *testing.T) {
	vy, alpha, beta := ikiWorkspace(t)
	ctx := context.Background()

	kaydetWorkspaceProje(t, vy, "alpha", "project of alpha")
	kaydetWorkspaceProje(t, vy, "beta", "project of beta")

	kaydetWorkspaceTask(t, vy, "alpha", "pending high of alpha", "", constants.TaskStatusPending, constants.PriorityHigh)
	kaydetWorkspaceTask(t, vy, "alpha", "completed medium of alpha", "", constants.TaskStatusCompleted, constants.PriorityMedium)
	kaydetWorkspaceTask(t, vy, "beta", "pending low of beta", "", constants.TaskStatusPending, constants.PriorityLow)

	ozet, err := alpha.OzetAl(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, ozet.TotalProjects, "alpha counts its project only")
	assert.Equal(t, 2, ozet.TotalTasks, "alpha counts its tasks only")
	assert.Equal(t, 1, ozet.PendingTasks)
	assert.Equal(t, 1, ozet.CompletedTasks)
	assert.Equal(t, 1, ozet.HighPriorityTasks)
	assert.Equal(t, 0, ozet.LowPriorityTasks, "the low priority task of beta is not counted")

	ozetBeta, err := beta.OzetAl(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, ozetBeta.TotalProjects)
	assert.Equal(t, 1, ozetBeta.TotalTasks)
	assert.Equal(t, 1, ozetBeta.LowPriorityTasks)

	yerel := YeniIsYonetici(vy)
	ozetYerel, err := yerel.OzetAl(ctx)
	require.NoError(t, err)
	assert.Equal(t, 2, ozetYerel.TotalProjects, "a manager without a workspace counts its whole database")
	assert.Equal(t, 3, ozetYerel.TotalTasks)
}

// kaydetWorkspaceTemplate stores a template under the workspace it is given,
// through the store path of a template
func kaydetWorkspaceTemplate(t *testing.T, vy *VeriYonetici, workspaceID, isim, alias string) *GorevTemplate {
	t.Helper()
	sablon := &GorevTemplate{
		Name: isim, Alias: alias, DefaultTitle: "{{title}}", Category: "Technical",
		Active: true, LanguageCode: "tr", WorkspaceID: workspaceID,
	}
	require.NoError(t, vy.TemplateOlustur(context.Background(), sablon))
	return sablon
}

// TestAWorkspaceListsOnlyItsOwnTemplates pins that in the centralized mode a
// workspace lists its own templates and the shared ones stored under the default
// workspace, and makes no task from a template of another workspace. A manager
// without a workspace (local mode) lists its whole database.
func TestAWorkspaceListsOnlyItsOwnTemplates(t *testing.T) {
	vy, alpha, beta := ikiWorkspace(t)
	ctx := context.Background()

	kaydetWorkspaceTemplate(t, vy, "default", "shared template", "sharedws")
	alphaTemplate := kaydetWorkspaceTemplate(t, vy, "alpha", "template of alpha", "alphaws")
	betaTemplate := kaydetWorkspaceTemplate(t, vy, "beta", "template of beta", "betaws")

	isimler := func(templates []*GorevTemplate) []string {
		var adlar []string
		for _, sablon := range templates {
			adlar = append(adlar, sablon.Name)
		}
		return adlar
	}

	templates, err := alpha.TemplateListele(ctx, "")
	require.NoError(t, err)
	adlar := isimler(templates)
	assert.Contains(t, adlar, "template of alpha", "alpha lists its own template")
	assert.Contains(t, adlar, "shared template", "alpha lists the shared templates")
	assert.NotContains(t, adlar, "template of beta", "alpha lists no template of beta")

	templatesBeta, err := beta.TemplateListele(ctx, "")
	require.NoError(t, err)
	assert.Contains(t, isimler(templatesBeta), "template of beta", "beta lists its own template")

	yerel := YeniIsYonetici(vy)
	templatesYerel, err := yerel.TemplateListele(ctx, "")
	require.NoError(t, err)
	assert.Contains(t, isimler(templatesYerel), "template of beta",
		"a manager without a workspace lists its whole database")

	proje := kaydetWorkspaceProje(t, vy, "alpha", "project of alpha")

	_, err = alpha.TemplatedenGorevOlustur(ctx, betaTemplate.ID, map[string]string{"project_id": proje.ID})
	var gone *NotFoundError
	require.ErrorAs(t, err, &gone, "alpha makes no task from a template of beta")

	olusturulan, err := alpha.TemplatedenGorevOlustur(ctx, alphaTemplate.ID, map[string]string{"project_id": proje.ID})
	require.NoError(t, err, "alpha makes a task from its own template")
	assert.Equal(t, "alpha", olusturulan.WorkspaceID)
}
