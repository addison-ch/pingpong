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

The core flow spans both: the app requests notification permission and obtains an Expo push token, `POST /api/register` creates an account holding that token and returns a unique identifier, and any later request to `/ping/{token}` resolves that identifier to an account and notifies every device on it.

The central modelling decision is that **an `Account` owns many `Device`s, and the ping URL belongs to the account, not the device**. An Expo push token is install-scoped — it changes on reinstall or a new phone — so if the URL were keyed on it, every reinstall would silently break whatever cron job or webhook the URL was pasted into. Keying on the account means swapping phones is just another `devices` row. Do not collapse these back into one table.

The `{token}` in the URL is `Account.Token`, a 128-bit random secret, never `Account.ID`. It is a bearer capability: possession alone authorizes a ping, and there is no other credential.

`Store.AddDevice` exists but no endpoint calls it — attaching a second device requires proving account ownership, and there is no auth yet. That is the intended next step (sign-in, or persisting the account token in the iOS keychain, which survives app deletion).

Backend layering: `cmd/server/main.go` constructs concrete implementations and injects them into `api.NewRouter`; handlers are closures over those interfaces. Two interfaces exist so the dependencies stay swappable:

- `store.Store` — `MemoryStore` is the default; `PostgresStore` is selected only when `DATABASE_URL` is set. Both must stay in sync.
- `notification.Notifier` — `ExpoClient` wraps Expo's push API.

## Current state

Scaffolding. `PostgresStore`'s methods and `ExpoClient.Send` are stubs that return zero values, so the full loop does not work end to end yet — a ping currently succeeds without delivering anything. `backend/go.mod` has no dependencies; adding a Postgres driver is what `postgres.go`'s commented-out import is waiting on.

Known gaps beyond the stubs: `GET /ping/{token}` mutates state, so link prefetchers and Slack unfurls will fire real notifications (POST-only is correct); `ping.go` maps every store error to 404, so a database outage will look like an invalid token; sends are synchronous and unthrottled.

Push notifications only work on a physical device, so the app must reach the backend over a LAN IP rather than `localhost`.
