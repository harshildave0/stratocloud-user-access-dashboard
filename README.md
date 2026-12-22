# StratoCloud User Access Dashboard

A take-home project with a Go API and a React frontend. It displays human
users with their create date, password changed date, last access date, and MFA
status. The two "days since" columns are computed live by the backend on every
request, so they are always current and never hard-coded.

## Features

- Go HTTP API with a `GET /api/users` endpoint (plus `GET /healthz`)
- React table that consumes the API, with loading, error, and empty states
- Summary cards: total users, MFA enabled, stale passwords, inactive users
- Filtering by name search and MFA status, plus a "needs attention only" toggle
- Sorting by name, oldest password, or longest inactive
- Highlighting for users whose password is over a year old, who have not
  accessed in 90+ days, or who do not have MFA enabled
- Unit tests for the Go day-count logic and the `/api/users` handler

## Tech stack

- Backend: Go (standard library only — `net/http`, `encoding/json`)
- Frontend: React + Vite, plain CSS (no UI framework, to keep it light)

## Prerequisites

- Go 1.22 or newer
- Node.js 18 or newer and npm

## How to run locally

You need two terminals: one for the backend, one for the frontend.

### 1. Backend (Go API)

```bash
cd backend
go run .
```

The API starts on <http://localhost:8080>. Check it with:

```bash
curl http://localhost:8080/api/users
```

To use a different port: `PORT=9000 go run .`

### 2. Frontend (React app)

```bash
cd frontend
npm install
npm run dev
```

Open <http://localhost:5173>. In development, Vite proxies `/api` requests to
the Go server on port 8080 (see `frontend/vite.config.js`), so no extra
configuration is needed. If the API runs elsewhere, set
`VITE_API_BASE_URL` (for example `VITE_API_BASE_URL=http://localhost:9000 npm run dev`).

### Run the backend tests

```bash
cd backend
go test ./...
```

### Build the frontend for production

```bash
cd frontend
npm run build
```

## API

`GET /api/users` returns:

```json
{
  "generatedAt": "2026-12-22T20:55:28Z",
  "users": [
    {
      "id": 1,
      "name": "Foo Bar1",
      "createDate": "2020-10-01",
      "passwordChangedDate": "2021-10-01",
      "lastAccessDate": "2025-01-04",
      "mfaEnabled": true,
      "daysSincePasswordChange": 1908,
      "daysSinceLastAccess": 717
    }
  ]
}
```

(The day counts above are illustrative — they are computed from the current
date each time the endpoint is called.)

## Project structure

```text
.
├── backend/
│   ├── go.mod
│   ├── main.go        # API server, sample data, day-count logic
│   └── main_test.go   # unit tests for the logic and handler
└── frontend/
    ├── index.html
    ├── package.json
    ├── vite.config.js # dev server + /api proxy to the Go backend
    └── src/
        ├── main.jsx
        ├── App.jsx    # dashboard: fetch, filters, summary, table
        └── App.css
```

## Design notes and tradeoffs

- **Day counts are computed in the backend, not stored and not computed in
  the browser.** The API is the single source of truth, the values are correct
  no matter which client asks, and the logic is unit-testable. Dates are
  compared at UTC midnight so the result does not change depending on the time
  of day or the viewer's timezone.
- **The handler takes a clock function** (`usersHandler(now func() time.Time)`)
  so tests can pin "today" and assert exact day counts — including the values
  from the example table in the assignment.
- **Sample data lives in memory** in `backend/main.go`, exactly as provided in
  the assignment (including one row whose password date is earlier than its
  create date — it is preserved as given). In a real system this would come
  from a database or an identity provider API, and only the data source would
  change; the response shape would stay the same.
- **Standard library only on the backend.** For one endpoint, a framework
  would add dependency weight without much benefit. Routing, JSON, and CORS
  are all handled with `net/http`.
- **CORS is scoped to the Vite dev origin** (`http://localhost:5173`). In
  production the frontend and API would normally be served from the same
  origin, or the allowed origin would come from configuration.
- **Plain CSS instead of a UI framework.** The assignment lists Material-UI /
  Tailwind as optional; hand-written CSS keeps the bundle small and the
  styling easy to follow. The table uses semantic HTML (`th scope`, labels on
  controls) for accessibility.
- **Filtering and sorting happen on the client** because the dataset is tiny.
  With thousands of users, filtering, sorting, and pagination would move to
  the API as query parameters.
- **Risk thresholds** (password older than 365 days, inactive 90+ days, MFA
  off) are named constants in `frontend/src/App.jsx`, so they are easy to
  tune in one place.

## Possible next steps

- Load users from a database or identity provider instead of in-memory data
- Server-side filtering, sorting, and pagination
- Authentication and role-based access for the dashboard itself
- Frontend component tests and CI running `go test` + `npm run build`
