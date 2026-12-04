package scanhttp_test

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"cafe-discovery/internal/persistence/scanhttp"
	"cafe-discovery/internal/persistence/scanread"

	enrichmentrequestv1 "github.com/create2-labs/cafe-contracts/discovery/enrichmentrequest/v1"
	"github.com/google/uuid"
)

var testEnrichmentID = uuid.MustParse("22222222-2222-4222-8222-222222222222")

func newEnrichmentClient(t *testing.T, h http.Handler) *scanhttp.Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return scanhttp.NewClient(scanhttp.Config{BaseURL: srv.URL, Token: testToken, HTTPClient: srv.Client()})
}

func TestApplyEnrichmentTransitionOneRequest(t *testing.T) {
	var n atomic.Int32
	const payload = `{"transition_id":"t-1", "family":"history"}`
	path := scanhttp.V1Base + strings.NewReplacer(
		"{scan_id}", testScanID.String(), "{enrichment_id}", testEnrichmentID.String(),
	).Replace(scanhttp.WalletScanEnrichmentTransition)
	mux := http.NewServeMux()
	mux.HandleFunc("POST "+path, func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		requireBearer(t, r)
		got, _ := io.ReadAll(r.Body)
		if string(got) != payload {
			t.Errorf("body = %q", got)
		}
		_, _ = w.Write([]byte(`{"outcome":"applied","status":"PENDING"}`))
	})
	client := newEnrichmentClient(t, mux)

	for i := 0; i < 2; i++ {
		outcome, status, err := client.ApplyEnrichmentTransition(t.Context(), testUserID, testScanID, testEnrichmentID, []byte(payload))
		if err != nil || outcome != "applied" || status != "PENDING" {
			t.Fatalf("outcome %q status %q err %v", outcome, status, err)
		}
	}
	if got := n.Load(); got != 2 {
		t.Fatalf("physical requests = %d, want 2", got)
	}
}

func TestApplyEnrichmentTransitionStatusAbsent(t *testing.T) {
	client := newEnrichmentClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"outcome":"rejected"}`))
	}))
	outcome, status, err := client.ApplyEnrichmentTransition(t.Context(), testUserID, testScanID, testEnrichmentID, []byte(`{}`))
	if err != nil || outcome != "rejected" || status != "" {
		t.Fatalf("outcome %q status %q err %v", outcome, status, err)
	}
}

func TestApplyEnrichmentTransitionUnavailable(t *testing.T) {
	var n atomic.Int32
	client := newEnrichmentClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	_, _, err := client.ApplyEnrichmentTransition(t.Context(), testUserID, testScanID, testEnrichmentID, []byte(`{}`))
	if !errors.Is(err, scanread.ErrUnavailable) {
		t.Fatalf("err = %v, want ErrUnavailable", err)
	}
	if got := n.Load(); got != 1 {
		t.Fatalf("physical requests = %d, want 1", got)
	}
}

func openItem(overrides map[string]string) string {
	f := map[string]string{
		"enrichment_id": testEnrichmentID.String(),
		"scan_id":       testScanID.String(),
		"user_id":       testUserID.String(),
		"family":        "history",
		"status":        "PENDING",
		"created_at":    "2026-12-01T10:00:00.123456789Z",
	}
	for k, v := range overrides {
		f[k] = v
	}
	return fmt.Sprintf(`{"enrichment_id":%q,"scan_id":%q,"user_id":%q,"family":%q,"status":%q,"created_at":%q}`,
		f["enrichment_id"], f["scan_id"], f["user_id"], f["family"], f["status"], f["created_at"])
}

func TestListOpenEnrichments(t *testing.T) {
	before := time.Date(2026, 12, 1, 12, 0, 0, 500, time.FixedZone("x", 3600))
	second := uuid.MustParse("33333333-3333-4333-8333-333333333333")
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+scanhttp.V1Base+scanhttp.Enrichments, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer "+testToken {
			t.Errorf("authorization = %q", got)
		}
		if _, ok := r.Header["X-User-Id"]; ok {
			t.Error("X-User-Id header set")
		}
		if got, want := r.URL.RawQuery, "created_before=2026-12-01T11%3A00%3A00.0000005Z&limit=50"; got != want {
			t.Errorf("query = %q, want %q", got, want)
		}
		_, _ = fmt.Fprintf(w, `{"items":[%s,%s]}`,
			openItem(nil), openItem(map[string]string{"enrichment_id": second.String(), "status": "RUNNING"}))
	})
	client := newEnrichmentClient(t, mux)

	got, err := client.ListOpenEnrichments(t.Context(), before, 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].EnrichmentID != testEnrichmentID || got[1].EnrichmentID != second {
		t.Fatalf("items = %+v", got)
	}
	first := got[0]
	if first.ScanID != testScanID || first.UserID != testUserID || first.Family != enrichmentrequestv1.FamilyHistory ||
		first.Status != "PENDING" || !first.CreatedAt.Equal(time.Date(2026, 12, 1, 10, 0, 0, 123456789, time.UTC)) {
		t.Fatalf("first = %+v", first)
	}
	if got[1].Status != "RUNNING" {
		t.Fatalf("second status = %q", got[1].Status)
	}
}

func TestListOpenEnrichmentsRejectsMalformedItems(t *testing.T) {
	cases := map[string]map[string]string{
		"enrichment_id": {"enrichment_id": "nope"},
		"scan_id":       {"scan_id": "nope"},
		"user_id":       {"user_id": "nope"},
		"status":        {"status": "DONE"},
		"family":        {"family": "x"},
		"created_at":    {"created_at": "yesterday"},
	}
	for name, override := range cases {
		t.Run(name, func(t *testing.T) {
			client := newEnrichmentClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_, _ = fmt.Fprintf(w, `{"items":[%s,%s]}`, openItem(nil), openItem(override))
			}))
			got, err := client.ListOpenEnrichments(t.Context(), time.Now(), 10)
			if !errors.Is(err, scanread.ErrUnavailable) || got != nil {
				t.Fatalf("got %+v err %v, want nil and ErrUnavailable", got, err)
			}
		})
	}
}

func TestListOpenEnrichmentsRetriesOnce(t *testing.T) {
	var n atomic.Int32
	client := newEnrichmentClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if n.Add(1) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = fmt.Fprintf(w, `{"items":[%s]}`, openItem(nil))
	}))
	got, err := client.ListOpenEnrichments(t.Context(), time.Now(), 10)
	if err != nil || len(got) != 1 {
		t.Fatalf("got %+v err %v", got, err)
	}
	if c := n.Load(); c != 2 {
		t.Fatalf("physical requests = %d, want 2", c)
	}
}
