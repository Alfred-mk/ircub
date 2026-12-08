package fmis

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

func testJournal(t *testing.T) Journal {

	t.Helper()

	journal, err := BuildJournal(
		time.Now().UTC(),
		"USD",
		"110001",
		[]Collection{
			{
				RevenueCode: "WATER",
				GLCode:      "420001",
				Amount:      decimal.NewFromInt(500),
			},
			{
				RevenueCode: "BUS_LIC",
				GLCode:      "410001",
				Amount:      decimal.NewFromInt(1000),
			},
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	return journal
}

func TestBalancedJournal(t *testing.T) {

	journal := testJournal(t)

	if err := ValidateJournal(journal); err != nil {
		t.Fatal(err)
	}

	expected := decimal.NewFromInt(1500)

	if !journal.Lines[0].Debit.Equal(expected) {
		t.Fatal("incorrect bank debit")
	}
}

func TestUnbalancedJournal(t *testing.T) {

	journal := testJournal(t)

	journal.Lines[0].Debit =
		decimal.NewFromInt(2000)

	if ValidateJournal(journal) == nil {
		t.Fatal("unbalanced journal was accepted")
	}
}

func TestSuccessfulPosting(t *testing.T) {

	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {

				if r.Header.Get("Idempotency-Key") == "" {
					w.WriteHeader(http.StatusBadRequest)
					return
				}

				w.Header().Set(
					"Content-Type",
					"application/json",
				)

				w.Write([]byte(
					`{"reference":"FMIS-001"}`,
				))
			},
		),
	)

	defer server.Close()

	client := &Client{
		URL:  server.URL,
		HTTP: server.Client(),
	}

	result := PostWithRetry(
		context.Background(),
		client,
		testJournal(t),
	)

	if result.Status != "POSTED" ||
		result.FMISReference != "FMIS-001" ||
		result.Attempts != 1 {

		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestRetryThenSuccess(t *testing.T) {

	var attempts atomic.Int32

	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {

				if attempts.Add(1) < 3 {
					w.WriteHeader(
						http.StatusServiceUnavailable,
					)
					return
				}

				w.Write([]byte(
					`{"reference":"FMIS-002"}`,
				))
			},
		),
	)

	defer server.Close()

	client := &Client{
		URL:  server.URL,
		HTTP: server.Client(),
	}

	result := PostWithRetry(
		context.Background(),
		client,
		testJournal(t),
	)

	if result.Status != "POSTED" ||
		result.Attempts != 3 {

		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestMaximumRetries(t *testing.T) {

	var attempts atomic.Int32

	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {

				attempts.Add(1)

				w.WriteHeader(
					http.StatusServiceUnavailable,
				)
			},
		),
	)

	defer server.Close()

	client := &Client{
		URL:  server.URL,
		HTTP: server.Client(),
	}

	result := PostWithRetry(
		context.Background(),
		client,
		testJournal(t),
	)

	if result.Status != "FAILED" ||
		result.Attempts != 3 ||
		attempts.Load() != 3 {

		t.Fatalf("unexpected result: %+v", result)
	}
}
