# url-shortener

> URL shortener with real-time click tracking, built with Go, Redis and React.

Paste a long URL, get a short code, share it. Every redirect is counted and displayed in a live dashboard. The backend is a stateless Go API; Redis handles both storage and atomic click counters.

---

## Why this stack

| Concern | Choice | Reason |
|---|---|---|
| API | Go + Gin | Low memory footprint, fast startup, idiomatic HTTP routing |
| Storage | Redis 7 | Atomic `INCR` for counters, sub-millisecond reads, no schema migrations |
| Frontend | React 18 + TypeScript + Vite | Type-safe UI, instant HMR during development |
| Container | Docker Compose | Single command to start Redis + API + frontend |

---

## Architecture

```
Browser
  │
  ├── POST /shorten        → Go API → Redis SET url:<code>
  │                                 → Redis LPUSH urls:all
  │
  ├── GET  /<code>         → Go API → Redis GET url:<code>
  │                                 → Redis INCR stats:<code>
  │                                 → 301 redirect
  │
  ├── GET  /api/stats/<code> → Go API → Redis GET + stats
  │
  └── GET  /api/urls         → Go API → Redis LRANGE + bulk GET
```

Each URL entry stores: `code`, `longUrl`, `createdAt`. Click counts live in a separate `stats:<code>` key so reads and increments never block each other.

---

## Project structure

```
url-shortener/
├── backend/
│   ├── main.go              # server bootstrap, routes, CORS
│   ├── handler/handler.go   # HTTP handlers
│   ├── store/redis.go       # Redis operations
│   └── shortener/shortener.go  # random code generator (base64 URL-safe, 6 chars)
├── frontend/
│   └── src/
│       ├── App.tsx          # main UI: shorten form + URL list
│       ├── api.ts           # fetch wrappers
│       └── types.ts         # shared TypeScript types
└── docker-compose.yml
```

---

## Running locally

**Requirements:** Docker and Docker Compose.

```bash
git clone https://github.com/GabrielAugustoNC/url-shortener.git
cd url-shortener
docker compose up --build
```

| Service | URL |
|---|---|
| Frontend | http://localhost:5173 |
| API | http://localhost:8080 |

**Without Docker** (requires a local Redis instance):

```bash
# Start only Redis
docker compose up redis -d

# Backend
cd backend
go run .

# Frontend (separate terminal)
cd frontend
npm install
npm run dev
```

---

## API reference

| Method | Route | Description |
|---|---|---|
| `POST` | `/shorten` | Create a short URL |
| `GET` | `/:code` | Redirect to the original URL (increments click counter) |
| `GET` | `/api/stats/:code` | Get stats for a specific code |
| `GET` | `/api/urls` | List all shortened URLs with click counts |
| `DELETE` | `/api/urls/:code` | Delete a short URL |

### POST /shorten

```json
{
  "url": "https://example.com/very/long/path?with=query&params=too"
}
```

**Response `201 Created`:**

```json
{
  "code": "aB3xYz",
  "shortUrl": "http://localhost:8080/aB3xYz",
  "longUrl": "https://example.com/very/long/path?with=query&params=too"
}
```

### GET /api/stats/:code

```json
{
  "code": "aB3xYz",
  "longUrl": "https://example.com/...",
  "createdAt": "2025-01-15T10:30:00Z",
  "clicks": 42
}
```

---

## Code generation

Codes are generated using `crypto/rand` encoded as base64 URL-safe characters, truncated to 6 characters. The collision probability at 1 million URLs is below 0.5% — acceptable for a demo; a production system would add a retry loop on `SET NX`.
