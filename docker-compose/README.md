# CRM Usage


## Setup dev environment

```shell
make start-dev-persistent
make start-dev-system
make start-dev-service
make start-harbor-system
```

## Create and Join Project

```shell
# login as admin and get token 
TOKEN=$(curl -s -X 'POST' \
  'http://127.0.0.1:8084/iam/api/v1/admin/login' \
  -H 'accept: application/json' \
  -H 'Content-Type: application/json' \
  -d '{
  "account": "admin@ci.asus.com",
  "password": "admin"
}' | jq -r .token)


# 建立有 project Sys Code 的專案
PROJECT_ID=$(curl -s -X 'POST' \
  'http://127.0.0.1:8084/iam/api/v1/admin/project' \
  -H 'accept: application/json' \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
  "displayName": "TCI111222",
  "extra": {"iservice": {"projectSysCode": "TCI111222"}}
}' | jq -r .projectId)



# add user to project

curl -s -X 'POST' \
  'http://127.0.0.1:8084/iam/api/v1/admin/membership' \
  -H 'accept: application/json' \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d "{\"projectId\": \"$PROJECT_ID\", \"userId\": \"4990ccdb-a9b1-49e5-91df-67c921601d81\"}"
```

## Docker Image operation


```shell
docker login 127.0.0.1:18107

Username: system@ci.asus.com
Password: system


docker tag d397a5249831 127.0.0.1:18107/tci111222/ldap:0.0.5
docker push 127.0.0.1:18107/tci111222/ldap:0.0.5

docker logout 127.0.0.1:18107

```
