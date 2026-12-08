#!/usr/bin/env bash

set -euo pipefail

cd "$(dirname "$0")/.."

run_sql() {
    docker compose exec -T postgres \
        psql \
        -U ircub \
        -d ircub \
        -v ON_ERROR_STOP=1
}

echo "======================================"
echo "Quarterly revenue summary"
echo "======================================"

{
    echo "PREPARE revenue_report(DATE, VARCHAR, TEXT) AS"
    cat backend/queries/revenue_summary.sql
    echo "EXECUTE revenue_report('2026-01-01', 'USD', 'UTC');"
} | run_sql


echo "======================================"
echo "Water collection efficiency"
echo "======================================"

{
    echo "PREPARE efficiency_report(DATE, DATE, TIMESTAMPTZ, VARCHAR) AS"
    cat backend/queries/collection_efficiency.sql
    echo "EXECUTE efficiency_report('2026-01-01', '2027-01-01', NOW(), 'USD');"
} | run_sql


echo "======================================"
echo "Outstanding water arrears"
echo "======================================"

{
    echo "PREPARE arrears_report(DATE, TIMESTAMPTZ, VARCHAR) AS"
    cat backend/queries/water_arrears.sql
    echo "EXECUTE arrears_report(CURRENT_DATE, NOW(), 'USD');"
} | run_sql