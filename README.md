# go-job-queue

Production-style Go job-queue API packaged in a non-root distroless docker Docker container fronted by an Nginx reverse proxy and backed by PostgreSQL.

All requests enter through Nginx on ports 8080 and 8443. Nginx redirects HTTP to HTTPS, handles SSL/TLS encryption, attaches client forwarding headers and a request ID, and forwards the requests to the Go service over plain HTTP (http://api:8080)

## How It Works

```mermaid
flowchart TB
    Client["Client"]

    subgraph Stack["Docker Compose Stack"]
        subgraph Nginx["Nginx (nginx:1.27-alpine)"]
            HTTP["Port 8080 (HTTP)"]
            HTTPS["Port 8443 (HTTPS / TLS 1.2-1.3)"]
            HTTP -- "301 Redirect" --> HTTPS
        end

        subgraph API["Go API (distroless non-root /server)"]
            Router["CORS Middleware -> Chi + Huma v2 Router"]
            NoDB["GET /healthz & GET /swagger"]
            Ready["GET /readyz"]
            Jobs["POST /api/jobs & GET /api/jobs/{id}"]
            Store["JobService -> PostgresStore (pgxpool)"]

            Router --> NoDB
            Router --> Ready
            Router --> Jobs
            Jobs --> Store
        end

        subgraph DB["PostgreSQL (postgres:18.7-alpine)"]
            JobsTable[("jobs table (pgdata volume)")]
        end
    end

    Client -- "HTTP :8080" --> HTTP
    Client -- "HTTPS :8443" --> HTTPS
    HTTPS -- "HTTP :8080 + X-Request-ID & forwarded headers" --> Router
    Ready -- "Ping (2s timeout)" --> JobsTable
    Store -- "INSERT (pending) / SELECT by id" --> JobsTable
```

Startup order is gated by Docker healthchecks: `postgres` (`pg_isready`) starts first, then `api` (`/server healthcheck` against `/healthz`), and finally `nginx`.

## docker-compose stack outline

- Go api (app/Dockerfile): Distroless container running only compiled Go binary
  (/server).
- nginx (nginx:1.27-alpine): Alpine container handling HTTPS and proxying requests.
- postgres (postgres:18.7-alpine): Alpine container running the PostgreSQL database.

## Local Quickstart (HTTPS via Nginx)

```bash
# At the project root
mkdir -p nginx/certs
openssl req -x509 -newkey rsa:2048 -nodes \
  -keyout nginx/certs/localhost.key -out nginx/certs/localhost.crt \
  -days 30 -subj "/CN=localhost" -addext "subjectAltName=DNS:localhost,IP:127.0.0.1"
cd app
docker compose up -d --build
cd ..
curl --cacert nginx/certs/localhost.crt https://localhost:8443/healthz
```

## API Endpoints

- `GET /swagger`: Interactive Swagger UI
- `GET /healthz`: Liveness probe (does not query Postgres)
- `GET /readyz`: Readiness probe (pings Postgres with a 2-second timeout)
- `POST /api/jobs`: Enqueue a job with JSON body `{"type": "example", "payload": {}}`
- `GET /api/jobs/{id}`: Fetch a job by numeric ID
