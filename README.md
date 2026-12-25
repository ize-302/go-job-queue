# cloud-platform-aws

Production-style Go job-queue API packaged in a non-root distroless docker Docker container fronted by an Nginx reverse proxy and backed by PostgreSQL.

All requests enter through Nginx on ports 8080 and 8443. Nginx redirects HTTP to HTTPS, handles SSL/TLS encryption, attaches client forwarding headers and a request ID, and forwards the requests to the Go service over plain HTTP (http://api:8080)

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
