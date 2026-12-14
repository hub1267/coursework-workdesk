#!/bin/sh
set -eu
umask 077
if [ ! -s .demo-password ]; then
  openssl rand -hex 12 > .demo-password
fi
DEMO_PASSWORD=$(cat .demo-password)
export DEMO_PASSWORD
docker compose exec -T -e DEMO_PASSWORD api /workdesk seed
