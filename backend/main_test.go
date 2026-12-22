package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestDaysSince(t *testing.T) {
	now := time.Date(2025, 5, 18, 15, 30, 0, 0, time.UTC)

	tests := []struct {
		date string
		want int
	}{
		{"2025-05-18", 0},
		{"2025-05-17", 1},
		{"2021-10-01", 1325}, // matches the example table for Foo Bar1
		{"2025-01-04", 134},  // matches the example table for Foo Bar1
	}

	for _, tt := range tests {
		got, err := daysSince(tt.date, now)
		if err != nil {
			t.Fatalf("daysSince(%q) returned error: %v", tt.date, err)
		}
		if got != tt.want {
			t.Errorf("daysSince(%q) = %d, want %d", tt.date, got, tt.want)
		}
	}
}

func TestDaysSinceInvalidDate(t *testing.T) {
	if _, err := daysSince("18-05-2025", time.Now()); err == nil {
		t.Fatal("expected an error for an invalid date format")
	}
}

func TestUsersHandler(t *testing.T) {
	fixedNow := func() time.Time {
		return time.Date(2025, 5, 18, 12, 0, 0, 0, time.UTC)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/users", nil)
	rec := httptest.NewRecorder()
	usersHandler(fixedNow).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}

	var body usersResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decoding response: %v", err)
	}
	if len(body.Users) != 8 {
		t.Fatalf("got %d users, want 8", len(body.Users))
	}

	first := body.Users[0]
	if first.Name != "Foo Bar1" || !first.MFAEnabled {
		t.Errorf("unexpected first user: %+v", first)
	}
	if first.DaysSincePasswordChange != 1325 {
		t.Errorf("DaysSincePasswordChange = %d, want 1325", first.DaysSincePasswordChange)
	}
	if first.DaysSinceLastAccess != 134 {
		t.Errorf("DaysSinceLastAccess = %d, want 134", first.DaysSinceLastAccess)
	}
}

func TestUsersHandlerRejectsNonGET(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/users", nil)
	rec := httptest.NewRecorder()
	usersHandler(time.Now).ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}
