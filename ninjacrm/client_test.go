package ninjacrm

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchLeadsSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/leads" {
			t.Fatalf("expected path /api/v1/leads, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[
			{"id": 1, "category_id": 1, "status": "in_progress"},
			{"id": 2, "category_id": 2, "status": "backlog"},
			{"id": 3, "category_id": 1, "status": "won"}
		]`))
	}))
	defer srv.Close()

	leads, err := FetchLeads(srv.URL, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(leads) != 3 {
		t.Fatalf("expected 3 leads, got %d", len(leads))
	}
}

func TestFetchLeadsMissingURL(t *testing.T) {
	_, err := FetchLeads("", "/api/v1/leads")
	if err == nil {
		t.Fatal("expected error when baseURL is empty")
	}
}

func TestFetchLeadsHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	_, err := FetchLeads(srv.URL, "/api/v1/leads")
	if err == nil {
		t.Fatal("expected error on 500 response")
	}
}

func TestSummarizeLeads(t *testing.T) {
	leads := []Lead{
		{CategoryID: 2, Status: "backlog"},
		{CategoryID: 1, Status: "in_progress"},
		{CategoryID: 1, Status: "in_progress"},
		{CategoryID: 1, Status: "won"},
		{CategoryID: 0, Status: ""},
	}

	categoryNames := map[int]string{
		1: "Coaching",
	}

	summaries, total := SummarizeLeads(leads, categoryNames)
	if total != 5 {
		t.Fatalf("expected total 5, got %d", total)
	}
	if len(summaries) != 3 {
		t.Fatalf("expected 3 categories, got %d", len(summaries))
	}

	// Sorted alphabetically: Category 2, Coaching, Uncategorized
	if summaries[0].Category != "Category 2" || summaries[0].Total != 1 {
		t.Fatalf("unexpected first summary: %+v", summaries[0])
	}
	if summaries[1].Category != "Coaching" || summaries[1].Total != 3 {
		t.Fatalf("unexpected second summary: %+v", summaries[1])
	}
	if summaries[1].Stages[0].Stage != "in_progress" || summaries[1].Stages[0].Count != 2 {
		t.Fatalf("unexpected stage count: %+v", summaries[1].Stages[0])
	}
	if summaries[2].Category != "Uncategorized" || summaries[2].Stages[0].Stage != "Unstaged" {
		t.Fatalf("unexpected fallback summary: %+v", summaries[2])
	}
}
