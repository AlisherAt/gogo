# go-epl

Concurrent web server in Go with thread-safe operations, background worker, and graceful shutdown.

## Endpoints
- `POST /data` - store JSON key/value pairs
- `GET /data` - return all stored data
- `DELETE /data/{key}` - delete a key
- `GET /stats` - server statistics

## Run
```bash
cd "go-epl"
go run main.go
```

## Examples
```bash
# Store data
curl -X POST http://localhost:8080/data \
  -H "Content-Type: application/json" \
  -d '{"name":"John","age":"30"}'

# Get data
curl http://localhost:8080/data

# Stats
curl http://localhost:8080/stats

# Delete key
curl -X DELETE http://localhost:8080/data/name
```
