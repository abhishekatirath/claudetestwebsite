# Scripts

Helper scripts for setup, database backup/restore and seeding (added from Day 4).

| Script | What it does |
|---|---|
| `backup-db.sh` | Daily compressed `pg_dump` of the production database, keeps 14 days (Day 85). |
| `restore-db.sh` | Restores one of those backups after you type RESTORE. Practise on staging first. |

See `docs/09-deployment-and-operations.md`.
