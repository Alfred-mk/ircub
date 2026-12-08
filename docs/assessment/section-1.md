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

## AI Assistance Declaration

ChatGPT was used to assist with architectural planning, database design, SQL implementation and technical documentation. All submitted implementations are subject to candidate review, execution, testing and validation.