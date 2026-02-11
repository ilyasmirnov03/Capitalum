# Capitalum API

This is an API for the Capitalum app. It is written in Go and connects to a PostgreSQL database.

## Database

Everything is managed through the Makefile.

Server code and database are linked using the sqlc utility. It will generate type safe reflection of the database as well as the queries through a command:

```shell
make sqlc
```

To create a migration, run:

```shell
make migrate-create
```

To run migrations, run:

```shell
make migrate-up
```
