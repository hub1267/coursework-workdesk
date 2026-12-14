#!/bin/sh
set -eu
export COMPOSE_PROJECT_NAME=workdeskqa WEB_PORT=18089 APP_ENV=development COOKIE_SECURE=false
export MONGODB_DATABASE="qa_$(openssl rand -hex 6)"
docker compose -f compose.yaml -f compose.dev.yaml up -d --wait --build
sh scripts/seed.sh
export TEST_MONGO_URI='mongodb://127.0.0.1:27028/?replicaSet=rs0&directConnection=true&serverSelectionTimeoutMS=4000'
(cd backend && go test -count=1 -coverpkg=./internal/... -v ./...)
(cd frontend && npm run e2e)
