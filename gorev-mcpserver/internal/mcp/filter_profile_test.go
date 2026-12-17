package mcp

import (
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/msenol/gorev/internal/gorev"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// callFilterProfile calls the tool and returns the text of its answer
func callFilterProfile(t *testing.T, h *Handlers, params map[string]interface{}) string {
	t.Helper()

	result, err := h.GorevFilterProfile(params)
	require.NoError(t, err)
	return getResultText(result)
}

// filterProfileRows reads the profiles of the table as the tool should show them
func filterProfileRows(t *testing.T, env *TestEnvironment) (names, filters []string) {
	t.Helper()

	db, err := env.DataManager.GetDB()
	require.NoError(t, err)
	rows, err := db.Query("SELECT name, filters FROM filter_profiles WHERE workspace_id = 'default' ORDER BY id")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, rows.Close()) })
	for rows.Next() {
		var name, filter string
		require.NoError(t, rows.Scan(&name, &filter))
		names, filters = append(names, name), append(filters, filter)
	}
	require.NoError(t, rows.Err())
	return names, filters
}

// TestFilterProfileToolWorksOnTheTable pins that the tool does what it says: a
// saved profile is a row of the table, listed and loaded with the filters it
// holds, and a deleted one is gone
func TestFilterProfileToolWorksOnTheTable(t *testing.T) {
	env := SetupTestEnvironment(t)
	t.Cleanup(func() { _ = env.DataManager.Kapat() })
	h := env.Handlers

	names, _ := filterProfileRows(t, env)
	require.Len(t, names, 4, "the migrations seed four profiles")

	saved := callFilterProfile(t, h, map[string]interface{}{
		"action":      "save",
		"name":        "acil",
		"description": "acil görevler",
		"filters":     map[string]interface{}{"durum": "beklemede", "oncelik": "yuksek"},
	})
	assert.Contains(t, saved, "Filtre profili kaydedildi: acil (ID: 5)")
	assert.Contains(t, saved, "**Ad:** acil")
	assert.Contains(t, saved, "**Açıklama:** acil görevler")
	assert.Contains(t, saved, `**Filtreler:** {"durum":"beklemede","oncelik":"yuksek"}`)
	assert.Contains(t, saved, "`gorev_search` ile `mode=advanced` ve `filters={\"durum\":\"beklemede\",\"oncelik\":\"yuksek\"}`")

	names, filters := filterProfileRows(t, env)
	assert.Equal(t, []string{"Yüksek Öncelik", "Devam Ediyor", "Bekleyen", "Acil Görevler", "acil"}, names)
	assert.Equal(t, `{"durum":"beklemede","oncelik":"yuksek"}`, filters[4])

	// Saving the name again changes the row in place
	again := callFilterProfile(t, h, map[string]interface{}{
		"action":  "save",
		"name":    "acil",
		"filters": map[string]interface{}{"etiket": "acil"},
	})
	assert.Contains(t, again, "Filtre profili kaydedildi: acil (ID: 5)")
	names, filters = filterProfileRows(t, env)
	assert.Len(t, names, 5)
	assert.Equal(t, `{"etiket":"acil"}`, filters[4])

	listed := callFilterProfile(t, h, map[string]interface{}{"action": "list"})
	assert.Contains(t, listed, "Filtre Profilleri (5 adet)")
	assert.Contains(t, listed, "5. **ID:** 5\n**Ad:** acil")

	// Loading by ID and by name answers the filters and counts the use
	loaded := callFilterProfile(t, h, map[string]interface{}{"action": "load", "profile_id": "5"})
	assert.Contains(t, loaded, "Filtre profili yüklendi: acil (ID: 5)")
	assert.Contains(t, loaded, `**Filtreler:** {"etiket":"acil"}`)
	assert.Contains(t, loaded, "**Kullanım sayısı:** 1")
	loaded = callFilterProfile(t, h, map[string]interface{}{"action": "load", "profile_name": "acil"})
	assert.Contains(t, loaded, "**Kullanım sayısı:** 2")

	deleted := callFilterProfile(t, h, map[string]interface{}{"action": "delete", "profile_name": "acil"})
	assert.Equal(t, "✅ Filtre profili silindi: acil (ID: 5)", deleted)
	names, _ = filterProfileRows(t, env)
	assert.Len(t, names, 4, "the deleted profile is gone from the table")

	missing := callFilterProfile(t, h, map[string]interface{}{"action": "load", "profile_id": "5"})
	assert.Equal(t, "filtre profili bulunamadı: 5", missing)
	missing = callFilterProfile(t, h, map[string]interface{}{"action": "delete", "profile_name": "acil"})
	assert.Equal(t, "filtre profili bulunamadı: acil", missing)
}

// TestFilterProfileToolRefusesWhatItCannotStore pins that filters the search does
// not accept are the caller's mistake, answered as such, and that nothing is stored
func TestFilterProfileToolRefusesWhatItCannotStore(t *testing.T) {
	env := SetupTestEnvironment(t)
	t.Cleanup(func() { _ = env.DataManager.Kapat() })
	h := env.Handlers

	for _, tc := range []struct {
		name   string
		params map[string]interface{}
		want   string
	}{
		{name: "no action", params: map[string]interface{}{}, want: "action parametresi gerekli. Geçerli değerler: save, load, list, delete"},
		{name: "an unknown action", params: map[string]interface{}{"action": "apply"}, want: "action için geçersiz değer: 'apply'. Geçerli değerler: save, load, list, delete"},
		{name: "no name", params: map[string]interface{}{"action": "save", "filters": map[string]interface{}{"durum": "beklemede"}}, want: "name parametresi gerekli"},
		{name: "no filters", params: map[string]interface{}{"action": "save", "name": "acil"}, want: "filters parametresi gerekli ve obje tipinde olmalı"},
		{name: "filters that are not an object", params: map[string]interface{}{"action": "save", "name": "acil", "filters": "durum:beklemede"}, want: "filters parametresi gerekli ve obje tipinde olmalı"},
		{name: "an empty profile", params: map[string]interface{}{"action": "save", "name": "acil", "filters": map[string]interface{}{}}, want: "En az bir filtre gerekli. Filtreler: durum, etiket, oncelik, proje_id, son_tarih"},
		{name: "a filter the search does not know", params: map[string]interface{}{"action": "save", "name": "acil", "filters": map[string]interface{}{"status": "beklemede"}}, want: "Bilinmeyen filtre: status. Filtreler: durum, etiket, oncelik, proje_id, son_tarih"},
		{name: "an impossible status", params: map[string]interface{}{"action": "save", "name": "acil", "filters": map[string]interface{}{"durum": "open"}}, want: "durum filtresi için geçersiz değer: open. Geçerli değerler: beklemede, devam_ediyor, tamamlandi, iptal"},
		{name: "a filter that is not a text", params: map[string]interface{}{"action": "save", "name": "acil", "filters": map[string]interface{}{"durum": []interface{}{"beklemede"}}}, want: "durum filtresinin değeri boş olmayan bir metin olmalı"},
		{name: "load without a profile", params: map[string]interface{}{"action": "load"}, want: "profile_id, profile_name parametrelerinden en az biri gerekli"},
		{name: "delete without a profile", params: map[string]interface{}{"action": "delete"}, want: "profile_id, profile_name parametrelerinden en az biri gerekli"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := h.GorevFilterProfile(tc.params)
			require.NoError(t, err)
			require.True(t, result.IsError, "the answer is an error")
			assert.Equal(t, tc.want, getResultText(result))
		})
	}

	names, _ := filterProfileRows(t, env)
	assert.Len(t, names, 4, "nothing was stored of a refused call")
}

// TestFilterProfileToolListsTheSeededProfiles pins that the profiles the
// migrations seed are listed with the filters they now hold
func TestFilterProfileToolListsTheSeededProfiles(t *testing.T) {
	env := SetupTestEnvironment(t)
	t.Cleanup(func() { _ = env.DataManager.Kapat() })

	listed := callFilterProfile(t, env.Handlers, map[string]interface{}{"action": "list"})
	assert.Contains(t, listed, "Filtre Profilleri (4 adet)")
	for _, line := range []string{
		"**Ad:** Yüksek Öncelik", `**Filtreler:** {"oncelik":"yuksek"}`,
		"**Ad:** Devam Ediyor", `**Filtreler:** {"durum":"devam_ediyor"}`,
		"**Ad:** Bekleyen", `**Filtreler:** {"durum":"beklemede"}`,
		"**Ad:** Acil Görevler", `**Filtreler:** {"durum":"beklemede","oncelik":"yuksek"}`,
	} {
		assert.Contains(t, listed, line)
	}
}

// TestFilterProfileToolIsScopedToTheWorkspace pins that a profile saved through the
// manager of one workspace is not listed through the manager of another one
func TestFilterProfileToolIsScopedToTheWorkspace(t *testing.T) {
	env := SetupTestEnvironment(t)
	t.Cleanup(func() { _ = env.DataManager.Kapat() })

	one := YeniHandlers(gorev.YeniIsYoneticiWithWorkspaceID(env.DataManager, "ws-1"))
	two := YeniHandlers(gorev.YeniIsYoneticiWithWorkspaceID(env.DataManager, "ws-2"))
	t.Cleanup(func() { _ = one.Close(); _ = two.Close() })

	callFilterProfile(t, one, map[string]interface{}{"action": "save", "name": "bir", "filters": map[string]interface{}{"durum": "beklemede"}})
	callFilterProfile(t, two, map[string]interface{}{"action": "save", "name": "iki", "filters": map[string]interface{}{"durum": "beklemede"}})

	assert.Contains(t, callFilterProfile(t, one, map[string]interface{}{"action": "list"}), "Filtre Profilleri (1 adet)\n\n1. **ID:** 5\n**Ad:** bir")
	assert.Contains(t, callFilterProfile(t, two, map[string]interface{}{"action": "list"}), "Filtre Profilleri (1 adet)\n\n1. **ID:** 6\n**Ad:** iki")
	assert.Equal(t, "filtre profili bulunamadı: iki", callFilterProfile(t, one, map[string]interface{}{"action": "load", "profile_name": "iki"}))
	assert.Equal(t, "filtre profili bulunamadı: 5", callFilterProfile(t, two, map[string]interface{}{"action": "delete", "profile_id": "5"}))
	assert.Contains(t, callFilterProfile(t, one, map[string]interface{}{"action": "list"}), "**Ad:** bir", "the other workspace's delete did not reach it")
}

// TestFilterProfileToolAnswersInTheProcessLanguage pins that the tool answers in
// the language of the process
func TestFilterProfileToolAnswersInTheProcessLanguage(t *testing.T) {
	env := SetupTestEnvironment(t)
	t.Cleanup(func() { _ = env.DataManager.Kapat() })
	h := env.Handlers

	t.Setenv(i18n.LanguageEnv, "en")
	saved := callFilterProfile(t, h, map[string]interface{}{"action": "save", "name": "acil", "filters": map[string]interface{}{"durum": "beklemede"}})
	assert.Contains(t, saved, "Filter profile saved: acil (ID: 5)")
	assert.Contains(t, saved, "**Name:** acil")
	assert.Contains(t, saved, `**Filters:** {"durum":"beklemede"}`)
	assert.Contains(t, saved, "`gorev_search` with `mode=advanced` and")
	assert.Equal(t, "Unknown filter: status. Filters: durum, etiket, oncelik, proje_id, son_tarih", callFilterProfile(t, h, map[string]interface{}{
		"action": "save", "name": "x", "filters": map[string]interface{}{"status": "beklemede"},
	}))

	t.Setenv(i18n.LanguageEnv, "tr")
	assert.Contains(t, callFilterProfile(t, h, map[string]interface{}{"action": "load", "profile_id": "5"}), "Filtre profili yüklendi: acil (ID: 5)")
}

// TestFilterProfileSchemaNamesItsParameters pins the schema of the tool: every
// parameter it reads is in it, described in the language of the process
func TestFilterProfileSchemaNamesItsParameters(t *testing.T) {
	env := SetupTestEnvironment(t)
	t.Cleanup(func() { _ = env.DataManager.Kapat() })
	registry := NewToolRegistry(env.Handlers)

	described := func(lang string) mcp.Tool {
		t.Setenv(i18n.LanguageEnv, lang)
		s := server.NewMCPServer("test", "1.0.0")
		registry.RegisterAllTools(s)
		return registeredTools(t, s)["gorev_filter_profile"]
	}

	turkish, english := described("tr"), described("en")
	for _, name := range []string{"action", "profile_id", "profile_name", "name", "filters", "description"} {
		assert.NotNil(t, turkish.InputSchema.Properties[name], "%s is a parameter", name)
	}
	assert.Equal(t, []string{"action"}, turkish.InputSchema.Required)
	assert.Equal(t, "save: name ve filters ile kaydeder, bu adda bir profil varsa günceller; load: profile_id veya profile_name ile yükler ve kullanımı sayar; list: profilleri listeler; delete: profile_id veya profile_name ile siler", property(t, turkish, "action"))
	assert.Equal(t, "save: stores name and filters, or updates the profile of that name; load: answers the profile of profile_id or profile_name and counts the use; list: lists the profiles; delete: deletes the profile of profile_id or profile_name", property(t, english, "action"))
	assert.Equal(t, "Yüklenecek veya silinecek profilin adı, profile_id yerine", property(t, turkish, "profile_name"))
	assert.Equal(t, "Name of the profile to load or to delete, instead of profile_id", property(t, english, "profile_name"))
	assert.True(t, strings.HasPrefix(property(t, turkish, "filters"), "Filtreler, her biri bir metin: durum ("))
	assert.True(t, strings.HasPrefix(property(t, english, "filters"), "Filters, each a text: durum ("))
}
