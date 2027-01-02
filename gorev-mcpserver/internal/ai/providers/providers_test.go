package providers

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeAPI is a local stand-in for an OpenAI-compatible API: it answers the
// models and chat endpoints from canned bodies and records what the client
// sent, so the tests never reach the network.
type fakeAPI struct {
	mu       sync.Mutex
	headers  map[string]string
	lastBody string
	models   string
	modelsSt int
	chat     string
	chatSt   int
}

func (f *fakeAPI) handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		f.mu.Lock()
		f.headers = map[string]string{
			"Authorization": r.Header.Get("Authorization"),
			"User-Agent":    r.Header.Get("User-Agent"),
			"Content-Type":  r.Header.Get("Content-Type"),
			"HTTP-Referer":  r.Header.Get("HTTP-Referer"),
			"X-Title":       r.Header.Get("X-Title"),
		}
		f.lastBody = string(body)
		models, modelsSt, chat, chatSt := f.models, f.modelsSt, f.chat, f.chatSt
		f.mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/models"):
			w.WriteHeader(modelsSt)
			_, _ = w.Write([]byte(models))
		case strings.HasSuffix(r.URL.Path, "/chat/completions"):
			w.WriteHeader(chatSt)
			_, _ = w.Write([]byte(chat))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})
}

func (f *fakeAPI) header(name string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.headers[name]
}

func (f *fakeAPI) body() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.lastBody
}

const oneModel = `{"data":[{"id":"m1","context_window":1000,"pricing":{"prompt":"0.5","completion":2}}]}`

const oneChat = `{"id":"c1","model":"m1","choices":[{"index":0,"message":{"role":"assistant","content":"hello"},"finish_reason":"stop"}]}`

func newFakeAPI(t *testing.T) (*httptest.Server, *fakeAPI) {
	t.Helper()
	f := &fakeAPI{models: oneModel, modelsSt: http.StatusOK, chat: oneChat, chatSt: http.StatusOK}
	srv := httptest.NewServer(f.handler())
	t.Cleanup(srv.Close)
	return srv, f
}

// openRouterAt builds an OpenRouter provider whose client talks to the fake API
func openRouterAt(url string) *OpenRouterProvider {
	p := NewOpenRouterProvider("test-key")
	p.BaseProvider.client = NewOpenAICompatibleClient(url, "test-key")
	return p
}

func anannasAt(url string) *AnannasProvider {
	p := NewAnannasProvider("test-key")
	p.BaseProvider.client = NewOpenAICompatibleClient(url, "test-key")
	return p
}

var (
	_ Provider = (*OpenRouterProvider)(nil)
	_ Provider = (*AnannasProvider)(nil)
)

func TestProviderBaseURL(t *testing.T) {
	cases := map[ProviderType]string{
		ProviderOpenRouter:   "https://openrouter.ai/api/v1",
		ProviderAnannas:      "https://api.anannas.ai/v1",
		ProviderType("nope"): "",
	}
	for provider, want := range cases {
		assert.Equal(t, want, ProviderBaseURL(provider), "provider %s", provider)
	}
}

func TestIsValidProvider(t *testing.T) {
	assert.True(t, IsValidProvider("openrouter"))
	assert.True(t, IsValidProvider("anannas"))
	assert.False(t, IsValidProvider(""))
	assert.False(t, IsValidProvider("openai"))
}

func TestCreateProvider(t *testing.T) {
	or, err := CreateProvider(ProviderOpenRouter, "k")
	require.NoError(t, err)
	assert.Equal(t, ProviderOpenRouter, or.Type())

	an, err := CreateProvider(ProviderAnannas, "k")
	require.NoError(t, err)
	assert.Equal(t, ProviderAnannas, an.Type())

	_, err = CreateProvider(ProviderType("nope"), "k")
	require.ErrorContains(t, err, "invalid provider type")
}

func TestProviderAccessors(t *testing.T) {
	or := NewOpenRouterProvider("k")
	assert.Equal(t, "openrouter", or.Name())
	assert.Equal(t, ProviderOpenRouter, or.Type())
	assert.Equal(t, "https://openrouter.ai/api/v1", or.BaseURL())

	an := NewAnannasProvider("k")
	assert.Equal(t, "anannas", an.Name())
	assert.Equal(t, ProviderAnannas, an.Type())
	assert.Equal(t, "https://api.anannas.ai/v1", an.BaseURL())
}

func TestChatCompletionValidation(t *testing.T) {
	providers := map[string]Provider{
		"openrouter": NewOpenRouterProvider("k"),
		"anannas":    NewAnannasProvider("k"),
	}
	for name, provider := range providers {
		_, err := provider.ChatCompletion(context.Background(), ChatRequest{
			Messages: []ChatMessage{{Role: "user", Content: "hi"}},
		})
		assert.ErrorContains(t, err, "model is required", name)

		_, err = provider.ChatCompletion(context.Background(), ChatRequest{Model: "m1"})
		assert.ErrorContains(t, err, "at least one message is required", name)
	}
}

func TestRecommendedModel(t *testing.T) {
	for _, p := range []interface{ GetRecommendedModel(string) string }{
		NewOpenRouterProvider("k"), NewAnannasProvider("k"),
	} {
		assert.Equal(t, "openai/gpt-4o-mini", p.GetRecommendedModel("task_creation"))
		assert.Equal(t, "openai/gpt-4o", p.GetRecommendedModel("project_analytics"))
		assert.Equal(t, "openai/gpt-4o-mini", p.GetRecommendedModel("no-such-operation"))
	}
}

func TestSupports(t *testing.T) {
	base := NewBaseProvider(ProviderOpenRouter, "k")
	for _, feature := range []string{"chat", "task_creation", "semantic_search"} {
		assert.True(t, base.Supports(feature), feature)
	}
	assert.False(t, base.Supports("nonsense"))

	or := NewOpenRouterProvider("k")
	assert.True(t, or.Supports("streaming"))
	assert.True(t, or.Supports("images"))
	assert.False(t, or.Supports("nonsense"))

	an := NewAnannasProvider("k")
	assert.True(t, an.Supports("streaming"))
	assert.False(t, an.Supports("images"))
}

func TestPriceValueUnmarshal(t *testing.T) {
	var fromString PriceValue
	require.NoError(t, fromString.UnmarshalJSON([]byte(`"1.5"`)))
	assert.Equal(t, PriceValue(1.5), fromString)

	var fromFloat PriceValue
	require.NoError(t, fromFloat.UnmarshalJSON([]byte(`2.5`)))
	assert.Equal(t, PriceValue(2.5), fromFloat)

	var bad PriceValue
	assert.Error(t, bad.UnmarshalJSON([]byte(`"abc"`)))
}

func TestClientListModels(t *testing.T) {
	srv, fake := newFakeAPI(t)
	client := NewOpenAICompatibleClient(srv.URL, "test-key")
	assert.Equal(t, srv.URL, client.BaseURL())

	models, err := client.ListModels(context.Background())
	require.NoError(t, err)
	require.Len(t, models, 1)
	assert.Equal(t, "m1", models[0].ID)
	assert.Equal(t, PriceValue(0.5), models[0].Pricing.Input)
	assert.Equal(t, PriceValue(2), models[0].Pricing.Output)

	assert.Equal(t, "Bearer test-key", fake.header("Authorization"))
	assert.Equal(t, "Gorev/0.19.0", fake.header("User-Agent"))
	assert.Equal(t, "application/json", fake.header("Content-Type"))
	assert.Equal(t, "", fake.header("HTTP-Referer"), "a GET carries no body, hence no Referer")
}

func TestClientChatCompletion(t *testing.T) {
	srv, fake := newFakeAPI(t)
	client := NewOpenAICompatibleClient(srv.URL, "test-key")

	resp, err := client.ChatCompletion(context.Background(), ChatRequest{
		Model:    "m1",
		Messages: []ChatMessage{{Role: "user", Content: "hi"}},
	})
	require.NoError(t, err)
	require.Len(t, resp.Choices, 1)
	assert.Equal(t, "hello", resp.Choices[0].Message.Content)
	assert.Contains(t, fake.body(), `"model":"m1"`)
	assert.Equal(t, "https://github.com/msenol/Gorev", fake.header("HTTP-Referer"))
	assert.Equal(t, "Gorev Task Manager", fake.header("X-Title"))
}

func TestClientChatCompletionAPIError(t *testing.T) {
	srv, fake := newFakeAPI(t)
	fake.mu.Lock()
	fake.chat = `{"error":{"message":"bad model","type":"invalid_request","code":"model_not_found"}}`
	fake.mu.Unlock()

	client := NewOpenAICompatibleClient(srv.URL, "test-key")
	_, err := client.ChatCompletion(context.Background(), ChatRequest{Model: "m1"})
	require.ErrorContains(t, err, "bad model")
	require.ErrorContains(t, err, "model_not_found")
}

func TestClientNonOKStatus(t *testing.T) {
	srv, fake := newFakeAPI(t)
	fake.mu.Lock()
	fake.modelsSt = http.StatusInternalServerError
	fake.models = "boom"
	fake.mu.Unlock()

	client := NewOpenAICompatibleClient(srv.URL, "test-key")
	_, err := client.ListModels(context.Background())
	require.ErrorContains(t, err, "API returned status 500")
	require.ErrorContains(t, err, "boom")
}

func TestClientInvalidJSONResponse(t *testing.T) {
	srv, fake := newFakeAPI(t)
	fake.mu.Lock()
	fake.models = "not json"
	fake.mu.Unlock()

	client := NewOpenAICompatibleClient(srv.URL, "test-key")
	_, err := client.ListModels(context.Background())
	require.ErrorContains(t, err, "unmarshal response")
}

func TestClientRequestErrors(t *testing.T) {
	srv, _ := newFakeAPI(t)
	client := NewOpenAICompatibleClient(srv.URL, "test-key")

	err := client.Do(context.Background(), http.MethodPost, "/chat/completions", make(chan int), nil)
	require.ErrorContains(t, err, "marshal request body")

	err = client.Do(context.Background(), "BAD METHOD", "/models", nil, nil)
	require.ErrorContains(t, err, "create request")
}

func TestValidateModel(t *testing.T) {
	srv, _ := newFakeAPI(t)
	provider := openRouterAt(srv.URL)

	require.ErrorContains(t, provider.ValidateModel(context.Background(), ""), "model ID cannot be empty")
	require.NoError(t, provider.ValidateModel(context.Background(), "m1"))
	require.ErrorContains(t, provider.ValidateModel(context.Background(), "nope"), "not found for provider openrouter")
}

func TestValidateModelListFailure(t *testing.T) {
	srv, fake := newFakeAPI(t)
	fake.mu.Lock()
	fake.modelsSt = http.StatusInternalServerError
	fake.mu.Unlock()

	provider := openRouterAt(srv.URL)
	require.ErrorContains(t, provider.ValidateModel(context.Background(), "m1"), "list models")
}

func TestValidateAPIKey(t *testing.T) {
	srv, fake := newFakeAPI(t)

	require.NoError(t, openRouterAt(srv.URL).ValidateAPIKey(context.Background()))
	require.NoError(t, anannasAt(srv.URL).ValidateAPIKey(context.Background()))

	fake.mu.Lock()
	fake.modelsSt = http.StatusUnauthorized
	fake.mu.Unlock()

	require.ErrorContains(t, openRouterAt(srv.URL).ValidateAPIKey(context.Background()), "invalid OpenRouter API key")
	require.ErrorContains(t, anannasAt(srv.URL).ValidateAPIKey(context.Background()), "invalid Anannas API key")
}

func TestHealthCheck(t *testing.T) {
	srv, fake := newFakeAPI(t)
	provider := openRouterAt(srv.URL)

	require.NoError(t, provider.HealthCheck(context.Background()))

	fake.mu.Lock()
	fake.modelsSt = http.StatusInternalServerError
	fake.mu.Unlock()

	require.Error(t, provider.HealthCheck(context.Background()))
}

func TestRegistry(t *testing.T) {
	r := &Registry{providers: map[string]Provider{}}
	provider := NewOpenRouterProvider("k")

	_, ok := r.Get("p1")
	assert.False(t, ok)

	r.Register("p1", provider)
	got, ok := r.Get("p1")
	require.True(t, ok)
	assert.Same(t, provider, got)

	r.Register("p2", NewAnannasProvider("k"))
	assert.ElementsMatch(t, []string{"p1", "p2"}, r.ListProjects())

	info, ok := r.GetInfo("p1")
	require.True(t, ok)
	assert.Equal(t, &ProviderInfo{
		ProjectID: "p1",
		Name:      "openrouter",
		Type:      ProviderOpenRouter,
		BaseURL:   "https://openrouter.ai/api/v1",
	}, info)

	_, ok = r.GetInfo("missing")
	assert.False(t, ok)

	infos := r.ListInfo()
	assert.Len(t, infos, 2)

	r.Unregister("p1")
	_, ok = r.Get("p1")
	assert.False(t, ok)

	r.Clear()
	assert.Empty(t, r.ListProjects())
	assert.Empty(t, r.ListInfo())
}

func TestGetRegistrySingleton(t *testing.T) {
	assert.Same(t, GetRegistry(), GetRegistry())
}

func TestRegisterFromConfigInvalidType(t *testing.T) {
	r := &Registry{providers: map[string]Provider{}}
	err := r.RegisterFromConfig("p1", ProviderType("nope"), "k")
	require.ErrorContains(t, err, "create provider")
	require.ErrorContains(t, err, "invalid provider type")

	_, ok := r.Get("p1")
	assert.False(t, ok)
}
