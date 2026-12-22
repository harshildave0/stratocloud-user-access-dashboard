package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"
)

// User is one row of the sample data provided in the assignment.
// Dates are stored as dates only (YYYY-MM-DD); the "days since" values are
// computed at request time so they are always live, never hard-coded.
type User struct {
	ID                  int    `json:"id"`
	Name                string `json:"name"`
	CreateDate          string `json:"createDate"`
	PasswordChangedDate string `json:"passwordChangedDate"`
	LastAccessDate      string `json:"lastAccessDate"`
	MFAEnabled          bool   `json:"mfaEnabled"`
}

// UserResponse is what the API returns: the stored fields plus the two
// live-computed day counts.
type UserResponse struct {
	User
	DaysSincePasswordChange int `json:"daysSincePasswordChange"`
	DaysSinceLastAccess     int `json:"daysSinceLastAccess"`
}

type usersResponse struct {
	GeneratedAt string         `json:"generatedAt"`
	Users       []UserResponse `json:"users"`
}

// Sample data from the assignment, preserved exactly as provided.
var users = []User{
	{ID: 1, Name: "Foo Bar1", CreateDate: "2020-10-01", PasswordChangedDate: "2021-10-01", LastAccessDate: "2025-01-04", MFAEnabled: true},
	{ID: 2, Name: "Foo1 Bar1", CreateDate: "2019-09-20", PasswordChangedDate: "2019-09-23", LastAccessDate: "2025-02-08", MFAEnabled: false},
	{ID: 3, Name: "Foo2 Bar2", CreateDate: "2022-02-03", PasswordChangedDate: "2022-02-03", LastAccessDate: "2025-02-12", MFAEnabled: false},
	{ID: 4, Name: "Foo3 Bar3", CreateDate: "2023-03-07", PasswordChangedDate: "2023-03-09", LastAccessDate: "2022-01-03", MFAEnabled: true},
	{ID: 5, Name: "Foo Bar4", CreateDate: "2018-04-08", PasswordChangedDate: "2020-04-12", LastAccessDate: "2022-10-04", MFAEnabled: false},
	{ID: 6, Name: "Human1", CreateDate: "2018-04-08", PasswordChangedDate: "2024-06-02", LastAccessDate: "2025-01-03", MFAEnabled: true},
	{ID: 7, Name: "Human2", CreateDate: "2018-04-08", PasswordChangedDate: "2022-08-22", LastAccessDate: "2025-05-03", MFAEnabled: false},
	{ID: 8, Name: "Human3", CreateDate: "2025-04-08", PasswordChangedDate: "2024-06-02", LastAccessDate: "2025-05-23", MFAEnabled: true},
}

const dateLayout = "2006-01-02"

// daysSince returns whole days between a YYYY-MM-DD date and "now".
// Both sides are truncated to UTC midnight so the result does not depend
// on the time of day the request happens to arrive.
func daysSince(date string, now time.Time) (int, error) {
	parsed, err := time.ParseInLocation(dateLayout, date, time.UTC)
	if err != nil {
		return 0, err
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	return int(today.Sub(parsed).Hours() / 24), nil
}

func buildUsers(now time.Time) ([]UserResponse, error) {
	result := make([]UserResponse, 0, len(users))
	for _, u := range users {
		sincePassword, err := daysSince(u.PasswordChangedDate, now)
		if err != nil {
			return nil, err
		}
		sinceAccess, err := daysSince(u.LastAccessDate, now)
		if err != nil {
			return nil, err
		}
		result = append(result, UserResponse{
			User:                    u,
			DaysSincePasswordChange: sincePassword,
			DaysSinceLastAccess:     sinceAccess,
		})
	}
	return result, nil
}

// usersHandler takes a clock function so tests can pin "today" and assert
// exact day counts. In production it is time.Now.
func usersHandler(now func() time.Time) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		current := now().UTC()
		computed, err := buildUsers(current)
		if err != nil {
			log.Printf("building users: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(usersResponse{
			GeneratedAt: current.Format(time.RFC3339),
			Users:       computed,
		}); err != nil {
			log.Printf("encoding users: %v", err)
		}
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// withCORS allows the Vite dev server (localhost:5173) to call the API.
// In production the frontend and API would normally share an origin or the
// allowed origin would come from configuration.
func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func newMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/users", usersHandler(time.Now))
	mux.HandleFunc("/healthz", healthHandler)
	return withCORS(mux)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("backend listening on http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, newMux()))
}
