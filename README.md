# pingpong

Each user gets a unique URL. A request to that URL triggers a mobile push notification for them.

## Structure

- `backend/` — Go HTTP API. Registers devices, issues unique ping URLs, and sends push notifications via Expo's push API.
- `mobile/` — Expo / React Native app. Registers the device for push notifications and displays the user's unique URL.

## Flow

1. Mobile app requests notification permission and gets an Expo push token.
2. App calls `POST /api/register` on the backend with that token, and receives back a unique URL (`/ping/{token}`).
3. Any request to `/ping/{token}` looks up the associated device and sends it a push notification via Expo.

## Running locally

```
cd backend && make run       # starts the API on :8080
cd mobile && npm install && npm start   # starts the Expo dev server
```

Set `EXPO_PUBLIC_API_BASE_URL` in `mobile/.env` (see `.env.example`) to point the app at the backend, and `EXPO_ACCESS_TOKEN` in the backend environment for authenticated Expo push requests.
