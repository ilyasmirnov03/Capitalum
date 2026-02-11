.PHONY: sqlc migrate-create migrate-up

sqlc:
	go run github.com/sqlc-dev/sqlc/cmd/sqlc@latest generate

migrate-create:
	@test -n "$(NAME)" || (echo "NAME= is required (e.g. NAME=add_users)"; exit 1)
	migrate create -ext sql -dir internal/database/migrations -seq $(NAME)

migrate-up:
	migrate -path internal/database/migrations -database "postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@$(POSTGRES_HOST):$(POSTGRES_PORT)/$(POSTGRES_DB)?sslmode=$(POSTGRES_SSLMODE)" up
