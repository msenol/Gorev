package gorev

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestValidateSearchFilters pins what a filter profile may hold: the filters
// gorev_search applies, each a text, and the values of the enumerated ones
func TestValidateSearchFilters(t *testing.T) {
	setupTestI18n()
	ctx := context.Background()

	tests := []struct {
		name    string
		filters map[string]interface{}
		wantErr string
	}{
		{name: "every filter", filters: map[string]interface{}{"durum": "beklemede", "oncelik": "yuksek", "proje_id": "p1", "etiket": "acil", "son_tarih": "overdue"}},
		{name: "no filter", filters: map[string]interface{}{}, wantErr: "En az bir filtre gerekli"},
		{name: "a filter the search does not know", filters: map[string]interface{}{"status": "open"}, wantErr: "Bilinmeyen filtre: status"},
		{name: "a value that is not a text", filters: map[string]interface{}{"durum": []string{"beklemede"}}, wantErr: "durum filtresinin değeri boş olmayan bir metin olmalı"},
		{name: "an empty value", filters: map[string]interface{}{"etiket": "  "}, wantErr: "etiket filtresinin değeri boş olmayan bir metin olmalı"},
		{name: "a status no task can have", filters: map[string]interface{}{"durum": "open"}, wantErr: "durum filtresi için geçersiz değer: open"},
		{name: "a priority no task can have", filters: map[string]interface{}{"oncelik": "urgent"}, wantErr: "geçersiz değer: urgent"},
		{name: "a due date filter that does not exist", filters: map[string]interface{}{"son_tarih": "next_week"}, wantErr: "son_tarih filtresi için geçersiz değer: next_week"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateSearchFilters(ctx, tt.filters)
			if tt.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
			var invalid *InvalidInputError
			assert.True(t, errors.As(err, &invalid), "%v is the caller's mistake", err)
		})
	}
}

// TestFilterProfileKaydetYukleSil walks a profile through the tool's actions on a
// workspace database: saved, answered with its ID, updated in place when saved
// again under its name, loaded by ID and by name with the use counted, deleted,
// and not found from then on
func TestFilterProfileKaydetYukleSil(t *testing.T) {
	setupTestI18n()
	vy := openFileVeriYonetici(t)
	iy := YeniIsYonetici(vy)
	ctx := context.Background()

	// The profiles the migrations seed stay; the one saved here joins them
	before, err := iy.FilterProfileleriGetir(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, before, "the migrations seed filter profiles")

	saved, err := iy.FilterProfileKaydet(ctx, "acil", "acil görevler", map[string]interface{}{"durum": "beklemede", "oncelik": "yuksek"})
	require.NoError(t, err)
	assert.Equal(t, 5, saved.ID, "the seeded profiles hold the IDs 1 to 4")
	assert.Equal(t, "acil", saved.Name)
	assert.Equal(t, "acil görevler", saved.Description)
	assert.Equal(t, map[string]interface{}{"durum": "beklemede", "oncelik": "yuksek"}, saved.Filters)
	assert.False(t, saved.IsDefault)
	assert.Zero(t, saved.UseCount)
	assert.Nil(t, saved.LastUsedAt)

	// Saving the name again updates the profile, in place
	again, err := iy.FilterProfileKaydet(ctx, "acil", "", map[string]interface{}{"etiket": "acil"})
	require.NoError(t, err)
	assert.Equal(t, saved.ID, again.ID)
	assert.Equal(t, "", again.Description)
	assert.Equal(t, map[string]interface{}{"etiket": "acil"}, again.Filters)
	assert.False(t, again.UpdatedAt.Before(saved.UpdatedAt))

	// Loading by ID and by name counts the use and notes the time
	byID, err := iy.FilterProfileYukle(ctx, "5")
	require.NoError(t, err)
	assert.Equal(t, "acil", byID.Name)
	assert.Equal(t, 1, byID.UseCount)
	require.NotNil(t, byID.LastUsedAt)
	byName, err := iy.FilterProfileYukle(ctx, "acil")
	require.NoError(t, err)
	assert.Equal(t, 2, byName.UseCount)

	after, err := iy.FilterProfileleriGetir(ctx)
	require.NoError(t, err)
	assert.Len(t, after, len(before)+1, "saving the name again did not add a profile")

	deleted, err := iy.FilterProfileSil(ctx, "acil")
	require.NoError(t, err)
	assert.Equal(t, "acil", deleted.Name)

	after, err = iy.FilterProfileleriGetir(ctx)
	require.NoError(t, err)
	assert.Len(t, after, len(before))
	_, err = iy.FilterProfileYukle(ctx, "5")
	assert.True(t, errors.Is(err, sql.ErrNoRows), "%v", err)
	assert.Contains(t, err.Error(), "filtre profili bulunamadı: 5")
	_, err = iy.FilterProfileSil(ctx, "acil")
	assert.True(t, errors.Is(err, sql.ErrNoRows), "%v", err)
}

// TestFilterProfileKaydetReddeder pins that a name or filters the tool cannot
// store are refused as the caller's mistake, and that nothing is stored then
func TestFilterProfileKaydetReddeder(t *testing.T) {
	setupTestI18n()
	vy := openFileVeriYonetici(t)
	iy := YeniIsYonetici(vy)
	ctx := context.Background()

	for _, tc := range []struct {
		name    string
		filters map[string]interface{}
	}{
		{name: "", filters: map[string]interface{}{"durum": "beklemede"}},
		{name: "  ", filters: map[string]interface{}{"durum": "beklemede"}},
		{name: "durum", filters: map[string]interface{}{}},
		{name: "durum", filters: map[string]interface{}{"status": "beklemede"}},
		{name: "durum", filters: map[string]interface{}{"durum": "open"}},
	} {
		_, err := iy.FilterProfileKaydet(ctx, tc.name, "", tc.filters)
		var invalid *InvalidInputError
		require.True(t, errors.As(err, &invalid), "%q: %v", tc.name, err)
	}

	profiles, err := iy.FilterProfileleriGetir(ctx)
	require.NoError(t, err)
	assert.Len(t, profiles, 4, "nothing is stored of a refused save: only the seeded profiles remain")
}

// TestFilterProfilesAreScopedToTheWorkspace pins that a profile saved by the
// manager of one workspace is neither listed nor loaded by the manager of another
// one, and that a manager outside centralized mode stores under the default
// workspace, as it stores tasks
func TestFilterProfilesAreScopedToTheWorkspace(t *testing.T) {
	setupTestI18n()
	vy := openFileVeriYonetici(t)
	ctx := context.Background()

	one := YeniIsYoneticiWithWorkspaceID(vy, "calisma-alani-1")
	two := YeniIsYoneticiWithWorkspaceID(vy, "calisma-alani-2")

	_, err := one.FilterProfileKaydet(ctx, "bir", "", map[string]interface{}{"durum": "beklemede"})
	require.NoError(t, err)
	_, err = two.FilterProfileKaydet(ctx, "iki", "", map[string]interface{}{"durum": "beklemede"})
	require.NoError(t, err)

	oneProfiles, err := one.FilterProfileleriGetir(ctx)
	require.NoError(t, err)
	require.Len(t, oneProfiles, 1)
	assert.Equal(t, "bir", oneProfiles[0].Name)
	twoProfiles, err := two.FilterProfileleriGetir(ctx)
	require.NoError(t, err)
	require.Len(t, twoProfiles, 1)
	assert.Equal(t, "iki", twoProfiles[0].Name)

	_, err = one.FilterProfileYukle(ctx, "iki")
	assert.True(t, errors.Is(err, sql.ErrNoRows), "the other workspace's profile is not this one's: %v", err)
	_, err = two.FilterProfileSil(ctx, "1")
	assert.True(t, errors.Is(err, sql.ErrNoRows), "%v", err)
	oneProfiles, err = one.FilterProfileleriGetir(ctx)
	require.NoError(t, err)
	assert.Len(t, oneProfiles, 1, "the other manager's delete did not reach it")

	// Outside centralized mode the rows go under the default workspace
	local := YeniIsYonetici(vy)
	_, err = local.FilterProfileKaydet(ctx, "yerel", "", map[string]interface{}{"etiket": "acil"})
	require.NoError(t, err)
	var workspace string
	require.NoError(t, vy.db.QueryRow("SELECT workspace_id FROM filter_profiles WHERE name = 'yerel'").Scan(&workspace))
	assert.Equal(t, "default", workspace)
	localProfiles, err := local.FilterProfileleriGetir(ctx)
	require.NoError(t, err)
	names := make([]string, 0, len(localProfiles))
	for _, profile := range localProfiles {
		names = append(names, profile.Name)
	}
	assert.Contains(t, names, "yerel")
	assert.NotContains(t, names, "bir")
}

// TestSeededFilterProfilesHoldTheSearchFilters pins that the profiles migration
// 000010 seeded hold, after migration 000017, filters gorev_search applies, and
// that a manager outside centralized mode lists them
func TestSeededFilterProfilesHoldTheSearchFilters(t *testing.T) {
	setupTestI18n()
	vy := openFileVeriYonetici(t)
	iy := YeniIsYonetici(vy)
	ctx := context.Background()

	profiles, err := iy.FilterProfileleriGetir(ctx)
	require.NoError(t, err)
	byName := map[string]map[string]interface{}{}
	for _, profile := range profiles {
		byName[profile.Name] = profile.Filters
		assert.True(t, profile.IsDefault, "%s is a seeded profile", profile.Name)
		require.NoError(t, ValidateSearchFilters(ctx, profile.Filters), "%s", profile.Name)
	}
	assert.Equal(t, map[string]map[string]interface{}{
		"Yüksek Öncelik": {"oncelik": "yuksek"},
		"Devam Ediyor":   {"durum": "devam_ediyor"},
		"Bekleyen":       {"durum": "beklemede"},
		"Acil Görevler":  {"durum": "beklemede", "oncelik": "yuksek"},
	}, byName)
}

// TestIsYoneticiFilterProfileByIDVeyaAd pins that load and delete take a
// profile by its ID when the text is a number, and by its name otherwise
func TestIsYoneticiFilterProfileByIDVeyaAd(t *testing.T) {
	setupTestI18n()
	mock := NewMockVeriYonetici()
	iy := YeniIsYoneticiWithWorkspaceID(mock, "ws-1")
	ctx := context.Background()

	byName, err := iy.FilterProfileKaydet(ctx, "2024", "", map[string]interface{}{"durum": "beklemede"})
	require.NoError(t, err)
	require.Len(t, mock.filterProfiles["ws-1"], 1)

	// "2024" is a number, so it names the ID 2024, which the workspace does not have
	_, err = iy.FilterProfileYukle(ctx, "2024")
	assert.True(t, errors.Is(err, sql.ErrNoRows), "%v", err)

	loaded, err := iy.FilterProfileYukle(ctx, strconv.Itoa(byName.ID))
	require.NoError(t, err)
	assert.Equal(t, "2024", loaded.Name)
	assert.Equal(t, 1, mock.filterProfiles["ws-1"][0].UseCount)

	deleted, err := iy.FilterProfileSil(ctx, strconv.Itoa(byName.ID))
	require.NoError(t, err)
	assert.Equal(t, "2024", deleted.Name)
	assert.Empty(t, mock.filterProfiles["ws-1"])
}
