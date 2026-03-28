# Calorie Tracker

A small full-stack app: **Go** REST API + **PostgreSQL**, **React** (Vite) UI. Intended deployment: API on **Render**, UI on **Vercel**.

## Features

- Pick a date and see total calories plus number of logged items
- Add food name + calories for that day
- Remove entries

## API (Go)

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Health check |
| GET | `/api/entries?date=YYYY-MM-DD` | List entries for a day |
| POST | `/api/entries` | Body: `{ "name", "calories", "eatenOn" }` |
| DELETE | `/api/entries/:id` | Delete an entry |
| GET | `/api/summary?date=YYYY-MM-DD` | Day total + count |

Environment:

- `DATABASE_URL` — PostgreSQL URL (required)
- `PORT` — listen port (Render sets this; default `8080`)
- `FRONTEND_URL` — comma-separated allowed CORS origins (your Vercel URL). If unset, local dev defaults to `http://localhost:5173`.

## Local development

### Database

```bash
docker compose up -d
```

Use:

`postgres://calorie:calorie@localhost:5432/calorie?sslmode=disable`

### Backend

```bash
cd backend
set DATABASE_URL=postgres://calorie:calorie@localhost:5432/calorie?sslmode=disable
set FRONTEND_URL=http://localhost:5173
go run .
```

(On PowerShell, use `$env:DATABASE_URL="..."` instead of `set`.)

### Frontend

```bash
cd frontend
npm install
npm run dev
```

Open `http://localhost:5173`. The Vite dev server proxies `/api` and `/health` to `http://localhost:8080` (see `vite.config.ts`).

## Deploy backend on Render

1. Push this project to GitHub (or GitLab).
2. In Render: **New** → **Blueprint** (or **Web Service** with Docker).
3. If using the included `render.yaml`: connect the repo and apply the blueprint. Create a **PostgreSQL** instance if you are not using the blueprint database block.
4. Set **`FRONTEND_URL`** on the web service to your Vercel URL, e.g. `https://your-app.vercel.app` (no trailing slash). Multiple origins: comma-separated.
5. After deploy, copy the service URL (e.g. `https://calorie-tracker-api.onrender.com`).

## Deploy frontend on Vercel

1. **New Project** → import the same repo.
2. **Root Directory**: `frontend`
3. **Environment variables**: `VITE_API_URL` = your Render API base URL, e.g. `https://calorie-tracker-api.onrender.com` (no trailing slash).
4. Deploy.

Vercel builds with `npm run build` inside `frontend` and serves `dist/`.

## Project layout

```
backend/          Go server, Dockerfile
frontend/         React + Vite
docker-compose.yml
render.yaml       Optional Render Blueprint
```

## License

MIT
