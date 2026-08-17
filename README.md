# Go CORS Proxy

A lightweight, zero-dependency, self-hosted CORS proxy written in Go standard library. Designed to sit in front of third-party APIs or tile servers that lack permissive Cross-Origin Resource Sharing (`Access-Control-Allow-Origin`) headers—making them easily consumable by web frontends, home dashboards, and browser extensions without relying on public rate-limited proxy services.

## Features

- **Zero External Dependencies:** Built strictly using Go's `net/http` and `net/http/httputil` standard packages.
- **Permissive Header Injection:** Injects `Access-Control-Allow-Origin: *` and handles `OPTIONS` preflight requests automatically.
- **Minimal Footprint:** Compiles to a static binary inside a multi-stage Alpine Docker container (< 15MB total size).
- **Header Sanitization:** Strips incoming `Origin` and `Referer` headers before forwarding upstream to prevent origin-based blocking or 403 errors.

---

## Usage

Pass the target URL in the query string format `/?https://target-domain.com/path`:

```http
GET http://localhost:8080/?[https://www.meteoswiss.admin.ch/product/output/radar/IMAGE.png](https://www.meteoswiss.admin.ch/product/output/radar/IMAGE.png)
```

Preflight (OPTIONS)
All OPTIONS requests automatically return HTTP 200 OK with wildcards for origins, headers, and standard methods (GET, OPTIONS).

## Deployment

### Option A: Run via Docker (GHCR)

```Bash
docker run -d \
  --name cors-proxy \
  --network bridge \
  -p 8080:8080 \
  --restart unless-stopped \
  ghcr.io/<your-github-username>/<your-repo-name>:latest
```
Note: Ensure your GHCR Package Visibility is set to Public in your GitHub repository settings under Packages if pulling without authenticating Docker.

### Option B: Build & Run Locally
Prerequisites
Go 1.22+

```Bash
# Run locally
go run main.go

# Or build the binary
go build -o cors-proxy main.go
./cors-proxy
```

## Build Local Docker Image
```Bash
docker build -t local-cors-proxy .
docker run -d -p 8080:8080 local-cors-proxy
```

## License
MIT License
