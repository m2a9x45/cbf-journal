#### Setup

```shell
docker-compose up --build
```

```shell
docker exec -i journal-db-1 psql -U lewis -d journal < ./config/users.sql
docker exec -i journal-db-1 psql -U lewis -d journal < ./config/entries.sql
docker exec -i journal-db-1 psql -U lewis -d journal < ./config/stories.sql
```

Create a user:

```shell
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "lewis",
    "password": "123"
  }'
```

Frontend (Vite + React):

```shell
cd web
npm install
npm run dev
```

Create a post:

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
  --data '{ \"month\": \"2026-03\" }'
```
