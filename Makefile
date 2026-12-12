.PHONY: test lint rules helm tf up down chaos-errors chaos-latency chaos-off

test:            ## Go unit tests with race detector
	go test -race ./...

lint:            ## gofmt + vet + staticcheck
	test -z "$$(gofmt -l .)"
	go vet ./...
	go run honnef.co/go/tools/cmd/staticcheck@2025.1.1 ./...

rules:           ## Validate and unit-test Prometheus SLO rules, then sync them into the Helm chart
	promtool check rules observability/prometheus/slo-rules.yml
	promtool test rules observability/prometheus/slo-rules.test.yml
	cp observability/prometheus/slo-rules.yml deploy/helm/catalog-api/files/slo-rules.yml

helm:            ## Lint and render the Helm chart
	helm lint deploy/helm/catalog-api
	helm template demo deploy/helm/catalog-api | kubeconform -strict -summary -ignore-missing-schemas

tf:              ## Terraform fmt + validate (no backend, no cloud access needed)
	cd deploy/terraform && terraform fmt -check && terraform init -backend=false -input=false && terraform validate

up:              ## Start the local observability lab
	docker compose up -d --build

down:            ## Stop the lab and drop its volumes
	docker compose down --volumes

chaos-errors:    ## Make 20% of requests fail (trips the availability fast-burn page)
	curl -fsS -X PUT localhost:8080/admin/chaos -d '{"error_rate":0.2}'

chaos-latency:   ## Make 30% of requests take 500ms (trips the latency fast-burn page)
	curl -fsS -X PUT localhost:8080/admin/chaos -d '{"latency_rate":0.3,"latency_ms":500}'

chaos-off:       ## Turn fault injection off
	curl -fsS -X PUT localhost:8080/admin/chaos -d '{}'
