generate-db:
    cd db && go tool sqlc generate

generate-api:
    cd api && go tool oapi-codegen -config cfg.yaml spec.yaml

generate: generate-db generate-api

migrate-up:
    goose up

migrate-down:
    goose down

run:
    env $(xargs <.env) go run .
