# go-quest-8-levels

REST API in Go for the Desent Solutions API Quest. Standard library only, in-memory storage.

**Live:** https://api.adiw.my.id

> The API runs on my local machine and is exposed with a Cloudflare Tunnel, because I couldn't find a free hosting platform that doesn't require a credit card. If the URL doesn't respond, my machine may be offline. Please let me know and I'll bring it back up, or run it locally with `go run .`.

## Run

```bash
go run .   # http://localhost:8080
```

## Endpoints

| Method | Path | Notes |
|---|---|---|
| GET | `/ping` | `{"success":true}` |
| POST | `/echo` | Returns the same JSON |
| POST | `/auth/token` | `admin` / `password` → `{"token":"..."}` |
| POST | `/books` | `title`, `author` required → `201` |
| GET | `/books` | Needs `Authorization: Bearer <token>`. Supports `?author=`, `?page=&limit=` |
| GET | `/books/{id}` | `404` if not found |
| PUT | `/books/{id}` | Update → `200` |
| DELETE | `/books/{id}` | `204` |

Errors are JSON: `{"error":"..."}` with `400`, `401`, or `404`.