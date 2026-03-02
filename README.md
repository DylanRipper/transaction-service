## Requirements

To run this project you need to have the following installed:

- [Go](https://golang.org/doc/install) Version 1.23

## Install migrate and migration table 
- Install migrate with tag driver PostgreSQL.
```
$ go install -tags 'postgres file' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

- Run make migration table
```
$ make migration_up_trx_srv
```

## Initiate The Project
- Update the requirements

```
$ go mod tidy
```

## Run Project
- Run transaction service

```
$ go run main.go
```

## Open Swagger
- Open URL swagger in browser

```
http://localhost:9001/trx-srv/v1/swagger/index.html#
```
