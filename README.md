# Velocity API

An API on Velocity: JSON in, JSON out, no pages. It starts with a health
route and nothing else: no accounts and no sign in.

## Run it

An app made with `velocity new <name> --api` is ready to run. In a plain clone of
this template:

```console
$ cp .env.example .env
$ go run . db migrate
$ go run .
```

The first run writes an `APP_KEY` to `.env`. In another terminal:

```console
$ curl http://localhost:4000/health
{"status":"ok"}
```

## Routes

| Route | Answer |
|---|---|
| `GET /health` | `{"status":"ok"}`, for a load balancer |
| `GET /api/health` | the same, as the first route under `/api` |

The health routes check no database and no cache, because a slow database
would then take every copy of the app out of service at once.

Add your own routes under `/api` in `routes.go`. `app.DB`, `app.Cache` and
`app.Files` are ready to use there.

## Errors

A handler returns an error and the router answers it. Every error the router
answers has one shape, also for a path no route has:

```console
$ curl http://localhost:4000/nope
{"type":"about:blank","title":"Not Found","status":404,"class":"not found","request_id":"..."}
```

The text of an unexpected error goes to the log, never to the client.

Two answers do not come from a route and are not JSON. Go's server refuses a
request it cannot read, or one with too large headers, in plain text, such as
400 or 431. A path that needs cleaning, such as `//health`, is sent on to `/health`
with a 307 and a line of HTML.

## What is where

| Path | What it holds |
|---|---|
| `main.go`, `config.go`, `drivers.go` | start-up, settings and the drivers `.env` picks from |
| `routes.go` | the routes and the health handler |
| `database/migrations` | your SQL migrations, such as `0001_orders.sql`; `go run . db migrate` runs them |
