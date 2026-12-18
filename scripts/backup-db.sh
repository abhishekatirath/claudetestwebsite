#!/usr/bin/env sh
# Daily database backup for the production stack (Day 85).
# Writes a compressed dump to $BACKUP_DIR and keeps the last $KEEP_DAYS days.
# Run from the repository root on the server, e.g. from cron at 02:30:
#   30 2 * * * cd /srv/engineering-quest && sh scripts/backup-db.sh >> /var/log/eq-backup.log 2>&1
# Copy the files off the server too (object storage); a backup on the same disk
# does not survive a lost server.
set -eu
BACKUP_DIR=${BACKUP_DIR:-/srv/eq-backups}
KEEP_DAYS=${KEEP_DAYS:-14}
COMPOSE="docker compose -f deploy/docker-compose.prod.yml --env-file deploy/.env.prod"
mkdir -p "$BACKUP_DIR"
file="$BACKUP_DIR/eq-$(date -u +%Y%m%dT%H%M%SZ).dump"
$COMPOSE exec -T db sh -c 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" --format=custom --no-owner' > "$file"
[ -s "$file" ] || { echo "backup is empty: $file" >&2; rm -f "$file"; exit 1; }
find "$BACKUP_DIR" -name 'eq-*.dump' -mtime +"$KEEP_DAYS" -delete
echo "backup written: $file ($(du -h "$file" | cut -f1))"
