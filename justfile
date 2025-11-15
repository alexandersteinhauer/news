generate-db:
    cd db && go tool sqlc generate

generate-api:
    cd api && go tool oapi-codegen -config cfg.yaml spec.yaml

generate: generate-db generate-api

migrate-up:
    goose up

migrate-down:
    goose down

run-infra:
    env $(xargs <.env) docker compose up

run-api:
    env $(xargs <.env) go run ./cmd/api

run-worker:
    env $(xargs <.env) go run ./cmd/worker

run-temporal:
    temporal server start-dev
