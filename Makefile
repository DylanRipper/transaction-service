include .env

export DSN_DB ?= $(DSN_DB)

migration_create_trx_srv:
	migrate create -dir migrations/trx-srv -tz utc -ext sql $(name)

migration_up_trx_srv:
	migrate -path migrations/trx-srv -database ${DSN_DB} -verbose up

migration_down_trx_srv:
	migrate -path migrations/trx-srv -database ${DSN_DB} down $(n)

tidy_doc:
	swag fmt

gen_doc:
	swag init -g main.go