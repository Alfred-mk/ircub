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


### 2.2 Concurrent Payment Processing
![concurrent payment](concurrency_and_duplicate_prevention.svg)

**Technology:** Go, PostgreSQL, pgx and shopspring/decimal.

**Implementation files:**

- `backend/internal/payments/models.go`
- `backend/internal/payments/errors.go`
- `backend/internal/payments/validator.go`
- `backend/internal/payments/repository.go`
- `backend/internal/payments/service.go`
- `backend/internal/payments/validator_test.go`
- `backend/internal/payments/service_test.go`
- `backend/internal/payments/repository_test.go`
- `backend/migrations/000005_payment_integrity.up.sql`

The payment processing service implements a bounded Go worker pool using goroutines, channels and sync.WaitGroup. A shared semaphore limits concurrent payment transactions across batches processed by the same service instance.

Each payment undergoes structural validation, payer and assessment validation, revenue-type validation, currency normalization and outstanding balance verification.

Successful payments are persisted within PostgreSQL transactions. Assessment-level row locking prevents concurrent transactions from accepting payments against the same stale outstanding balance.

Database-level uniqueness on provider and external reference prevents duplicate payment insertion across concurrent workers and application instances.

Repeated identical transactions are classified as duplicates. References reused with different transaction details are rejected as reference conflicts.

Invalid payments are recorded in a dedicated payment rejection table. Infrastructure failures are distinguished from business rejections and can be retried using the original external reference.

The worker pool preserves input ordering in batch results and supports context cancellation.

**Assumptions:**

- Payment references are unique within each payment provider.
- Payments must reference an existing assessment.
- Overpayments are rejected rather than credited to an unapplied balance.
- Payments settle in the configured assessment/reporting currency.
- Payments are allocated to principal before penalties.
- Monetary amounts use exact decimal arithmetic.
- Foreign exchange rates must originate from trusted backend integrations.
- Concurrent payments against the same assessment are serialized using database row locks.

**Testing:**

Unit tests cover input validation, duplicate processing, bounded concurrency, context cancellation and result ordering.

PostgreSQL integration tests verify concurrent duplicate prevention, overpayment prevention, partial payment settlement and conflicting external references.

The integration tests use an isolated test database.

**Current scope:**

The service processes trusted payment inputs. Authentication, provider-specific HMAC verification, HTTP bulk payment ingestion and external exchange rate integration will be introduced in subsequent modules.

The initial concurrency limits are development defaults. Production capacity will be evaluated through load testing against the assessment's target of 5,000 payments per minute.


### Backend Question 2: Data Validation & Concurrency

**Technology:** Go, PostgreSQL, pgx, shopspring/decimal.

**Source code:** `backend/assessment/concurrency/payments.go`

The solution uses a bounded worker pool implemented with Go goroutines, buffered channels and sync.WaitGroup to process payment records concurrently.

Each payment is validated to ensure that:

- The amount is greater than zero.
- The payer exists.
- The revenue code exists and is active.
- The assessment belongs to the specified payer and revenue type.
- The external payment reference is unique.

Duplicate processing is prevented using a PostgreSQL unique constraint on external_ref and an atomic INSERT ... ON CONFLICT DO NOTHING statement.

Unlike application-level duplicate checks, database-enforced uniqueness remains effective across concurrent workers, multiple application instances and application restarts.

Invalid records are logged using structured logging, including the external reference and reason for rejection. Infrastructure failures are distinguished from business validation failures to support safe retries.

The worker pool limits concurrent database operations within a batch, preventing unrestricted goroutine creation. Results retain their original input ordering, and context cancellation is supported.

**Assumptions:**

- External payment references are globally unique.
- Payments reference existing assessments.
- Monetary values use exact decimal arithmetic.
- The database is the authoritative source of transaction state.
- Structured logs are collected centrally for administrator review.

Full assessment balance management, payment reversals, foreign exchange conversion and financial reconciliation are outside the scope of this question and will be addressed in the take-home POC.

### Backend Question 3: Payment Notification API

**Technology:** Go, Gin, PostgreSQL, HMAC-SHA256 and OpenAPI 3.0.

**Source code:**

- `backend/assessment/paymentapi/handler.go`
- `backend/assessment/paymentapi/signature.go`
- `backend/assessment/paymentapi/signature_test.go`
- `backend/assessment/concurrency/payments.go`
- `docs/openapi.yaml`

The REST API exposes two endpoints for individual payment notifications and bulk JSON payment uploads.

Incoming requests are authenticated using HMAC-SHA256. Each provider has a separate shared secret. The signature is calculated using the request timestamp and raw request body and verified using constant-time comparison.

Requests outside a five-minute timestamp tolerance are rejected to reduce replay attacks.

Each payment's external reference acts as its idempotency key. A PostgreSQL unique constraint and atomic insertion prevent duplicate processing, including concurrent requests.

The API reuses the concurrent payment processing service from Question 2. Successful transactions are stored in the payment table, while rejected transactions are stored separately with their rejection reasons.

The response contains the number of records received, accepted, rejected and failed, together with individual processing results.

Infrastructure failures return HTTP 503, allowing the caller to retry using the original payment references without creating duplicate successful transactions.

**Assumptions:**

- External payment references are globally unique.
- Payment providers securely exchange shared secrets with IRCUB.
- All production communication occurs over HTTPS.
- Bulk requests contain a maximum of 1,000 records.
- The bulk uploader is a trusted integration client.
- The payment processor and database enforce financial transaction uniqueness.

**Security considerations:**

- HMAC signature verification.
- Constant-time signature comparison.
- Timestamp-based replay protection.
- Database-level idempotency.
- Request body size limits.
- Environment-based secret management.
- Parameterized SQL queries.

The OpenAPI specification documents both endpoints, authentication headers, request schemas and response structures.

### Backend Question 4: FMIS Posting Integration

**Technology:** Go, PostgreSQL, pgx, shopspring/decimal and REST APIs.

**Source code:**

- `backend/assessment/fmis/models.go`
- `backend/assessment/fmis/repository.go`
- `backend/assessment/fmis/service.go`
- `backend/assessment/fmis/client.go`
- `backend/assessment/fmis/service_test.go`

**Implementation approach**

The FMIS integration service aggregates daily successful payments by revenue type and retrieves their corresponding General Ledger codes from the revenue configuration table.

A double-entry accounting journal is generated by debiting the collection bank account with the total collected amount and crediting the individual revenue GL accounts with their respective collections.

Before posting, the service validates that all journal lines contain valid GL codes, monetary amounts are non-negative, and total debits equal total credits. Exact decimal arithmetic is used throughout financial calculations.

The journal is submitted to a mock FMIS REST endpoint using a deterministic batch identifier as an idempotency key. The returned FMIS reference is recorded alongside the posting status.

Failed postings are retried using exponential backoff, with delays of one and two seconds and a maximum of three attempts. If all attempts fail, the batch is marked FAILED for manual investigation.

**Reconciliation**

IRCUB collections and FMIS postings are compared by accounting date, currency, GL code, batch identifier and FMIS reference.

Discrepancies are flagged for investigation, including missing journals, duplicate postings, incorrect GL mappings and differences in financial amounts.

Financial corrections should be implemented using authorized reversal or adjustment journals, preserving historical records and audit trails.

**Testing**

Automated tests cover balanced journals, unbalanced journal rejection, successful HTTP posting, recovery from temporary FMIS failures and permanent failure after three attempts. The Go httptest package simulates the external FMIS endpoint.

**Assumptions and limitations**

- Daily collections are posted in a single configured settlement currency per batch.
- The collection bank GL code is configurable.
- The FMIS endpoint supports idempotency keys.
- Daily collections are finalized before journal generation.
- The written solution demonstrates the core integration logic.
- Automated scheduling, immutable journal snapshots, transaction-level posting mappings, concurrent batch coordination and reconciliation dashboards will be implemented during the take-home POC.

### Backend Question 5: System Performance

**Technology:** Go, Redis, PostgreSQL, pgx and go-redis/v9.

**Source code:**

- `backend/assessment/cache/models.go`
- `backend/assessment/cache/repository.go`
- `backend/assessment/cache/service.go`
- `backend/assessment/cache/service_test.go`

**Caching strategy**

The solution implements the Cache-Aside pattern using Redis to cache frequently accessed revenue summary reports.

When a report is requested, the service first checks Redis using a cache key derived from the reporting period, currency and cache version. If the report exists, it is returned directly. Otherwise, the service queries PostgreSQL, serializes the result and stores it in Redis with a five-minute TTL.

Redis was selected instead of an application-local cache because it provides a shared caching layer across multiple backend instances.

**Cache invalidation**

After a successful payment transaction is committed to PostgreSQL, the service atomically increments the cache version associated with the affected reporting period and currency.

Subsequent report requests use the new cache version, causing a cache miss and retrieval of updated financial data. Previous cache entries expire automatically through their TTL.

Versioned cache keys prevent an older, concurrently executing report query from repopulating the currently active cache entry after successful invalidation.

Rejected and duplicate payments do not invalidate the cache because they do not change successful collection totals.

**Trade-offs**

The caching strategy reduces database load and report response times but introduces additional infrastructure, memory consumption and eventual consistency considerations.

Redis failures do not prevent report generation because PostgreSQL remains the authoritative data source.

A five-minute TTL limits the lifetime of stale cache entries when invalidation fails. However, strict consistency is not guaranteed because database commits and Redis invalidation are separate operations.

For production deployment, I would introduce transactional outbox-based invalidation, cache stampede protection, monitoring of cache hit rates and pre-aggregated reporting tables for high-volume dashboards.

Official financial reconciliation and transaction authorization would continue to use authoritative database records.

**Testing**

The supplied unit test uses a simulated Redis server and a mock report repository to verify cache misses, cache hits, payment-triggered invalidation and TTL expiration.

**Assumptions**

- Monthly revenue summaries are used as a representative report.
- Reporting periods use UTC.
- Cached reports have a configurable TTL, defaulting to five minutes.
- Report authorization is enforced before cache access.
- PostgreSQL remains the system of record.
- Cache version keys are retained while associated cached entries may exist.

### Frontend Question 1: Multi-Step Payment Capture Form

**Technology:** React, TypeScript, Vite, CSS, Go, Gin and PostgreSQL.

**Source code:**

- `frontend/src/assessment/PaymentCapture.tsx`
- `frontend/src/assessment/PaymentCapture.css`
- `frontend/src/assessment/paymentApi.ts`
- `frontend/src/assessment/types.ts`
- `backend/assessment/capture/handler.go`

**Implementation approach**

The solution implements a responsive three-step payment capture wizard for revenue officers.

**Step 1 — Payer and revenue selection**

The officer searches for a payer using a Taxpayer Identification Number, phone number or water account number. The backend retrieves matching payer records and their outstanding assessments. The officer selects the relevant revenue type and assessment.

**Step 2 — Payment capture**

The officer enters one or more payment lines, each containing an amount, payment channel and external reference. Additional payment lines can be dynamically added or removed.

The interface calculates the total payment amount using integer-based monetary arithmetic to avoid floating-point precision errors.

Client-side validation checks required fields, positive amounts, decimal precision, payment channels, duplicate references and the displayed outstanding balance.

**Step 3 — Confirmation and receipt**

The frontend submits the payment records to the backend, which reuses the concurrent payment processing logic from Backend Question 2.

The confirmation page displays the number of records received, accepted, rejected and failed, including individual rejection reasons.

A printable receipt contains only successfully accepted payment records and their total amount. Failed or rejected records are excluded.

**Server-side validation**

The backend is responsible for authoritative validation of payer existence, revenue type validity, assessment ownership, monetary values and payment reference uniqueness.

Database constraints prevent duplicate processing even when requests are submitted concurrently.

Production settlement must also enforce outstanding balance checks inside the payment transaction.

**Responsive design**

The interface uses responsive CSS Grid and Flexbox layouts, minimum 48-pixel interactive controls, accessible form labels, visible focus indicators and a simplified three-step navigation structure.

The payment fields appear in two columns on larger screens and stack vertically on smaller devices.

Print-specific CSS removes navigation and administrative controls when printing the receipt.

**Security considerations**

Officer payment capture uses a separate API from external payment provider callbacks. HMAC signing secrets are never exposed to the browser.

The written solution is intended for local demonstration. Production deployment requires officer authentication, role-based authorization and audit logging.

**Assumptions**

- Payments are allocated against existing assessments.
- All payment lines within a submission use the assessment currency.
- External payment references are globally unique.
- Partial batch success is permitted.
- The printable receipt demonstrates the required confirmation workflow.
- Official receipt identifiers, persistent receipt retrieval and authorization will be implemented during the take-home POC.