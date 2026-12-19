package gorev_test

import (
	"context"
	"strings"
	"testing"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/gorev"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestTheMistakesOfACallerAreInvalidInput pins that what the caller of the business
// layer or of the data layer gets wrong is reported as an InvalidInputError, with its
// message: the REST API answers it with 400 and a tool of the MCP server with the
// message, in place of a failure of the server. Nothing is written in any of them
func TestTheMistakesOfACallerAreInvalidInput(t *testing.T) {
	require.NoError(t, i18n.Initialize())
	require.NoError(t, i18n.SetLanguage("en"))
	t.Cleanup(func() { _ = i18n.SetLanguage("") })

	ctx := context.Background()
	alan := yeniKimlikAlani(t)
	// tek waits for tek2, and ortak1 holds a subtask
	_, err := alan.iy.GorevBagimlilikEkle(ctx, alan.tek2.ID, alan.tek.ID, constants.DependencyTypeDependsOn)
	require.NoError(t, err)
	_, err = alan.iy.AltGorevOlustur(ctx, alan.ortak1.ID, "Alt görev", "", "", "", nil)
	require.NoError(t, err)
	tek, err := alan.vy.GorevGetir(ctx, alan.tek.ID)
	require.NoError(t, err)

	gecersizOncelik := i18n.TWithLang("en", "error.invalidPriority", map[string]interface{}{"Priority": "urgent", "ValidPriorities": "dusuk, orta, yuksek"})
	gecersizDurum := i18n.TWithLang("en", "error.invalidStatus", map[string]interface{}{"Status": "archived", "ValidStatuses": "beklemede, devam_ediyor, tamamlandi, iptal"})
	// The message of a date goes on with the text of the parser, which is not its own
	tarihOncesi, _, _ := strings.Cut(i18n.TWithLang("en", "error.invalidDateFormat", map[string]interface{}{"Error": "\x00"}), "\x00")

	tests := []struct {
		name  string
		cagri func() error
		want  string // the message, or the part before the text of the parser
	}{
		{
			name:  "a status a task cannot have",
			cagri: func() error { return alan.iy.GorevDurumGuncelle(ctx, alan.tek.ID, "archived") },
			want:  gecersizDurum,
		},
		{
			name:  "a start while the task waits for one that is not completed",
			cagri: func() error { return alan.iy.GorevDurumGuncelle(ctx, alan.tek.ID, constants.TaskStatusInProgress) },
			want:  i18n.TWithLang("en", "error.taskCannotStartDependencies", map[string]interface{}{"Dependencies": []string{alan.tek2.Title}}),
		},
		{
			name:  "a completion over a subtask that is not completed",
			cagri: func() error { return alan.iy.GorevDurumGuncelle(ctx, alan.ortak1.ID, constants.TaskStatusCompleted) },
			want:  i18n.TWithLang("en", "error.taskCannotCompleteSubtasks", nil),
		},
		{
			name:  "a deletion over subtasks",
			cagri: func() error { return alan.iy.GorevSil(ctx, alan.ortak1.ID) },
			want:  i18n.TWithLang("en", "error.taskHasSubtasksCannotDelete", map[string]interface{}{"Count": 1}),
		},
		{
			name: "a priority a task cannot have, through the business layer",
			cagri: func() error {
				_, err := alan.iy.GorevDuzenle(ctx, alan.tek.ID, "", "", "urgent", "", "", false, false, true, false, false)
				return err
			},
			want: gecersizOncelik,
		},
		{
			name: "a priority a task cannot have, through the data layer, as a route of the REST API writes one",
			cagri: func() error {
				return alan.vy.GorevGuncelle(ctx, alan.tek.ID, map[string]interface{}{"priority": "urgent"})
			},
			want: gecersizOncelik,
		},
		{
			name: "a status a task cannot have, through the data layer",
			cagri: func() error {
				return alan.vy.GorevGuncelle(ctx, alan.tek.ID, map[string]interface{}{"status": "archived"})
			},
			want: gecersizDurum,
		},
		{
			name: "a subtask with a priority a task cannot have",
			cagri: func() error {
				_, err := alan.iy.AltGorevOlustur(ctx, alan.ortak2.ID, "Alt görev", "", "urgent", "", nil)
				return err
			},
			want: gecersizOncelik,
		},
		{
			name: "a date in another form",
			cagri: func() error {
				_, err := alan.iy.AltGorevOlustur(ctx, alan.ortak2.ID, "Alt görev", "", "", "31/12/2026", nil)
				return err
			},
			want: tarihOncesi,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cagri()
			var invalid *gorev.InvalidInputError
			require.ErrorAs(t, err, &invalid, "%v", err)
			if tt.want == tarihOncesi {
				assert.True(t, strings.HasPrefix(err.Error(), tt.want), err.Error())
				return
			}
			assert.Equal(t, tt.want, err.Error())
		})
	}

	// Nothing was written: the tasks are as they were, and the subtask that was
	// refused is not there
	kayitli, err := alan.vy.GorevGetir(ctx, alan.tek.ID)
	require.NoError(t, err)
	assert.Equal(t, tek.Status, kayitli.Status)
	assert.Equal(t, tek.Priority, kayitli.Priority)
	ust, err := alan.vy.GorevGetir(ctx, alan.ortak1.ID)
	require.NoError(t, err)
	assert.Equal(t, constants.TaskStatusPending, ust.Status)
	altlar, err := alan.vy.AltGorevleriGetir(ctx, alan.ortak2.ID)
	require.NoError(t, err)
	assert.Empty(t, altlar, "the subtasks that were refused are not stored")

	// A subtask takes the middle priority when the call gives none, in place of a
	// priority no task has
	yeni, err := alan.iy.AltGorevOlustur(ctx, alan.ortak2.ID, "Alt görev", "", "", "", nil)
	require.NoError(t, err)
	assert.Equal(t, constants.PriorityMedium, yeni.Priority)
}
