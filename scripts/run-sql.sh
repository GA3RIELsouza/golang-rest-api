#!/bin/bash

export PGPASSWORD=$POSTGRES_PASSWORD

echo "Waiting for PostgreSQL to run on go_db..."
until pg_isready -h go_db -U $POSTGRES_USER; do
  sleep 2
done

echo "Executing SQL script..."
psql -h go_db -U $POSTGRES_USER -d postgres -f /scripts/init.sql

echo "SQL script executed successfully."
exit 0
