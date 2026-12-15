# Go ML Serving and Scaling Platform

Repository: <https://github.com/aiqency/ml-demo>

A small, reproducible fraud scoring demo focused on serving and infrastructure. Python trains a scikit-learn Logistic Regression model against a deterministic synthetic dataset. It exports coefficients and StandardScaler parameters as JSON. A dependency-free Go service loads that artifact and performs inference; Python is never called by the production service.

## Architecture

```mermaid
flowchart LR
  Train[Python synthetic training] -->|model JSON| Artifact[(Versioned artifact)]
  Artifact --> Go[Go REST inference instances]
  Client --> LB[Nginx local load balancer]
  LB --> Go
  Go -->|/metrics| Prom[Prometheus]
  Prom --> Grafana[Grafana dashboard]
  K6[k6 load generator] --> LB
  Go --> K8s[Kubernetes Deployment and Service]
  HPA[HPA CPU target] --> K8s
```

## Components

- `model/training/train.py`: deterministic synthetic data and scikit-learn fit; outputs the Go artifact and Python reference probabilities.
- `internal/model`: artifact validation, input bounds, StandardScaler normalization and logistic regression sigmoid.
- `internal/api` and `internal/service`: HTTP contract and business boundary.
- `internal/metrics`: Prometheus text endpoint plus request and prediction counters.
- `deployments/kubernetes`: two initial replicas, ClusterIP, resource requests/limits, ConfigMap, probes and CPU HPA (2–5 replicas).
- `monitoring`: Prometheus scrape config and auto-provisioned Grafana dashboard.
- `loadtest/script.js`: normal and scale k6 stages.

## Train and run locally

Requires Go 1.22+ and Python 3.10+ for training. Training dependencies are pinned.

```sh
make train
go test ./...
go run ./cmd/server
```

The API listens on `:8080`. Configure `HTTP_ADDR`, `MODEL_PATH`, `READ_TIMEOUT`, `WRITE_TIMEOUT`, `IDLE_TIMEOUT`, and `SHUTDOWN_TIMEOUT` through environment variables.

```sh
curl -s http://localhost:8080/health
curl -s http://localhost:8080/ready
curl -s -X POST http://localhost:8080/predict \
  -H 'Content-Type: application/json' \
  -d '{"amount":5000,"country_risk":0.9,"transactions_last_hour":8,"account_age_days":12}'
curl -s http://localhost:8080/metrics
```

`POST /predict` rejects malformed JSON, unknown fields, trailing JSON values and out-of-range fields with HTTP 400. Model-load failure prevents startup. The handler uses bounded request bodies, server timeouts, structured JSON logs, and graceful SIGINT/SIGTERM shutdown.

## Python to Go model contract

The artifact contains ordered feature names, Logistic Regression coefficients and intercept, StandardScaler `mean_` and `scale_`, threshold, and model version. Go computes `sigmoid(intercept + sum(((x-mean)/scale)*coefficient))`. A demonstration artifact and matching reference fixture are checked in so the service runs immediately. Run `make train` in an environment with the pinned scikit-learn dependencies to replace both with parameters from the fitted synthetic model; the Go parity test then checks the regenerated Python `predict_proba` outputs within `1e-8`.

## Docker Compose

```sh
docker compose up --build
```

The Nginx listener at `http://localhost:8080` balances requests across three Go containers. Prometheus is at <http://localhost:9090>; Grafana is at <http://localhost:3000> (login `admin` / `admin`, change the local demo password after first login). Grafana provisions the Prometheus datasource and dashboard automatically. Use the dashboard named **ML Serving Platform**.

```sh
docker compose down
```

## Kubernetes and autoscaling

The manifests expect a cluster with CPU metrics and a usable container image. For Docker Desktop:

```sh
docker build -t fraud-api:local .
kubectl apply -f deployments/kubernetes/app.yaml
kubectl get pods,svc,hpa
```

For kind, load the local image first: `kind load docker-image fraud-api:local`. Other clusters need the image pushed to a registry and the `image` field changed accordingly.

The HPA uses Kubernetes Metrics API CPU utilization, which requires the **metrics-server** add-on. Install the release appropriate for your cluster using the [metrics-server installation guide](https://github.com/kubernetes-sigs/metrics-server#installation), then verify `kubectl top nodes` and `kubectl top pods`. A Prometheus scrape annotation alone does not provide HPA metrics. The platform HPA uses CPU requests as the utilization denominator, starting with 2 pods and scaling up to 5 at 60% average CPU. Observe with:

```sh
kubectl get hpa fraud-api --watch
kubectl get deployment fraud-api --watch
kubectl top pods
```

Scale testing must target an in-cluster reachable URL, or a forwarded service endpoint. More below.

## Monitoring

Compose Prometheus scrapes all three application instances at five second intervals. Grafana charts request rate, average latency, prediction volume, HTTP errors, and includes CPU, memory and available-replica PromQL panels for Kubernetes environments that scrape cAdvisor and kube-state-metrics. Those node/container series are supplied by cluster monitoring components, not this app; if they are absent those dashboard panels remain empty. Add a Prometheus Kubernetes scrape configuration and install cAdvisor/kube-state-metrics (often bundled by a cluster monitoring stack) to populate them. App-level metrics are available at `/metrics` in both Compose and Kubernetes.

## k6 load tests

Install k6 using the [official installation instructions](https://grafana.com/docs/k6/latest/set-up/install-k6/).

Normal local traffic:

```sh
k6 run -e SCENARIO=normal loadtest/script.js
```

Increased local traffic (the Compose instances demonstrate concurrency, not Kubernetes autoscaling):

```sh
k6 run -e SCENARIO=scale loadtest/script.js
```

To trigger Kubernetes HPA, run the scale profile from a machine with access to the cluster service, for example after port-forwarding:

```sh
kubectl port-forward service/fraud-api 8080:8080
k6 run -e SCENARIO=scale -e BASE_URL=http://localhost:8080 loadtest/script.js
```

Watch the HPA and replicas in another terminal as shown above. Scaling occurs only if CPU crosses target and metrics-server reports usable metrics; the small, fast inference function may need a higher offered load or a lower CPU target to trigger scaling on a local cluster.

## CI and tests

```sh
gofmt -w cmd internal
go vet ./...
go test ./...
go build ./cmd/server
docker build -t fraud-api:local .
```

GitHub Actions runs formatting, vet, tests, build, and Docker image build. Unit tests cover reference parity and invalid model inputs; HTTP tests cover prediction, invalid request bodies, health and readiness. Docker and Kubernetes smoke tests are intentionally not claimed by unit tests.

## Implemented and future work

Implemented: deterministic training, JSON export, Go-only inference, REST endpoints, request validation and timeouts, graceful shutdown, Prometheus app metrics, Docker/Compose, Kubernetes CPU autoscaling manifests, dashboard provisioning, k6 profiles and CI.

Possible next steps: add a cluster-wide Prometheus deployment with Kubernetes discovery, histogram buckets and exemplars, authentication/TLS and rate limiting, model artifact signing and hot reload, and a real cluster load test in CI. This demo has no persistence, auth or financial-grade fraud decisioning.
