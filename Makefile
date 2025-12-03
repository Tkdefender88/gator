
.PHONY: build

build:
	@go build -o gator .

clean:
	@rm gator

migrate_up:
	@goose -dir sql/schema postgres "postgres://admin:secret@localhost:5432/gator" up

migrate_down:
	@goose -dir sql/schema postgres "postgres://admin:secret@localhost:5432/gator" down

generate:
	@sqlc generate
