package mcp

import (
	"context"
	"testing"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/msenol/gorev/internal/secret"
	testinghelpers "github.com/msenol/gorev/internal/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// callAI calls gorev_ai and returns the text of its answer
func callAI(t *testing.T, h *Handlers, params map[string]interface{}) string {
	t.Helper()

	result, err := h.GorevAI(params)
	require.NoError(t, err)
	return getResultText(result)
}

// TestAIToolAnswersInTheProcessLanguage pins the answers of the actions of gorev_ai
// that need no provider, in the language of the process: the parameters a request
// lacks, a project without an AI configuration, and the full-text search the search
// action falls back to
func TestAIToolAnswersInTheProcessLanguage(t *testing.T) {
	env := SetupTestEnvironment(t)
	t.Cleanup(func() { _ = env.DataManager.Kapat() })
	h := env.Handlers
	ctx := context.Background()

	proje, err := h.isYonetici.ProjeOlustur(ctx, "AI Projesi", "")
	require.NoError(t, err)
	gorev, err := testinghelpers.StoreTask(ctx, h.isYonetici, "Fix the login button", "Users cannot sign in", constants.PriorityMedium, proje.ID, "", nil)
	require.NoError(t, err)
	unknown := "00000000-0000-0000-0000-000000000000"

	notConfigured := func(action string, extra map[string]interface{}) string {
		params := map[string]interface{}{"action": action, "project_id": proje.ID}
		for key, value := range extra {
			params[key] = value
		}
		return callAI(t, h, params)
	}

	t.Setenv(i18n.LanguageEnv, "en")
	assert.Equal(t, "proje_id not specified and no active project set", callAI(t, h, map[string]interface{}{"action": "chat", "message": "hi"}))
	for _, action := range []string{"chat", "suggest", "analyze", "decompose", "estimate"} {
		extra := map[string]interface{}{"message": "hi", "task_id": gorev.ID, "title": "Fix the login button"}
		assert.Equal(t, "AI is not configured for this project. Call gorev_ai with action=configure first.", notConfigured(action, extra), action)
	}
	assert.Equal(t, "message parameter is required", callAI(t, h, map[string]interface{}{"action": "chat", "project_id": proje.ID}))
	assert.Equal(t, "task_id parameter is required", callAI(t, h, map[string]interface{}{"action": "decompose", "project_id": proje.ID}))
	assert.Equal(t, "task not found: "+unknown, callAI(t, h, map[string]interface{}{"action": "decompose", "project_id": proje.ID, "task_id": unknown}))
	assert.Equal(t, "title parameter is required", callAI(t, h, map[string]interface{}{"action": "estimate", "project_id": proje.ID}))
	assert.Equal(t, "provider is required (openrouter or anannas)", callAI(t, h, map[string]interface{}{"action": "configure", "project_id": proje.ID}))
	assert.Equal(t, "api_key is required", callAI(t, h, map[string]interface{}{"action": "configure", "project_id": proje.ID, "provider": "openrouter"}))
	assert.Equal(t, "query parameter is required", callAI(t, h, map[string]interface{}{"action": "search", "project_id": proje.ID}))

	search := callAI(t, h, map[string]interface{}{"action": "search", "project_id": proje.ID, "query": "login"})
	assert.True(t, len(search) > 0)
	assert.Contains(t, search, "Full-text search results (no AI configuration for the project): 1 results\n\n1. Fix the login button\n   Status: Pending | Priority: Medium\n   ID: ", search)
	assert.NotContains(t, search, "Description:", "the fallback search leaves the description out")

	t.Setenv(i18n.LanguageEnv, "tr")
	assert.Equal(t, "proje_id belirtilmedi ve aktif proje ayarlanmamış", callAI(t, h, map[string]interface{}{"action": "chat", "message": "hi"}))
	for _, action := range []string{"chat", "suggest", "analyze", "decompose", "estimate"} {
		extra := map[string]interface{}{"message": "hi", "task_id": gorev.ID, "title": "Fix the login button"}
		assert.Equal(t, "Bu proje için AI yapılandırılmamış. Önce gorev_ai aracını action=configure ile çağırın.", notConfigured(action, extra), action)
	}
	assert.Equal(t, "message parametresi gerekli", callAI(t, h, map[string]interface{}{"action": "chat", "project_id": proje.ID}))
	assert.Equal(t, "task_id parametresi gerekli", callAI(t, h, map[string]interface{}{"action": "decompose", "project_id": proje.ID}))
	assert.Equal(t, "görev bulunamadı: "+unknown, callAI(t, h, map[string]interface{}{"action": "decompose", "project_id": proje.ID, "task_id": unknown}))
	assert.Equal(t, "title parametresi gerekli", callAI(t, h, map[string]interface{}{"action": "estimate", "project_id": proje.ID}))
	assert.Equal(t, "provider zorunludur (openrouter veya anannas)", callAI(t, h, map[string]interface{}{"action": "configure", "project_id": proje.ID}))
	assert.Equal(t, "api_key zorunludur", callAI(t, h, map[string]interface{}{"action": "configure", "project_id": proje.ID, "provider": "openrouter"}))
	assert.Equal(t, "query parametresi gerekli", callAI(t, h, map[string]interface{}{"action": "search", "project_id": proje.ID}))

	search = callAI(t, h, map[string]interface{}{"action": "search", "project_id": proje.ID, "query": "login"})
	assert.Contains(t, search, "Tam metin arama sonuçları (proje için AI yapılandırması yok): 1 sonuç\n\n1. Fix the login button\n   Durum: Beklemede | Öncelik: Orta\n   ID: ", search)
}

// TestAIConfigureStoresNothingTheProcessCannotUse checks that configure registers the
// provider before it stores the configuration: a provider that cannot be created is
// answered with its cause, and the project is left without a configuration
func TestAIConfigureStoresNothingTheProcessCannotUse(t *testing.T) {
	env := SetupTestEnvironment(t)
	t.Cleanup(func() { _ = env.DataManager.Kapat() })
	h := env.Handlers
	ctx := context.Background()

	proje, err := h.isYonetici.ProjeOlustur(ctx, "AI Projesi", "")
	require.NoError(t, err)

	t.Setenv(i18n.LanguageEnv, "en")
	result, err := h.GorevAI(map[string]interface{}{
		"action":     "configure",
		"project_id": proje.ID,
		"provider":   "no-such-provider",
		"api_key":    "a key",
	})
	require.NoError(t, err)
	assert.True(t, result.IsError)
	answer := getResultText(result)
	assert.Equal(t, "failed to register the AI provider: register provider: create provider: invalid provider type: no-such-provider", answer)

	stored, err := h.isYonetici.VeriYonetici().AISAProviderGetir(ctx, proje.ID)
	require.NoError(t, err)
	assert.Nil(t, stored, "a configuration the process cannot use is not stored")
	assert.False(t, h.aiService.IsConfiguredForProject(proje.ID))
}

// TestAIStatusReportsTheStoredConfiguration pins the status action in both languages:
// its lines carry the same labels, so that the extension reads them; it names the
// stored provider and model and never the key; it needs no provider registered in the
// process; and a project without a configuration is not an error
func TestAIStatusReportsTheStoredConfiguration(t *testing.T) {
	env := SetupTestEnvironment(t)
	t.Cleanup(func() { _ = env.DataManager.Kapat() })
	h := env.Handlers
	ctx := context.Background()

	// The key which seals lives under the home directory of the test
	testinghelpers.UseTempHome(t)

	// status answers for the project it is given, and for the active one when it is
	// given none
	status := func(t *testing.T, params map[string]interface{}) string {
		t.Helper()
		params["action"] = "status"
		result, err := h.GorevAI(params)
		require.NoError(t, err)
		assert.False(t, result.IsError, "the answer of the status action is not an error: %s", getResultText(result))
		return getResultText(result)
	}

	for _, lang := range []string{"en", "tr"} {
		t.Run(lang, func(t *testing.T) {
			t.Setenv(i18n.LanguageEnv, lang)
			// A project of its own: the configuration one language stores stays
			proje, err := h.isYonetici.ProjeOlustur(ctx, "AI Projesi "+lang, "")
			require.NoError(t, err)
			require.NoError(t, h.isYonetici.AktifProjeAyarla(ctx, proje.ID))

			// The lines are the same in every language
			notConfigured := "Project: " + proje.ID + "\nConfigured: no"
			assert.Equal(t, notConfigured, status(t, map[string]interface{}{"project_id": proje.ID}))
			assert.Equal(t, notConfigured, status(t, map[string]interface{}{}))

			// The configuration is stored the way configure leaves it; nothing registers
			// the provider in the process
			const key = "sk-or-v1-status"
			require.NoError(t, h.isYonetici.VeriYonetici().AISAProviderKaydet(ctx, proje.ID, "openrouter", key, "openai/gpt-4o-mini", 0.7, 2000))
			require.False(t, h.aiService.IsConfiguredForProject(proje.ID))

			configured := "Project: " + proje.ID + "\nConfigured: yes\nProvider: openrouter\nModel: openai/gpt-4o-mini"
			answer := status(t, map[string]interface{}{"project_id": proje.ID})
			assert.Equal(t, configured, answer)
			assert.Equal(t, configured, status(t, map[string]interface{}{}))
			assert.NotContains(t, answer, key)
			assert.False(t, h.aiService.IsConfiguredForProject(proje.ID), "status registers no provider")
		})
	}
}

// TestAKeyWhichCannotBeOpenedIsNamed pins what gorev_ai says when the key of the
// provider cannot be opened: the key file of the user is not there, as on a
// machine the database was copied to. The status says so in a line of its own,
// the actions which need the key name the key file and say what to do in the
// language of the request, and the search goes on: it needs no key
func TestAKeyWhichCannotBeOpenedIsNamed(t *testing.T) {
	env := SetupTestEnvironment(t)
	t.Cleanup(func() { _ = env.DataManager.Kapat() })
	h := env.Handlers
	ctx := context.Background()

	// The key which seals lives under the home directory of the test
	testinghelpers.UseTempHome(t)
	proje, err := h.isYonetici.ProjeOlustur(ctx, "AI Projesi", "")
	require.NoError(t, err)
	require.NoError(t, h.isYonetici.VeriYonetici().AISAProviderKaydet(ctx, proje.ID, "openrouter", "sk-or-v1-sealed", "openai/gpt-4o-mini", 0.7, 2000))
	// A task, which the action decompose needs before it looks for the configuration
	gorev, err := testinghelpers.StoreTask(ctx, h.isYonetici, "Fix the login button", "Users cannot sign in", constants.PriorityMedium, proje.ID, "", nil)
	require.NoError(t, err)

	// Another home directory: the database was copied to another machine
	testinghelpers.UseTempHome(t)
	keyFile := secret.DefaultPath()
	require.NoFileExists(t, keyFile)

	configured := "Project: " + proje.ID + "\nConfigured: yes\nProvider: openrouter\nModel: openai/gpt-4o-mini"
	const line = "\nKey: cannot be opened on this machine, configure the provider again with gorev_ai action=configure"
	for _, lang := range []string{"en", "tr"} {
		t.Run(lang, func(t *testing.T) {
			t.Setenv(i18n.LanguageEnv, lang)
			// The line says the same in every language, like the labels
			status := callAI(t, h, map[string]interface{}{"action": "status", "project_id": proje.ID})
			assert.Equal(t, configured+line, status)

			again := map[string]string{"en": "configure the provider again", "tr": "yeniden yapılandırın"}[lang]
			for _, action := range []string{"chat", "suggest", "analyze", "decompose", "estimate"} {
				result, err := h.GorevAI(map[string]interface{}{
					"action": action, "project_id": proje.ID, "message": "hi", "title": "A title", "task_id": gorev.ID,
				})
				require.NoError(t, err)
				assert.True(t, result.IsError, action)
				answer := getResultText(result)
				assert.Contains(t, answer, keyFile, action+": the key file is named")
				assert.Contains(t, answer, again, action+": what to do is said")
				assert.NotContains(t, answer, "sk-or-v1-sealed", action+": the key is not in the answer")
			}
			assert.False(t, h.aiService.IsConfiguredForProject(proje.ID), "no provider is registered without its key")

			search := callAI(t, h, map[string]interface{}{"action": "search", "project_id": proje.ID, "query": "login"})
			assert.NotContains(t, search, keyFile, "the search needs no key")
		})
	}
}
