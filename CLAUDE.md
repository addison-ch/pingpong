# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

Backend (`backend/`):
- `make run` — start the API on :8080
- `make build` / `make test`

Full stack: `docker compose up --build` (API + Postgres, schema auto-applied from `backend/migrations/`).

Mobile (`mobile/`): `npm install && npm start`.

## Architecture

Two independent pieces, joined only by the HTTP API — there is no shared code or build between them.

The core flow spans both: the app requests notification permission and obtains an Expo push token, `POST /api/register` persists that token and returns a unique `/ping/{token}` URL, and any later request to that URL resolves the token back to a device and pushes to it. The `{token}` in the URL is the user's `Token` (a random secret), not their `ID` — that distinction is what makes the URL unguessable.

Backend layering: `cmd/server/main.go` constructs concrete implementations and injects them into `api.NewRouter`; handlers are closures over those interfaces. Two interfaces exist so the dependencies stay swappable:

- `store.Store` — `MemoryStore` is the default; `PostgresStore` is selected only when `DATABASE_URL` is set. Both must stay in sync.
- `notification.Notifier` — `ExpoClient` wraps Expo's push API.

## Current state

Scaffolding. `PostgresStore`'s methods and `ExpoClient.Send` are stubs that return zero values, so the full loop does not work end to end yet — a ping currently succeeds without delivering anything. `backend/go.mod` has no dependencies; adding a Postgres driver is what `postgres.go`'s commented-out import is waiting on. The base URL in `handlers/register.go` is hardcoded.

Push notifications only work on a physical device, so the app must reach the backend over a LAN IP rather than `localhost`.
