# CBF Journal

Full‑stack journaling app. Capture the top 3 moments of each day and generate a monthly wrapped story.

## Prereqs
- Docker Desktop (for API + Postgres)
- Node.js 18+ (for the frontend)

## Quickstart (Docker)

1. Start API + DB:

```shell
docker compose up -d --build
```

2. Create tables:

```shell
docker compose exec -T db psql -U lewis -d journal < ./config/users.sql
docker compose exec -T db psql -U lewis -d journal < ./config/entries.sql
docker compose exec -T db psql -U lewis -d journal < ./config/stories.sql
```

3. Start frontend:

```shell
cd web
npm install
npm run dev
```

Open `http://localhost:5173`.

## Environment

The API reads environment variables from Docker Compose:

- `PORT` (default `8080`)
- `DB_CONN` (e.g. `postgres://lewis:lewispass@db:5432/journal?sslmode=disable`)
- `JWT_SECRET_KEY` (any strong secret)

## API usage (examples)

Register:

```shell
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "lewis",
    "password": "123"
  }'
```

Login:

```shell
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "lewis",
    "password": "123"
  }'
```

Create entry:

```shell
curl --request POST \
  --url http://localhost:8080/entry/create \
  --header 'Authorization: Bearer {{JWT_TOKEN}}' \
  --header 'Content-Type: application/json' \
  --data '{
  "moments": ["Won a new client", "Ate lunch outside", "Closed the day calmly"],
  "note": "Felt productive and grounded."
}'
```

List entries:

```shell
curl --request GET \
  --url 'http://localhost:8080/entry/list?month=2026-03' \
  --header 'Authorization: Bearer {{JWT_TOKEN}}'
```

Create monthly story:

```shell
curl --request POST \
  --url http://localhost:8080/story/create \
  --header 'Authorization: Bearer {{JWT_TOKEN}}' \
  --header 'Content-Type: application/json' \
  --data '{ "month": "2026-03" }'
```

Get story:

```shell
curl --request GET \
  --url http://localhost:8080/story/{story_id} \
  --header 'Authorization: Bearer {{JWT_TOKEN}}'
```
