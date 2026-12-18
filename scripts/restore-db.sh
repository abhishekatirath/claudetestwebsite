#!/usr/bin/env sh
# Restores a backup made by backup-db.sh into the production database.
# THIS REPLACES THE CURRENT DATA. Practise it on staging first (see docs/09).
#   sh scripts/restore-db.sh /srv/eq-backups/eq-20270101T023000Z.dump
set -eu
[ $# -eq 1 ] && [ -s "$1" ] || { echo "usage: restore-db.sh <file.dump>" >&2; exit 1; }
printf 'Restore %s over the current database? Type RESTORE to continue: ' "$1"
read -r answer
[ "$answer" = "RESTORE" ] || { echo "cancelled"; exit 1; }
COMPOSE="docker compose -f deploy/docker-compose.prod.yml --env-file deploy/.env.prod"
$COMPOSE stop api
$COMPOSE exec -T db sh -c 'pg_restore -U "$POSTGRES_USER" -d "$POSTGRES_DB" --clean --if-exists --no-owner' < "$1"
$COMPOSE start api
echo "restored $1"
