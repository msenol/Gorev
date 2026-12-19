package gorev_test

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/gorev"
	"github.com/msenol/gorev/internal/i18n"
	testinghelpers "github.com/msenol/gorev/internal/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The types a link had before the rule was written down, and the two that say that two
// tasks only have to do with each other
var (
	engelleyenTipler = []string{"depends_on", "blocker", "onceki", "bagimli", "blocks"}
	iliskiTipler     = constants.RelationDependencyTypes()
)

// baglantiAlani is a workspace with three pending tasks
type baglantiAlani struct {
	iy                *gorev.IsYonetici
	vy                *gorev.VeriYonetici
	onceki, orta, son *gorev.Gorev
}

func yeniBaglantiAlani(t *testing.T) baglantiAlani {
	t.Helper()

	ctx := context.Background()
	alan := baglantiAlani{vy: newImportTestVeriYonetici(t)}
	alan.iy = gorev.YeniIsYonetici(alan.vy)
	proje := &gorev.Proje{ID: "baglanti-proje", Name: "Bağlantı Projesi", CreatedAt: time.Now(), UpdatedAt: time.Now()}
	require.NoError(t, alan.vy.ProjeKaydet(ctx, proje))

	now := time.Now()
	alan.onceki = &gorev.Gorev{ID: "onceki", Title: "Önceki görev"}
	alan.orta = &gorev.Gorev{ID: "orta", Title: "Orta görev"}
	alan.son = &gorev.Gorev{ID: "son", Title: "Son görev"}
	for _, task := range []*gorev.Gorev{alan.onceki, alan.orta, alan.son} {
		task.Status = constants.TaskStatusPending
		task.Priority = constants.PriorityMedium
		task.ProjeID = proje.ID
		task.CreatedAt = now
		task.UpdatedAt = now
		require.NoError(t, alan.vy.GorevKaydet(ctx, task))
	}

	return alan
}

// TestTheLinksOfATaskComeWithTheirTasks checks that the links of a task are answered
// with the tasks at their ends from one query: the ID, the title and the status of the
// source and of the target, whichever end the task is, with a relation among them, and
// a link whose task is gone with nil at that end
func TestTheLinksOfATaskComeWithTheirTasks(t *testing.T) {
	ctx := context.Background()
	vy := newImportTestVeriYonetici(t)
	iy := gorev.YeniIsYonetici(vy)
	sekil := testinghelpers.SeedLinksOfATask(t, vy, iy)

	// The status of an end is the one its task has at the time of the read
	require.NoError(t, iy.GorevDurumGuncelle(ctx, sekil.Son.ID, constants.TaskStatusCompleted))

	baglantilar, err := vy.BaglantilariGorevlerleGetir(ctx, sekil.Orta.ID)
	require.NoError(t, err)
	require.Len(t, baglantilar, 4)

	// Each link by its source, its target and its type
	uzerinden := map[string]*gorev.BaglantiDetay{}
	for _, detay := range baglantilar {
		uzerinden[fmt.Sprintf("%s>%s:%s", detay.SourceID, detay.TargetID, detay.ConnectionType)] = detay
	}

	// The task waits for the first one: the first one is the source, the task the target
	beklenen := uzerinden[sekil.Onceki.ID+">"+sekil.Orta.ID+":"+constants.DependencyTypeDependsOn]
	require.NotNil(t, beklenen)
	assert.Equal(t, sekil.Onceki.ID, beklenen.Kaynak.ID)
	assert.Equal(t, sekil.Onceki.Title, beklenen.Kaynak.Title)
	assert.Equal(t, constants.TaskStatusPending, beklenen.Kaynak.Status)
	assert.Equal(t, sekil.Orta.ID, beklenen.Hedef.ID)
	assert.Equal(t, sekil.Orta.Title, beklenen.Hedef.Title)

	// The last task waits for it, and is completed by now
	bekleyen := uzerinden[sekil.Orta.ID+">"+sekil.Son.ID+":"+constants.DependencyTypeBlocker]
	require.NotNil(t, bekleyen)
	assert.Equal(t, sekil.Orta.ID, bekleyen.Kaynak.ID)
	assert.Equal(t, sekil.Son.ID, bekleyen.Hedef.ID)
	assert.Equal(t, sekil.Son.Title, bekleyen.Hedef.Title)
	assert.Equal(t, constants.TaskStatusCompleted, bekleyen.Hedef.Status)

	// A relation is a link too, with both tasks
	iliski := uzerinden[sekil.Onceki.ID+">"+sekil.Orta.ID+":"+constants.DependencyTypeRelated]
	require.NotNil(t, iliski)
	assert.Equal(t, sekil.Onceki.ID, iliski.Kaynak.ID)
	assert.Equal(t, sekil.Orta.ID, iliski.Hedef.ID)

	// The link to the task that is gone is answered, with nothing at that end
	giden := uzerinden[sekil.Orta.ID+">"+sekil.Giden.ID+":onceki"]
	require.NotNil(t, giden)
	assert.Equal(t, sekil.Orta.ID, giden.Kaynak.ID)
	assert.Nil(t, giden.Hedef)
	assert.True(t, giden.BekletirMi())

	// A task without a link has none
	yalniz := &gorev.Gorev{ID: "yalniz", Title: "Yalnız görev", Status: constants.TaskStatusPending, Priority: constants.PriorityMedium, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	require.NoError(t, vy.GorevKaydet(ctx, yalniz))
	baglantilar, err = vy.BaglantilariGorevlerleGetir(ctx, yalniz.ID)
	require.NoError(t, err)
	assert.Empty(t, baglantilar)
}

func TestALinkHoldsItsTargetBackUntilItsSourceIsCompleted(t *testing.T) {
	for _, tip := range engelleyenTipler {
		t.Run(tip, func(t *testing.T) {
			ctx := context.Background()
			alan := yeniBaglantiAlani(t)

			baglanti, err := alan.iy.GorevBagimlilikEkle(ctx, alan.onceki.ID, alan.orta.ID, tip)
			require.NoError(t, err)
			assert.Equal(t, alan.onceki.ID, baglanti.SourceID, "the task done first is the source")
			assert.Equal(t, alan.orta.ID, baglanti.TargetID, "the task that waits is the target")

			// What a task waits for is read the same way by the bulk status change and
			// by the automatic state changes
			beklenenGorevler, err := alan.vy.GorevBagimlilikGetir(ctx, alan.orta.ID)
			require.NoError(t, err)
			require.Len(t, beklenenGorevler, 1)
			assert.Equal(t, alan.onceki.ID, beklenenGorevler[0].ID)

			// The target waits for its source, the source waits for nothing
			require.Error(t, alan.iy.GorevDurumGuncelle(ctx, alan.orta.ID, constants.TaskStatusInProgress))
			require.NoError(t, alan.iy.GorevDurumGuncelle(ctx, alan.onceki.ID, constants.TaskStatusInProgress))

			baslayabilir, beklenenler, err := alan.iy.GorevBagimliMi(ctx, alan.orta.ID)
			require.NoError(t, err)
			assert.False(t, baslayabilir)
			assert.Equal(t, []string{alan.onceki.Title}, beklenenler)

			// Once the source is completed the target is free
			require.NoError(t, alan.iy.GorevDurumGuncelle(ctx, alan.onceki.ID, constants.TaskStatusCompleted))
			baslayabilir, beklenenler, err = alan.iy.GorevBagimliMi(ctx, alan.orta.ID)
			require.NoError(t, err)
			assert.True(t, baslayabilir)
			assert.Empty(t, beklenenler)
			require.NoError(t, alan.iy.GorevDurumGuncelle(ctx, alan.orta.ID, constants.TaskStatusInProgress))
		})
	}
}

func TestARelationHoldsNothingBack(t *testing.T) {
	for _, tip := range iliskiTipler {
		t.Run(tip, func(t *testing.T) {
			ctx := context.Background()
			alan := yeniBaglantiAlani(t)

			_, err := alan.iy.GorevBagimlilikEkle(ctx, alan.onceki.ID, alan.orta.ID, tip)
			require.NoError(t, err)

			// The relation is not a task either of them waits for
			beklenenGorevler, err := alan.vy.GorevBagimlilikGetir(ctx, alan.orta.ID)
			require.NoError(t, err)
			assert.Empty(t, beklenenGorevler)

			// Whichever end of the link a task is, it starts while the other is pending
			require.NoError(t, alan.iy.GorevDurumGuncelle(ctx, alan.orta.ID, constants.TaskStatusInProgress))
			require.NoError(t, alan.iy.GorevDurumGuncelle(ctx, alan.onceki.ID, constants.TaskStatusInProgress))

			// The counts of a task name its dependencies, and a relation is none
			bagimli, err := alan.vy.BulkBagimlilikSayilariGetir([]string{alan.onceki.ID, alan.orta.ID})
			require.NoError(t, err)
			assert.Empty(t, bagimli)
			buGoreveBagimli, err := alan.vy.BulkBuGoreveBagimliSayilariGetir([]string{alan.onceki.ID, alan.orta.ID})
			require.NoError(t, err)
			assert.Empty(t, buGoreveBagimli)
		})
	}
}

func TestTheCountsOfATaskAreTheLinksThatHoldItBack(t *testing.T) {
	ctx := context.Background()
	alan := yeniBaglantiAlani(t)

	// The middle task waits for the first and is waited for by the last; the first and
	// the last only have to do with each other
	_, err := alan.iy.GorevBagimlilikEkle(ctx, alan.onceki.ID, alan.orta.ID, constants.DependencyTypeDependsOn)
	require.NoError(t, err)
	_, err = alan.iy.GorevBagimlilikEkle(ctx, alan.orta.ID, alan.son.ID, "onceki")
	require.NoError(t, err)
	_, err = alan.iy.GorevBagimlilikEkle(ctx, alan.onceki.ID, alan.son.ID, constants.DependencyTypeRelated)
	require.NoError(t, err)

	tumIDler := []string{alan.onceki.ID, alan.orta.ID, alan.son.ID}
	bagimli, err := alan.vy.BulkBagimlilikSayilariGetir(tumIDler)
	require.NoError(t, err)
	assert.Equal(t, map[string]int{alan.orta.ID: 1, alan.son.ID: 1}, bagimli, "a task's dependencies are the links that have it as their target")

	tamamlanmamis, err := alan.vy.BulkTamamlanmamiaBagimlilikSayilariGetir(tumIDler)
	require.NoError(t, err)
	assert.Equal(t, map[string]int{alan.orta.ID: 1, alan.son.ID: 1}, tamamlanmamis)

	buGoreveBagimli, err := alan.vy.BulkBuGoreveBagimliSayilariGetir(tumIDler)
	require.NoError(t, err)
	assert.Equal(t, map[string]int{alan.onceki.ID: 1, alan.orta.ID: 1}, buGoreveBagimli, "the tasks waiting for a task are the targets of its links")
}

func TestATaskCannotWaitForItself(t *testing.T) {
	for _, tip := range append(append([]string{}, engelleyenTipler...), iliskiTipler...) {
		t.Run(tip, func(t *testing.T) {
			alan := yeniBaglantiAlani(t)

			_, err := alan.iy.GorevBagimlilikEkle(context.Background(), alan.onceki.ID, alan.onceki.ID, tip)
			var invalid *gorev.InvalidInputError
			require.ErrorAs(t, err, &invalid)
			require.NotEmpty(t, invalid.Message)

			baglantilar, err := alan.vy.BaglantilariGetir(context.Background(), alan.onceki.ID)
			require.NoError(t, err)
			assert.Empty(t, baglantilar)
		})
	}
}

func TestALinkTheWorkspaceHoldsAlreadyIsLeftAsItIs(t *testing.T) {
	ctx := context.Background()
	alan := yeniBaglantiAlani(t)

	for range 2 {
		_, err := alan.iy.GorevBagimlilikEkle(ctx, alan.onceki.ID, alan.orta.ID, constants.DependencyTypeDependsOn)
		require.NoError(t, err)
	}
	// The same two tasks with another type are another link
	_, err := alan.iy.GorevBagimlilikEkle(ctx, alan.onceki.ID, alan.orta.ID, constants.DependencyTypeRelated)
	require.NoError(t, err)

	baglantilar, err := alan.vy.BaglantilariGetir(ctx, alan.orta.ID)
	require.NoError(t, err)
	assert.Len(t, baglantilar, 2, "a dependency is not doubled")

	bagimli, err := alan.vy.BulkBagimlilikSayilariGetir([]string{alan.orta.ID})
	require.NoError(t, err)
	assert.Equal(t, map[string]int{alan.orta.ID: 1}, bagimli)
}

func TestALinkCannotCloseACircle(t *testing.T) {
	ctx := context.Background()

	t.Run("of two tasks", func(t *testing.T) {
		for _, tip := range engelleyenTipler {
			t.Run(tip, func(t *testing.T) {
				alan := yeniBaglantiAlani(t)
				_, err := alan.iy.GorevBagimlilikEkle(ctx, alan.onceki.ID, alan.orta.ID, tip)
				require.NoError(t, err)

				_, err = alan.iy.GorevBagimlilikEkle(ctx, alan.orta.ID, alan.onceki.ID, tip)
				var invalid *gorev.InvalidInputError
				require.ErrorAs(t, err, &invalid)
			})
		}
	})

	t.Run("of three tasks, whatever type each link has", func(t *testing.T) {
		alan := yeniBaglantiAlani(t)
		for _, baglanti := range [][3]string{{alan.onceki.ID, alan.orta.ID, "bagimli"}, {alan.orta.ID, alan.son.ID, "depends_on"}} {
			_, err := alan.iy.GorevBagimlilikEkle(ctx, baglanti[0], baglanti[1], baglanti[2])
			require.NoError(t, err)
		}

		_, err := alan.iy.GorevBagimlilikEkle(ctx, alan.son.ID, alan.onceki.ID, "onceki")
		var invalid *gorev.InvalidInputError
		require.ErrorAs(t, err, &invalid)
	})

	t.Run("a circle is not followed through a relation", func(t *testing.T) {
		alan := yeniBaglantiAlani(t)
		for _, baglanti := range [][3]string{{alan.onceki.ID, alan.orta.ID, constants.DependencyTypeRelated}, {alan.orta.ID, alan.son.ID, constants.DependencyTypeDependsOn}} {
			_, err := alan.iy.GorevBagimlilikEkle(ctx, baglanti[0], baglanti[1], baglanti[2])
			require.NoError(t, err)
		}

		// The last task does not wait for the first one through the relation, so the
		// link back closes nothing
		_, err := alan.iy.GorevBagimlilikEkle(ctx, alan.son.ID, alan.onceki.ID, constants.DependencyTypeDependsOn)
		require.NoError(t, err)
	})

	t.Run("a relation closes nothing", func(t *testing.T) {
		for _, tip := range iliskiTipler {
			t.Run(tip, func(t *testing.T) {
				alan := yeniBaglantiAlani(t)
				_, err := alan.iy.GorevBagimlilikEkle(ctx, alan.onceki.ID, alan.orta.ID, tip)
				require.NoError(t, err)

				_, err = alan.iy.GorevBagimlilikEkle(ctx, alan.orta.ID, alan.onceki.ID, tip)
				require.NoError(t, err)
			})
		}
	})
}

// TestAnImportRefusesTheLinksATaskCannotWaitFor checks that the links of a file go
// through the checks of a link made one by one: one that would make a task wait for itself
// or for a task that waits for it is refused, the others are written and the result
// names the refused ones
func TestAnImportRefusesTheLinksATaskCannotWaitFor(t *testing.T) {
	_ = i18n.Initialize()

	ctx := context.Background()
	alan := yeniBaglantiAlani(t)

	// The workspace holds a link from its middle task to its last one, which the file
	// holds too under its own ID
	_, err := alan.iy.GorevBagimlilikEkle(ctx, alan.orta.ID, alan.son.ID, constants.DependencyTypeDependsOn)
	require.NoError(t, err)

	file := filepath.Join(t.TempDir(), "links.json")
	writeExportFile(t, file, &gorev.ExportFormat{
		Version: "v0.18.0",
		Tasks: []*gorev.Gorev{
			{ID: "a", Title: "Dosyadaki ilk görev", Status: constants.TaskStatusPending, Priority: constants.PriorityMedium},
			{ID: alan.son.ID, Title: "Son görev", Status: constants.TaskStatusPending, Priority: constants.PriorityMedium},
			{ID: "d", Title: "Dosyadaki son görev", Status: constants.TaskStatusPending, Priority: constants.PriorityMedium},
		},
		Dependencies: []*gorev.Baglanti{
			{ID: "l1", SourceID: "a", TargetID: alan.son.ID, ConnectionType: constants.DependencyTypeDependsOn},
			// The last task waits for the middle one, which would wait for it: a circle
			{ID: "l2", SourceID: alan.son.ID, TargetID: "a", ConnectionType: "blocker"},
			{ID: "l3", SourceID: "d", TargetID: "d", ConnectionType: "depends_on"},
			{ID: "l4", SourceID: "d", TargetID: alan.son.ID, ConnectionType: "onceki"},
			{ID: "l5", SourceID: "a", TargetID: "d", ConnectionType: constants.DependencyTypeRelated},
			{ID: "l6", SourceID: "d", TargetID: "a", ConnectionType: constants.DependencyTypeRelated},
		},
	})

	options := gorev.DefaultImportOptions(file)
	options.PreserveIDs = true
	result, err := alan.iy.ImportData(ctx, options)
	require.NoError(t, err)
	require.True(t, result.Success, result.Errors)

	require.Len(t, result.Warnings, 1)
	assert.Contains(t, result.Warnings[0], alan.son.ID+" → a")
	assert.Contains(t, result.Warnings[0], "d → d")

	baglantilar, err := alan.vy.BaglantilariGetir(ctx, alan.son.ID)
	require.NoError(t, err)
	require.Len(t, baglantilar, 3, "the two refused links are not in the workspace")

	// The last task of the workspace waits for its middle task, for the first task of the
	// file and for the last one, whose link comes after the refused ones and is written
	// all the same. The first task of the file waits for nothing
	baslayabilir, bekleyenler, err := alan.iy.GorevBagimliMi(ctx, alan.son.ID)
	require.NoError(t, err)
	assert.False(t, baslayabilir)
	assert.ElementsMatch(t, []string{alan.orta.Title, "Dosyadaki ilk görev", "Dosyadaki son görev"}, bekleyenler)

	baslayabilir, _, err = alan.iy.GorevBagimliMi(ctx, "a")
	require.NoError(t, err)
	assert.True(t, baslayabilir)
}

// TestEveryTypeANewLinkCanBeMadeWithIsStored checks that a link made one by one is
// stored with its type for each of the types the server knows: the four the schema
// offers and the three written before the model
func TestEveryTypeANewLinkCanBeMadeWithIsStored(t *testing.T) {
	for _, tip := range constants.KnownDependencyTypes() {
		t.Run(tip, func(t *testing.T) {
			ctx := context.Background()
			alan := yeniBaglantiAlani(t)

			baglanti, err := alan.iy.GorevBagimlilikEkle(ctx, alan.onceki.ID, alan.orta.ID, tip)
			require.NoError(t, err)
			assert.Equal(t, alan.onceki.ID, baglanti.SourceID)
			assert.Equal(t, alan.orta.ID, baglanti.TargetID)
			assert.Equal(t, tip, baglanti.ConnectionType)

			baglantilar, err := alan.vy.BaglantilariGetir(ctx, alan.orta.ID)
			require.NoError(t, err)
			require.Len(t, baglantilar, 1)
			assert.Equal(t, alan.onceki.ID, baglantilar[0].SourceID)
			assert.Equal(t, alan.orta.ID, baglantilar[0].TargetID)
			assert.Equal(t, tip, baglantilar[0].ConnectionType)
		})
	}
}

// TestALinkOfATypeTheServerDoesNotKnowIsRefused checks that the type of a link has to
// be one the server knows: a link of any other type is the mistake of the caller, its
// message names the type and the ones a link can be made with, and nothing is stored
func TestALinkOfATypeTheServerDoesNotKnowIsRefused(t *testing.T) {
	_ = i18n.Initialize()
	require.NoError(t, i18n.SetLanguage("en"))
	t.Cleanup(func() { _ = i18n.SetLanguage("") })

	validTypes := strings.Join(constants.KnownDependencyTypes(), ", ")
	for _, tc := range []struct{ name, tip string }{
		{"a typo", "relted"},
		{"a type read as it is written", "Depends_on"},
		{"a word that says the same", "depends"},
		{"no type", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			alan := yeniBaglantiAlani(t)

			_, err := alan.iy.GorevBagimlilikEkle(ctx, alan.onceki.ID, alan.orta.ID, tc.tip)
			var invalid *gorev.InvalidInputError
			require.ErrorAs(t, err, &invalid)
			assert.Equal(t, "invalid dependency type: "+tc.tip+". Valid types: "+validTypes, invalid.Message)

			for _, gorevID := range []string{alan.onceki.ID, alan.orta.ID} {
				baglantilar, err := alan.vy.BaglantilariGetir(ctx, gorevID)
				require.NoError(t, err)
				assert.Empty(t, baglantilar, "nothing is stored")
			}

			// Neither task waits for the other
			baslayabilir, bekleyenler, err := alan.iy.GorevBagimliMi(ctx, alan.orta.ID)
			require.NoError(t, err)
			assert.True(t, baslayabilir)
			assert.Empty(t, bekleyenler)
		})
	}
}

// TestALinkWrittenBeforeTheTypeWasCheckedFollowsTheModel checks that a link the
// workspace holds already is left as it is, whatever its type: one of a type the
// server does not know holds its target back like any other link but a relation, and
// a circle is still looked for through it
func TestALinkWrittenBeforeTheTypeWasCheckedFollowsTheModel(t *testing.T) {
	_ = i18n.Initialize()
	require.NoError(t, i18n.SetLanguage("en"))
	t.Cleanup(func() { _ = i18n.SetLanguage("") })

	ctx := context.Background()
	alan := yeniBaglantiAlani(t)

	eski := &gorev.Baglanti{ID: "eski", SourceID: alan.onceki.ID, TargetID: alan.orta.ID, ConnectionType: "relted"}
	require.NoError(t, alan.vy.BaglantiEkle(ctx, eski))

	// The middle task waits for the first one as through a depends_on link
	beklenenGorevler, err := alan.vy.GorevBagimlilikGetir(ctx, alan.orta.ID)
	require.NoError(t, err)
	require.Len(t, beklenenGorevler, 1)
	assert.Equal(t, alan.onceki.ID, beklenenGorevler[0].ID)
	baslayabilir, bekleyenler, err := alan.iy.GorevBagimliMi(ctx, alan.orta.ID)
	require.NoError(t, err)
	assert.False(t, baslayabilir)
	assert.Equal(t, []string{alan.onceki.Title}, bekleyenler)

	// A link that would close a circle through it is refused for the circle, not for
	// its type
	_, err = alan.iy.GorevBagimlilikEkle(ctx, alan.orta.ID, alan.onceki.ID, constants.DependencyTypeDependsOn)
	var invalid *gorev.InvalidInputError
	require.ErrorAs(t, err, &invalid)
	assert.Equal(t, "circular dependency detected", invalid.Message)

	// The same link asked for again with the same type is refused for its type, and
	// the one the workspace holds stays as it is
	_, err = alan.iy.GorevBagimlilikEkle(ctx, alan.onceki.ID, alan.orta.ID, "relted")
	require.ErrorAs(t, err, &invalid)
	assert.Equal(t, "invalid dependency type: relted. Valid types: "+strings.Join(constants.KnownDependencyTypes(), ", "), invalid.Message)

	baglantilar, err := alan.vy.BaglantilariGetir(ctx, alan.orta.ID)
	require.NoError(t, err)
	require.Len(t, baglantilar, 1)
	assert.Equal(t, eski.ID, baglantilar[0].ID)
	assert.Equal(t, eski.ConnectionType, baglantilar[0].ConnectionType)
}

// TestAnImportLeavesOutALinkOfATypeTheServerDoesNotKnow checks that the links of a
// file go through the check of the type as a link made one by one does: one of a
// type the server does not know is not imported while the others are, and the
// warning names it with the three reasons a link is left out
func TestAnImportLeavesOutALinkOfATypeTheServerDoesNotKnow(t *testing.T) {
	_ = i18n.Initialize()
	require.NoError(t, i18n.SetLanguage("en"))
	t.Cleanup(func() { _ = i18n.SetLanguage("") })

	ctx := context.Background()
	alan := yeniBaglantiAlani(t)

	file := filepath.Join(t.TempDir(), "links.json")
	writeExportFile(t, file, &gorev.ExportFormat{
		Version: "v0.18.0",
		Tasks: []*gorev.Gorev{
			{ID: "a", Title: "Dosyadaki ilk görev", Status: constants.TaskStatusPending, Priority: constants.PriorityMedium},
			{ID: "b", Title: "Dosyadaki ikinci görev", Status: constants.TaskStatusPending, Priority: constants.PriorityMedium},
		},
		Dependencies: []*gorev.Baglanti{
			{ID: "l1", SourceID: "a", TargetID: "b", ConnectionType: "relted"},
			// The other link between the two tasks is written all the same
			{ID: "l2", SourceID: "a", TargetID: "b", ConnectionType: constants.DependencyTypeBlocks},
		},
	})

	options := gorev.DefaultImportOptions(file)
	options.PreserveIDs = true
	result, err := alan.iy.ImportData(ctx, options)
	require.NoError(t, err)
	require.True(t, result.Success, result.Errors)

	require.Len(t, result.Warnings, 1)
	assert.Equal(t, "1 dependencies of the file were not imported, because a task cannot wait for itself or for a task that waits for it, "+
		"or because the type of the link is invalid: a → b", result.Warnings[0])

	baglantilar, err := alan.vy.BaglantilariGetir(ctx, "b")
	require.NoError(t, err)
	require.Len(t, baglantilar, 1, "only the link of a known type is in the workspace")
	assert.Equal(t, constants.DependencyTypeBlocks, baglantilar[0].ConnectionType)
}

// geciciBaglanti makes orta wait for onceki
func geciciBaglanti(t *testing.T, alan baglantiAlani) {
	t.Helper()

	ctx := context.Background()
	require.NoError(t, alan.vy.BaglantiEkle(ctx, &gorev.Baglanti{
		SourceID:       alan.onceki.ID,
		TargetID:       alan.orta.ID,
		ConnectionType: constants.DependencyTypeDependsOn,
	}))
}

// TestGorevGuncelleWritesAStatusThroughItsRules checks that a change which carries a
// status takes the rules of a change of status and writes nothing when the status is
// refused. The REST API sends the fields of its request through it
func TestGorevGuncelleWritesAStatusThroughItsRules(t *testing.T) {
	ctx := context.Background()
	alan := yeniBaglantiAlani(t)
	geciciBaglanti(t, alan)

	degisiklik := map[string]interface{}{
		"status":   constants.TaskStatusInProgress,
		"priority": constants.PriorityHigh,
		"title":    "Yeni başlık",
	}
	err := alan.iy.GorevGuncelle(ctx, alan.orta.ID, degisiklik)
	require.True(t, gorev.IsInvalidInput(err), err)

	orta, err := alan.vy.GorevGetir(ctx, alan.orta.ID)
	require.NoError(t, err)
	assert.Equal(t, constants.TaskStatusPending, orta.Status)
	assert.Equal(t, constants.PriorityMedium, orta.Priority)
	assert.Equal(t, "Orta görev", orta.Title)

	// The task it waits for completed: one update writes the three fields
	require.NoError(t, alan.iy.GorevDurumGuncelle(ctx, alan.onceki.ID, constants.TaskStatusCompleted))
	require.NoError(t, alan.iy.GorevGuncelle(ctx, alan.orta.ID, degisiklik))

	orta, err = alan.vy.GorevGetir(ctx, alan.orta.ID)
	require.NoError(t, err)
	assert.Equal(t, constants.TaskStatusInProgress, orta.Status)
	assert.Equal(t, constants.PriorityHigh, orta.Priority)
	assert.Equal(t, "Yeni başlık", orta.Title)

	// Nothing to change is not a mistake
	assert.NoError(t, alan.iy.GorevGuncelle(ctx, alan.orta.ID, nil))
}

// TestAViewDoesNotStartATaskWhichWaits checks that a task which waits for a task that is
// not completed is not started by a view or by becoming the active task of the session,
// as a change of status does not start it, and that it is started once the task it waits
// for is completed
func TestAViewDoesNotStartATaskWhichWaits(t *testing.T) {
	ctx := context.Background()
	alan := yeniBaglantiAlani(t)
	geciciBaglanti(t, alan)
	acy := gorev.YeniAIContextYonetici(alan.vy)

	// Viewed, and made the active task: pending as it was
	require.NoError(t, acy.RecordTaskView(ctx, alan.orta.ID))
	require.NoError(t, acy.SetActiveTask(ctx, alan.orta.ID))
	orta, err := alan.vy.GorevGetir(ctx, alan.orta.ID)
	require.NoError(t, err)
	assert.Equal(t, constants.TaskStatusPending, orta.Status)

	// The task it waits for completed: the next view starts it
	require.NoError(t, alan.iy.GorevDurumGuncelle(ctx, alan.onceki.ID, constants.TaskStatusCompleted))
	require.NoError(t, acy.RecordTaskView(ctx, alan.orta.ID))
	orta, err = alan.vy.GorevGetir(ctx, alan.orta.ID)
	require.NoError(t, err)
	assert.Equal(t, constants.TaskStatusInProgress, orta.Status)
}
