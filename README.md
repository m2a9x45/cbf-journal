#### Setup

```shell
docker-compose up --build
```

```shell
docker exec -i journal-db-1 psql -U lewis -d journal < ./config/users.sql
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

Create a post:

```shell
curl --request POST \
  --url http://localhost:8080/entry/create \
  --header 'Authorization: Bearer {{JWT_TOKEN}}' \
  --header 'Content-Type: application/json' \
  --data '{
  "content": "hi 2"
}'
```
