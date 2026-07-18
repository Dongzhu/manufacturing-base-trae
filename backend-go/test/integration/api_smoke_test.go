//go:build integration

package integration_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"testing"
	"time"
)

func apiBase() string {
	if v := os.Getenv("API_BASE_URL"); v != "" {
		return v
	}
	return "http://localhost:8088/api/v1"
}

func waitAPI(t *testing.T) {
	t.Helper()
	base := apiBase()
	deadline := time.Now().Add(90 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := http.Get(base[:len(base)-len("/api/v1")] + "/health")
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return
			}
		}
		time.Sleep(2 * time.Second)
	}
	t.Fatal("API not ready")
}

func apiJSON(t *testing.T, method, path string, token string, body any) map[string]any {
	t.Helper()
	var buf *bytes.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		buf = bytes.NewReader(b)
	} else {
		buf = bytes.NewReader(nil)
	}
	req, err := http.NewRequest(method, apiBase()+"/"+path, buf)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var payload map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode %s %s: %v", method, path, err)
	}
	if code, _ := payload["code"].(float64); int(code) != 0 {
		t.Fatalf("%s %s failed: %v", method, path, payload["message"])
	}
	data, _ := payload["data"].(map[string]any)
	return data
}

func TestSmokeLoginAndSeedData(t *testing.T) {
	waitAPI(t)

	health := apiJSON(t, http.MethodGet, "health", "", nil)
	if health["status"] != "ok" {
		t.Fatalf("health: %v", health)
	}

	login := apiJSON(t, http.MethodPost, "auth/login", "", map[string]string{
		"username": "admin",
		"password": "admin123",
	})
	token, _ := login["access_token"].(string)
	if token == "" {
		t.Fatal("missing access_token")
	}

	projects := apiJSON(t, http.MethodGet, "projects?page=1&page_size=5", token, nil)
	total, _ := projects["total"].(float64)
	if total < 1 {
		t.Fatalf("expected seeded projects, got %v", projects)
	}

	poList := apiJSON(t, http.MethodGet, "purchase/orders?page=1&page_size=50", token, nil)
	items, _ := poList["items"].([]any)
	foundDraft := false
	for _, it := range items {
		row, _ := it.(map[string]any)
		if row["order_no"] == "PO202601200003" {
			foundDraft = true
			break
		}
	}
	if !foundDraft {
		t.Fatal("seed PO202601200003 not found")
	}

	drList := apiJSON(t, http.MethodGet, "field/delivery-receipts?page=1&page_size=20", token, nil)
	drItems, _ := drList["items"].([]any)
	foundDR := false
	for _, it := range drItems {
		row, _ := it.(map[string]any)
		if docNo, _ := row["doc_no"].(string); len(docNo) >= 8 && docNo[:8] == "DR202601" {
			foundDR = true
			break
		}
	}
	if !foundDR {
		t.Fatal("seed DR202601 not found")
	}
}

func TestPurchaseOrderSubmitFlow(t *testing.T) {
	waitAPI(t)
	login := apiJSON(t, http.MethodPost, "auth/login", "", map[string]string{
		"username": "admin",
		"password": "admin123",
	})
	token, _ := login["access_token"].(string)

	poList := apiJSON(t, http.MethodGet, "purchase/orders?page=1&page_size=50", token, nil)
	items, _ := poList["items"].([]any)
	var poID string
	for _, it := range items {
		row, _ := it.(map[string]any)
		if row["order_no"] == "PO202601200003" && row["status"] == "draft" {
			poID, _ = row["id"].(string)
			break
		}
	}
	if poID == "" {
		t.Skip("draft PO202601200003 not available (already submitted)")
	}

	updated := apiJSON(t, http.MethodPost, "purchase/orders/"+poID+"/submit", token, nil)
	if updated["status"] != "submitted" {
		t.Fatalf("expected submitted, got %v", updated["status"])
	}
}
