# golang-echo

## run db migration

```sh
GO_ENV=dev go run migrate/migrate.go
```

## launch

- `docker-compose up`

- access PG admin: <http://localhost:82>

## launch (standalong)

```sh
GO_ENV=dev go run main.go
```
