DB_URL := $(shell grep DATABASE_URL api/.env | cut -d '=' -f2)

.PHONY: migrate-up migrate-down migrate-down-to migrate-status migrate-create

migrate-up:
	goose -dir db/migrations postgres "$(DB_URL)" up

migrate-down:
	goose -dir db/migrations postgres "$(DB_URL)" down

migrate-status:
	goose -dir db/migrations postgres "$(DB_URL)" status

migrate-create:
	@read -p "name: " name; \
	goose -dir db/migrations create $$name sql

gen:
	cd ~/dev/fitmentor/api && ogen --target gen --clean ../openapi.yaml