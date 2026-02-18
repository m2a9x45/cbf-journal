#### Setup

```shell
docker-compose up --build
```

```shell
docker exec -i journal-db-1 psql -U lewis -d journal < ./config/users.sql
```