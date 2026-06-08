package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListModelsAddsV1ForVersionlessEndpoint(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			t.Fatalf("expected /v1/models, got %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]string{{"id": "gpt-4.1-mini"}},
		})
	}))
	defer server.Close()

	models, err := ListModels(context.Background(), Config{
		Provider: "chat",
		Endpoint: server.URL,
		APIKey:   "test-key",
	}, server.Client())
	if err != nil {
		t.Fatalf("list models: %v", err)
	}
	if len(models) != 1 || models[0] != "gpt-4.1-mini" {
		t.Fatalf("unexpected models: %+v", models)
	}
}

func TestListModelsKeepsExistingVersionedEndpoint(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v3/models" {
			t.Fatalf("expected /api/v3/models, got %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"models": []map[string]string{{"id": "doubao-seed-1-6"}},
		})
	}))
	defer server.Close()

	models, err := ListModels(context.Background(), Config{
		Provider: "chat",
		Endpoint: server.URL + "/api/v3",
		APIKey:   "test-key",
	}, server.Client())
	if err != nil {
		t.Fatalf("list models: %v", err)
	}
	if len(models) != 1 || models[0] != "doubao-seed-1-6" {
		t.Fatalf("unexpected models: %+v", models)
	}
}
