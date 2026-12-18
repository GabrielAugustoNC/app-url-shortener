# 🔗 URL Shortener

> A URL shortener with click tracking, built with **Go**, **Redis** and **React** — with the support of **Claude AI (Anthropic)**.

---

## About

**URL Shortener** was built as a focused exercise in using Redis beyond simple caching. The goal was to explore atomic counters, pipelined writes and key design in a real use case — not just as a cache layer in front of a SQL database.

The result is a working shortener: paste a long URL, get a short code, share it, and watch the click count go up in real time.

---

## Tech Stack

| Layer | Stack |
|---|---|
| Frontend | React 18 · TypeScript · Vite |
| Backend | Go 1.22 · Gin |
| Storage | Redis 7 |
| Container | Docker Compose |

---

## Features

- 🔗 Shorten any URL to a 6-character code
- 📊 Per-URL click counter updated on every redirect
- 📋 Copy short URL to clipboard with one click
- 🗑️ Delete URLs from the dashboard
- 📄 List all shortened URLs with stats

---

## Architecture

```
Browser
  ├── POST /shorten        → Go API → Redis SET url:<code>
  │                                 → Redis LPUSH urls:all
  ├── GET  /:code          → Go API → Redis GET  url:<code>
  │                                 → Redis INCR stats:<code>
  │                                 → 301 redirect
  └── GET  /api/urls       → Go API → Redis LRANGE + bulk GET
```

Each URL entry is stored as a JSON blob under `url:<code>`. The click counter lives in a separate `stats:<code>` key so increments never contend with reads of the entry data. All writes on creation go through a single Redis pipeline.

---

## Built with AI Support

This project was built with **Claude Code** by [Anthropic](https://anthropic.com) as a study object. Claude acted as:

- 🏗️ **Architect** — defining the Redis key schema and pipeline strategy
- ⚡ **Pair programmer** — generating Go handlers, store layer and React UI
- 🐛 **Debugger** — diagnosing CORS, Redis Nil handling and type mismatches

---

## Getting Started

```bash
# Start everything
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
cd backend && go run .

# Frontend
cd frontend && npm install && npm run dev
```

---

## Project Structure

```
url-shortener/
├── backend/
│   ├── main.go               # server bootstrap, routes, CORS
│   ├── handler/handler.go    # HTTP handlers
│   ├── store/redis.go        # Redis operations
│   └── shortener/shortener.go  # random code generator
└── frontend/
    └── src/
        ├── App.tsx           # shorten form + URL list
        ├── api.ts            # fetch wrappers
        └── types.ts          # shared TypeScript types
```

---

## API Reference

| Method | Route | Description |
|---|---|---|
| `POST` | `/shorten` | Create a short URL |
| `GET` | `/:code` | Redirect to the original URL |
| `GET` | `/api/stats/:code` | Get stats for a code |
| `GET` | `/api/urls` | List all URLs with click counts |
| `DELETE` | `/api/urls/:code` | Delete a URL |

```bash
# Create
curl -X POST http://localhost:8080/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://example.com/very/long/path"}'

# Response
{ "code": "aB3xYz", "shortUrl": "http://localhost:8080/aB3xYz", "longUrl": "..." }
```
