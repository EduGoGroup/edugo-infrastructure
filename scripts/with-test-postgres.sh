#!/usr/bin/env bash
# with-test-postgres.sh — UN Postgres para toda la integración de postgres/ (make test-integration).
#
#   scripts/with-test-postgres.sh <comando…>
#
# Arranca un postgres:15-alpine (superusuario test/test, puerto efímero en 127.0.0.1), espera a que
# acepte conexiones por TCP, exporta EDUGO_TEST_PG_ADDR=127.0.0.1:<puerto> y corre el comando. Cada
# prueba pide su propia base vacía a ese servidor (postgres/internal/pgtest). El contenedor se borra al
# salir, pase lo que pase. El código de salida es el del comando. Los paquetes corren en paralelo, cada
# uno en sus bases, así que el servidor admite 300 conexiones en vez de 100.
set -euo pipefail

IMAGE="${EDUGO_TEST_PG_IMAGE:-postgres:15-alpine}"
NAME="edugo-it-postgres-$$"
TIMEOUT=90

[ "$#" -gt 0 ] || { echo "uso: $0 <comando…>" >&2; exit 2; }

# Con un servidor ya dado (EDUGO_TEST_PG_ADDR=host:puerto, superusuario test/test), no se arranca nada.
# Es el camino cuando Docker no corre en esta máquina: con el contexto `mint`, el puerto se publicaría en
# el 127.0.0.1 de mint, no en el de la Mac; ahí hace falta un túnel o un servidor propio.
if [ -n "${EDUGO_TEST_PG_ADDR:-}" ]; then
  echo "Postgres de integración: el dado en EDUGO_TEST_PG_ADDR ($EDUGO_TEST_PG_ADDR)"
  exec "$@"
fi

cleanup() { docker rm -fv "$NAME" >/dev/null 2>&1 || true; }
trap cleanup EXIT; trap 'exit 130' INT; trap 'exit 143' TERM

docker run -d --rm --name "$NAME" \
  --tmpfs /var/lib/postgresql/data:rw,size=1g \
  -e POSTGRES_USER=test -e POSTGRES_PASSWORD=test \
  -p 127.0.0.1::5432 "$IMAGE" -c max_connections=300 -c max_wal_size=128MB >/dev/null

# Durante la inicialización, la imagen levanta un servidor temporal que solo escucha por socket: por eso
# pg_isready va por TCP (-h 127.0.0.1), y solo responde cuando el servidor definitivo está arriba.
port=""
for _ in $(seq 1 "$TIMEOUT"); do
  port="$(docker port "$NAME" 5432/tcp 2>/dev/null | head -n 1 | sed 's/.*://')" || port=""
  if [ -n "$port" ] && docker exec "$NAME" pg_isready -q -U test -h 127.0.0.1 >/dev/null 2>&1; then
    break
  fi
  port=""
  sleep 1
done
[ -n "$port" ] || { echo "el Postgres de integración no quedó listo en ${TIMEOUT} s" >&2; docker logs "$NAME" 2>&1 | tail -n 20 >&2; exit 1; }

echo "Postgres de integración: $NAME en 127.0.0.1:$port"
export EDUGO_TEST_PG_ADDR="127.0.0.1:$port"
"$@"
