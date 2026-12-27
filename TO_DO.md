# Phase 3A — Redis Cache-Aside TODO

- [x] Add `REDIS_ADDR` and `REDIS_PASSWORD` to `server.environment` in `compose.yml`
- [x] Add Go Redis client (`go get github.com/redis/go-redis/v9`)
- [x] Connect `redis.NewClient` in `cmd/server/main.go` and ping on startup
- [x] Update `GET /purchases/ranking` (`handlePurchaseRanking`) to check Redis (`purchases:ranking:1h`) first, and on `redis.Nil` query Postgres, cache JSON with a `30s` TTL (`rdb.Set`), and return `200 OK`
- [x] *(Optional)* Wrap the DB fallback in `singleflight.Group` to prevent cache stampedes on TTL expiry
- [x] Rebuild and start stack (`docker compose up -d --build`)
- [x] Run Locust load test and capture `./scripts/snapshot.sh "Phase 3a — Redis 30s Cache"`
