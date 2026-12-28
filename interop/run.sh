#!/bin/sh
# Signs in with two real servers, Dex and Keycloak, in Docker. Not part of
# ./test.sh: it needs Docker and about a minute. Its containers are called
# binx-oauth-dex and binx-oauth-keycloak, and are removed at the end.
set -eu
cd "$(dirname "$0")"

work=$(mktemp -d)

stop() {
  docker rm -f binx-oauth-dex binx-oauth-keycloak >/dev/null 2>&1 || true
  rm -f "$work/shop-realm.json" "$work/key.pem"
  rmdir "$work"
}
trap stop EXIT

wait_for() {
  for _ in $(seq 120); do
    curl -sf "$1" >/dev/null 2>&1 && return 0
    sleep 1
  done
  echo "nothing answers at $1" >&2
  exit 1
}

echo "Dex"
docker run -d --name binx-oauth-dex -p 127.0.0.1:26600:5556 \
  -v "$PWD/dex.yaml:/etc/dex/config.yaml:ro" \
  ghcr.io/dexidp/dex:v2.44.0 dex serve /etc/dex/config.yaml >/dev/null
wait_for http://127.0.0.1:26600/dex/.well-known/openid-configuration
binx run dex.bx

echo "Keycloak"
binx run realm.bx "$work"
docker run -d --name binx-oauth-keycloak -p 127.0.0.1:26601:8080 \
  -v "$work/shop-realm.json:/opt/keycloak/data/import/shop-realm.json:ro" \
  quay.io/keycloak/keycloak:26.4 start-dev --import-realm >/dev/null
wait_for http://127.0.0.1:26601/realms/shop/.well-known/openid-configuration
binx run keycloak.bx "$work"
