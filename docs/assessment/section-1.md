# Section 1 — Technical Coding Questions

**Project:** Integrated Revenue Collection & Utility Billing Platform (IRCUB)

**Candidate:** Alfred Kamanda

**Technology:** Go, Gin, PostgreSQL, Redis, React and TypeScript.

## 1. Database & SQL

### 1.1 Advanced SQL Query

**Technology:** PostgreSQL 17.

**Implementation:** `backend/queries/revenue_summary.sql`

The implementation uses Common Table Expressions to generate financial quarters, aggregate successful collections and include revenue types with no collections. Window functions calculate cumulative revenue collections and percentage contribution within each quarter.

The financial-year start date, reporting currency and reporting timezone are parameterized.

For a dataset containing 50 million payments, the implementation uses partial covering B-tree indexes, BRIN indexes for chronological payment data and targeted indexes for revenue-type reporting.

At production scale, range partitioning, pre-aggregated reporting tables and read replicas would be evaluated using actual query execution plans and workload measurements.

### 1.2 Collection Efficiency Query

**Technology:** PostgreSQL 17.

**Implementation:**

- `backend/queries/collection_efficiency.sql`
- `backend/queries/water_arrears.sql`

Payments are aggregated per assessment before joining the assessment table. This prevents duplicate counting of billed amounts when an assessment has multiple payments.

Collection efficiency is calculated as principal collected divided by principal billed, multiplied by 100.

Payments are attributed to the original billing month. Historical tariff classes are preserved on assessments.

The arrears report aggregates unpaid assessments older than 90 days by water account and returns the ten accounts with the highest outstanding balances.

### 1.3 Penalty Calculation

**Technology:** PostgreSQL PL/pgSQL.

**Implementation:** `backend/migrations/000003_penalty_calculation.up.sql`

The penalty calculation applies a rate of 5% per completed overdue month for the first three months and 10% per month thereafter. The penalty is capped at 100% of the original assessment.

The function updates the assessment and records the calculation in a separate penalty history table.

Idempotency is enforced through a unique constraint on assessment ID and calculation date, row-level locking, atomic database transactions and absolute penalty recalculation.

**Assumptions:**

- Penalties are non-compounding.
- Only completed calendar months are charged.
- Payments are allocated to principal first.
- Penalties are recalculated using the remaining unpaid principal.
- Partial payments may reduce previously calculated penalties under the assumed POC policy.
- All financial calculations use exact decimal arithmetic.

## 2. Backend Programming

### 2.1 Water Bill Calculation

**Technology:** Go, PostgreSQL, Gin and shopspring/decimal.

**Implementation files:**

- `backend/internal/billing/models.go`
- `backend/internal/billing/calculator.go`
- `backend/internal/billing/calculator_test.go`
- `backend/internal/billing/repository.go`
- `backend/internal/billing/service.go`
- `backend/internal/billing/handler.go`
- `backend/migrations/000004_tariff_constraints.up.sql`

The billing engine implements progressive tiered tariff calculations using exact decimal arithmetic. Tariff plans, consumption bands, rates and fixed service charges are retrieved dynamically from PostgreSQL.

Consumption is calculated as the difference between the current and previous meter readings. Meter rollover is supported using the configured meter capacity.

For estimated readings, the engine calculates the average consumption between the three most recent actual cumulative readings, assuming consecutive monthly reading intervals.

The calculator is implemented as a deterministic business logic component without database or HTTP dependencies. Repository interfaces separate tariff retrieval from financial calculations.

PostgreSQL exclusion constraints prevent overlapping active tariff plans and overlapping tariff ranges. Application-level validation additionally prevents gaps between tariff tiers and ensures that the final tier is unbounded.

**Assumptions:**

- Tariffs are progressive rather than flat-rate.
- A fixed service charge applies even when consumption is zero.
- Meter rollover must be explicitly indicated.
- Meter replacement and historical rollover reconciliation require a separate workflow.
- Historical readings used for estimation must represent consecutive months.
- Consumption is represented to three decimal places.
- Individual tariff charges are rounded to two decimal places before calculating the total.
- The applicable tariff is determined by the beginning of the billing month.

**API endpoint:** `POST /api/v1/billing/preview`

The endpoint returns consumption, effective meter reading, individual tariff charges, service charge and total bill amount.

**Testing:**

The implementation includes 23 unit-test scenarios covering normal consumption, tariff boundaries, fractional consumption, meter rollover, estimated consumption, insufficient history, invalid tariff configuration and configurable rates.

Tests can be executed using:

`cd backend && go test -race -v ./internal/billing/...`

**Current scope:**

The endpoint previews a bill without creating financial records. Persistent bill generation, account-specific meter history, billing-cycle execution, arrears handling and abnormal consumption detection will be implemented in the POC water utility billing module.
