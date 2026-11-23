#!/bin/bash
set -e

psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<-EOSQL
    SELECT 'CREATE DATABASE plantops_test' WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'plantops_test')\gexec
    GRANT ALL PRIVILEGES ON DATABASE plantops_test TO $POSTGRES_USER;
EOSQL
