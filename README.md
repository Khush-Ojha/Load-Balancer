# Go Load Balancer

An HTTP reverse proxy that distributes requests across healthy backends in round-robin order. If a backend stops accepting connections, the proxy skips it until a TCP health check succeeds.

```mermaid
flowchart LR
    Client -->|HTTP| Proxy[Go proxy on port 8000]
    Proxy --> A[Backend 1]
    Proxy --> B[Backend 2]
    Proxy --> C[Backend 3]
```

## See the rotation locally

Use Go 1.25.1 or newer. The demo needs ports `8000` and `8081–8083`. Run the Go programs by filename because each has its own `main` function.

**Terminal 1 · Start the three sample backends**

```sh
git clone https://github.com/Khush-Ojha/Load-Balancer.git
cd Load-Balancer
go run test_servers.go
```

**Terminal 2 · Start the proxy** from the same directory.

```sh
go run main.go
```

**Terminal 3 · Send three requests**

```sh
curl http://localhost:8000/
curl http://localhost:8000/
curl http://localhost:8000/
```

With a fresh proxy and all three servers up, the first three requests produce this rotation.

```text
Hello from Server :8082
Hello from Server :8083
Hello from Server :8081
```

The [selector](main.go#L75) increments its counter before choosing a backend, so the first request goes to the second server. To use your own backends, set `SERVERS` before starting the proxy. Use comma-separated URLs with explicit ports and no spaces, such as `http://localhost:9001,http://localhost:9002`.

## Test failover with Docker Compose

Stop the local Go processes first. [Compose](docker-compose.yml) runs the proxy and three independent backends. Each response includes a `Hostname` field identifying the backend.

```sh
docker compose up --build -d
curl http://localhost:8000/
docker compose stop be2
```

Check `docker compose logs lb` until you see `http://be2:80 [down]`. Repeat the curl request a few times. Only `backend-1` and `backend-3` should respond.

```sh
docker compose start be2
```

After the next successful health check, `backend-2` should appear again. Run `docker compose down` to remove the demo containers.

<details>
<summary>See the three backend responses</summary>

![First container reports Hostname backend-1](image.png)
![Second container reports Hostname backend-2](image-1.png)
![Third container reports Hostname backend-3](image-2.png)

</details>

## What happens on failure?

| Event | Proxy behavior |
| --- | --- |
| A request hits an unreachable backend | The [proxy error handler](main.go#L47) marks it down and returns HTTP 503 without retrying that request. |
| All backends are down | The [request handler](main.go#L126) returns HTTP 503 with `Service not available`. |
| A backend accepts TCP connections again | The next successful [health check](main.go#L99) returns it to the rotation. |

Checks run sequentially with a two-second connection timeout per backend and a 20-second pause between rounds. A successful TCP connection shows that the port is open. The check does not inspect the HTTP response.

In a [routing test](https://github.com/Khush-Ojha/Khush-Ojha/blob/2a764b0c1640a0f2245a8a3c5f0cf9955e82a0f3/evidence/README.md#backend-selection), the two healthy backends each received 1,500 of 3,000 selections. After recovery, all three received 1,000 each. These counts measure the selector in memory.
