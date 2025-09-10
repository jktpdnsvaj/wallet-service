#!/bin/bash
set -e

cat >> "$PGDATA/pg_hba.conf" <<EOF
host replication ${POSTGRES_REPLICATION_USER} all md5
host all all all md5
EOF
