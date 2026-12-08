# IRCUB — Integrated Revenue Collection & Utility Billing Platform

Software Developer Technical Assessment - Farsight Africa Group

**Candidate:** Alfred Kamanda  
**Submission:** Written Technical Assessment  
**Project:** Integrated Revenue Collection & Utility Billing Platform (IRCUB)

## 1. Project Overview

IRCUB is designed to support government revenue collection, tax administration, water utility billing, payment processing, financial reconciliation and integration with a Financial Management Information System (FMIS).

This repository contains the technical solutions, supporting documentation, database schema, automated tests and demonstration components developed for the assessment.

The project follows a modular architecture, prioritising financial integrity, maintainability, security, concurrency safety and reliable integration with external systems.

## 2. Assessment Submission

The assessment is divided into written technical questions, a take-home proof of concept and a live demonstration.

### Assessment Navigation

| Section | Description | Status | Submission |
|---|---|---|---|
| Section 1 | Technical Coding Questions | Solutions prepared; final verification pending | [View answers](docs/assessment/section-1.md) |
| Section 2 | Proof of Concept Implementation | Initial foundation; take-home development pending | Source repository |
| Section 3 | Business Analysis & System Design | Written answers completed | [View answers](docs/assessment/section-3.md) |
| Section 4 | Project Planning, Security & Quality Assurance | Written answers completed | [View answers](docs/assessment/section-4.md) |
| Section 5 | Previously Developed Application | Separate live demonstration | Live panel |
| Section 6 | Behavioural & Soft Skills | Written answers completed | [View answers](docs/assessment/section-6.md) |

The current submission focuses on the written assessment. The complete Section 2 POC will be developed separately within the allocated five-working-day take-home period.

## 3. Technology Stack

| Component | Technology |
|---|---|
| Backend | Go, Gin |
| Frontend | React, TypeScript, Vite |
| Database | PostgreSQL |
| Database driver | pgx |
| Database migrations | golang-migrate |
| Monetary calculations | shopspring/decimal |
| Caching | Redis |
| Asynchronous messaging | RabbitMQ |
| API documentation | OpenAPI |
| Containerisation | Docker, Docker Compose |
| Backend testing | Go testing framework |
| Version control | Git, GitHub |
| Planned CI/CD | GitHub Actions |

### Technology Selection

Go provides efficient concurrency and is well suited to high-volume payment processing and integration workloads.

PostgreSQL provides transactional integrity, relational constraints and advanced reporting capabilities required by a financial platform.

React and TypeScript provide a maintainable foundation for responsive administrative and customer-facing interfaces.

Redis supports report caching, while RabbitMQ provides the foundation for reliable asynchronous processing during the POC implementation.

## 4. Technical Coding Solutions — Section 1

### 4.1 SQL and Database

| Question | Description | Source |
|---|---|---|
| SQL 1 | Quarterly revenue collection, running totals and percentage contribution | [revenue_summary.sql](backend/queries/revenue_summary.sql) |
| SQL 2 | Water collection efficiency by tariff class and billing month | [collection_efficiency.sql](backend/queries/collection_efficiency.sql) |
| SQL 2 | Top ten water accounts with arrears older than 90 days | [water_arrears.sql](backend/queries/water_arrears.sql) |
| SQL 3 | Idempotent overdue penalty calculation and history | [Database migrations](backend/migrations/) |

The SQL solutions use PostgreSQL window functions, aggregate queries, database constraints, transactional operations and targeted indexes.

### 4.2 Backend

| Question | Description | Source |
|---|---|---|
| Backend 1 | Tiered water billing, meter rollover and estimated consumption | [Billing module](backend/internal/billing/) |
| Backend 2 | Concurrent payment validation and duplicate prevention | [Payment concurrency](backend/assessment/concurrency/) |
| Backend 3 | Signed payment callbacks and bulk payment submission | [Payment API](backend/assessment/paymentapi/) |
| Backend 4 | FMIS journal generation, validation and retry processing | [FMIS module](backend/assessment/fmis/) |
| Backend 5 | Redis-backed revenue report caching and invalidation | [Caching module](backend/assessment/cache/) |

### 4.3 Frontend

The multi-step payment capture demonstration is designed to allow a revenue officer to:

1. Search for a payer using a TIN, phone number or water account number.
2. Select an outstanding assessment and revenue type.
3. Enter one or more payment lines.
4. Validate and submit payments.
5. Review successful and rejected payment lines.
6. Print a payment receipt.

**Source references:**

- [React payment capture interface](frontend/src/assessment/)
- [Backend payment capture API](backend/assessment/capture/)
- [Frontend application](frontend/)

The frontend is designed to support desktop and tablet layouts.

## 5. Repository Structure

```text
ircub/
├── backend/
│   ├── assessment/
│   │   ├── cache/
│   │   ├── capture/
│   │   ├── concurrency/
│   │   ├── fmis/
│   │   └── paymentapi/
│   ├── cmd/
│   │   └── api/
│   ├── internal/
│   │   ├── billing/
│   │   ├── config/
│   │   └── database/
│   ├── migrations/
│   ├── queries/
│   ├── seeds/
│   ├── go.mod
│   └── go.sum
├── frontend/
│   └── src/
│       └── assessment/
├── docs/
│   ├── assessment/
│   │   ├── section-1.md
│   │   ├── section-3.md
│   │   ├── section-4.md
│   │   └── section-6.md
│   └── openapi.yaml
├── scripts/
├── docker-compose.yml
├── .env.example
├── Makefile
└── README.md
```

The assessment-specific implementations are separated from the core application modules to make individual technical solutions easier to review.

## 6. Getting Started

### Prerequisites

The following tools are required:

- Git
- Go — version specified in `backend/go.mod`
- Node.js and npm — compatible with the frontend dependencies
- Docker with Docker Compose v2
- golang-migrate with PostgreSQL support
- Make

### Step 1 — Clone the Repository

Clone this repository using the GitHub clone URL.

```bash
git clone <repository-url>
cd ircub
```

If the repository is private, the assessor must have been granted access.

### Step 2 — Configure the Environment

```bash
cp .env.example .env
```

The environment configuration contains local development settings for PostgreSQL, Redis, RabbitMQ and the backend application.

The supplied development configuration is intended for local testing only.

### Step 3 — Start Infrastructure

```bash
make infra-up
```

Verify that the infrastructure services are running:

```bash
make infra-status
```

The following services are started through Docker Compose:

| Service | Local address |
|---|---|
| PostgreSQL | localhost:5432 |
| Redis | localhost:6379 |
| RabbitMQ | localhost:5672 |
| RabbitMQ Management | http://localhost:15672 |

### Step 4 — Initialise the Database

Apply the database migrations:

```bash
make migrate-up
```

Load synthetic demonstration data:

```bash
make db-seed
```

The seed data includes sample payers, water accounts, revenue types, assessments, payments, tariffs and meter readings.

### Step 5 — Start the Backend

```bash
make api
```

The backend is available at:

http://localhost:8080

Verify application health:

```bash
curl http://localhost:8080/health/live
curl http://localhost:8080/health/ready
curl http://localhost:8080/api/v1/status
```

### Step 6 — Start the Frontend

In a separate terminal:

```bash
cd frontend
npm ci
npm run dev
```

Open the local URL printed by Vite, normally:

http://localhost:5173

The frontend communicates with the Go backend through the configured development API proxy.

## 7. Demonstration Guide

The following demonstrations allow the assessor to review the individual technical solutions.

### Demo 1 — SQL Revenue and Water Reports

**Location:** `backend/queries/`

Run the reporting demonstration:

```bash
make test-reports
```

This demonstrates:

- Quarterly revenue collections.
- Cumulative revenue totals.
- Revenue percentage contribution.
- Water billing collection efficiency.
- Outstanding water arrears.

The queries operate on the synthetic database seed records.

Individual SQL queries can also be inspected or executed using the PostgreSQL shell:

```bash
make db-shell
```

### Demo 2 — Overdue Penalty Calculation

**Location:** `backend/migrations/`

Open the PostgreSQL shell:

```bash
make db-shell
```

Execute the penalty calculation:

```sql
SELECT *
FROM calculate_overdue_penalties(CURRENT_DATE);
```

Inspect the resulting penalty history:

```sql
SELECT *
FROM penalty_history
ORDER BY created_at DESC;
```

Execute the penalty calculation again using the same date to demonstrate its idempotency.

This demonstration modifies the local test database and should only be run against synthetic data.

### Demo 3 — Water Billing Calculator

**Location:** `backend/internal/billing/`

Run the billing tests:

```bash
cd backend
go test -v ./internal/billing/...
```

The billing implementation covers:

- Tiered consumption charges.
- Fixed service charges.
- Tariff configuration.
- Meter rollover.
- Estimated meter readings.
- Invalid reading validation.
- Tariff boundary conditions.

The billing preview API can also be tested directly:

```bash
curl -X POST \
  http://localhost:8080/api/v1/billing/preview \
  -H "Content-Type: application/json" \
  -d '{
    "tariff_class": "DOMESTIC",
    "billing_month": "2026-12",
    "previous_reading": "100",
    "current_reading": "135",
    "reading_type": "ACTUAL",
    "meter_digits": 5,
    "is_rollover": false
  }'
```

Expected calculation:

| Component | Amount |
|---|---:|
| First 10 m³ × 50 | 500.00 |
| Next 20 m³ × 75 | 1,500.00 |
| Remaining 5 m³ × 110 | 550.00 |
| Fixed service charge | 200.00 |
| **Total** | **2,750.00** |

### Demo 4 — Concurrent Payment Processing

**Location:** `backend/assessment/concurrency/`

Review the concurrent payment processor and its database-backed duplicate protection.

The implementation uses bounded worker pools, payment validation, database transactions and unique external payment references.

Where automated tests are available, execute:

```bash
cd backend
go test -race -v ./assessment/concurrency/...
```

The expected behaviour is that valid payments are accepted, invalid payments are rejected with reasons, and duplicate external references cannot create additional financial records.

### Demo 5 — Payment Callback and Bulk Payment API

**Location:** `backend/assessment/paymentapi/`

API endpoints:

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/v1/payments/callback/:provider` | Receive a signed payment callback |
| POST | `/api/v1/payments/bulk` | Submit multiple payment records |

The implementation demonstrates:

- HMAC-SHA256 signature verification.
- Timestamp validation.
- Payment validation.
- Duplicate transaction prevention.
- Concurrent batch processing.
- Accepted and rejected payment summaries.

Refer to [OpenAPI documentation](docs/openapi.yaml) for request structures and authentication headers.

The endpoints require the corresponding development signing secrets to be configured in `.env`.

Run the available signature verification tests:

```bash
cd backend
go test -v ./assessment/paymentapi/...
```

### Demo 6 — FMIS Posting Integration

**Location:** `backend/assessment/fmis/`

Run the FMIS module tests:

```bash
cd backend
go test -v ./assessment/fmis/...
```

The implementation demonstrates:

- Grouping successful collections by revenue type.
- Mapping revenue types to GL codes.
- Generating balanced financial journals.
- Posting journals to a mock FMIS endpoint.
- Recording FMIS references.
- Exponential backoff with a maximum of three attempts.
- Failed posting handling.

The current demonstration uses test or mock integrations rather than a live government financial system.

### Demo 7 — Revenue Report Caching

**Location:** `backend/assessment/cache/`

Run the cache tests:

```bash
cd backend
go test -v ./assessment/cache/...
```

The caching solution demonstrates:

- Cache-aside report retrieval.
- Redis-backed caching.
- Cache expiration.
- Version-based cache invalidation.
- Database fallback when Redis is unavailable.

The design keeps PostgreSQL as the authoritative financial data source.

### Demo 8 — Multi-Step Payment Capture Interface

**Location:** `frontend/src/assessment/`

Start the backend and frontend as described in the Getting Started section.

Open:

http://localhost:5173

Use the following synthetic payer identifiers to search for demonstration records:

| Search type | Sample value |
|---|---|
| Taxpayer Identification Number | TIN-DEMO-001 |
| Phone number | TEST-PHONE-001 |
| Water account number | WA-001 |

Select an outstanding assessment, enter payment details using a new external reference, submit the payment and inspect the confirmation screen.

The demonstration covers payer search, assessment selection, payment line validation, submission results and printable receipt presentation.

Use a unique external reference for each new payment. Previously accepted references are reserved for duplicate-payment testing.

## 8. Running Automated Tests

### Backend

From the repository root:

```bash
make test
```

Alternatively:

```bash
cd backend

go test -v ./...
go test -race ./...
go vet ./...
go build ./...
```

### Code Coverage

```bash
cd backend

go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
```

### Frontend

```bash
cd frontend

npm ci
npm run lint
npm run build
```

Additional frontend and end-to-end testing will be introduced as part of the take-home POC.

### Database Validation

```bash
make migrate-version
make test-reports
```

Tests requiring PostgreSQL or other infrastructure should use an isolated test database rather than a production or shared database.

## 9. API Documentation

The API specification is available at:

[docs/openapi.yaml](docs/openapi.yaml)

The OpenAPI document can be imported into Postman or opened using Swagger Editor.

The specification covers the assessment payment endpoints. Additional endpoints will be documented as the POC progresses.

## 10. Business Analysis & System Design — Section 3

[View Section 3](docs/assessment/section-3.md)

This section presents the proposed Revenue Compliance & Enforcement module, including:

- Functional and non-functional requirements.
- Business rules, assumptions and scope.
- Compliance data model.
- User stories and acceptance criteria.
- High-level system architecture.
- Tax escalation workflows.
- Water disconnection and reconnection workflows.
- Payment plan management.
- End-to-end payment settlement and enforcement cancellation.

This is a system design exercise, not an assertion that the proposed compliance module has already been implemented.

## 11. Project Planning, Security & QA — Section 4

[View Section 4](docs/assessment/section-4.md)

This section covers:

- Authentication, authorisation and session management.
- Personal and financial data protection.
- Secret management.
- Payment callback security and idempotency.
- OWASP vulnerability prevention.
- Tamper-evident audit trails.
- Five-day POC implementation timeline.
- Unit, integration and end-to-end testing.
- Performance testing for 5,000 payments per minute.
- Twenty manual test cases with expected results.
- Failure scenario testing.
- API mocking and synthetic test data.
- CI/CD and deployment strategy.
- Optional QR-enabled billing feature.

The security controls, performance targets and testing strategy describe the proposed implementation approach. They should not be interpreted as measured production results.

## 12. Behavioural & Soft Skills — Section 6

[View Section 6](docs/assessment/section-6.md)

This section addresses:

1. Stakeholder management.
2. Conflict resolution.
3. Deadline management.
4. Production incident response.
5. Professional integrity and ethics.
6. Knowledge transfer and operational handover.

## 13. Proof of Concept Roadmap — Section 2

The complete take-home POC will extend the existing foundation to cover the following modules:

| Module | Planned scope |
|---|---|
| User and Role Management | Dynamic RBAC, custom roles and segregation of duties |
| Payer Registry | Taxpayer registration, duplicate detection and customer profiles |
| Revenue Administration | Assessments, payment capture, reversals and reporting |
| Water Utility Billing | Meter readings, tariffs, billing cycles and statements |
| Payment Integrations | Mock bank and mobile money services, FX conversion and reconciliation |
| FMIS Integration | Automated journal posting and transaction-level reconciliation |
| Executive Dashboard | Revenue trends, collection efficiency, forecasting and anomaly detection |

The detailed implementation schedule is documented in [Section 4](docs/assessment/section-4.md).

## 14. Current Development Status

### Written assessment

- All Section 1 technical questions have been addressed through proposed source implementations and explanations.
- Section 3 system design documentation has been prepared.
- Section 4 security, planning and QA documentation has been prepared.
- Section 6 behavioural scenarios have been answered.

### Application foundation

- Docker Compose infrastructure configuration.
- Go/Gin backend foundation.
- PostgreSQL schema and migrations.
- Synthetic development seed data.
- Revenue reporting queries.
- Overdue penalty calculation.
- Configurable water billing engine.
- Assessment-specific payment, FMIS and caching solutions.
- Multi-step payment capture demonstration.

### Pending work

- Final verification of all Section 1 source implementations.
- Consolidation of assessment-specific payment processing into the core application.
- Complete authentication and dynamic RBAC.
- Persistent end-to-end billing and payment workflows.
- Standalone external integration simulators.
- Automated FMIS scheduling and reconciliation.
- Executive dashboard and predictive analytics.
- Comprehensive integration, security and performance testing.
- Production deployment configuration.

The current repository represents the written technical assessment and initial POC foundation, rather than a complete production-ready platform.

## 15. Assumptions and Known Limitations

- All demonstration records are synthetic.
- External financial and notification integrations use mocks or proposed interfaces.
- Development credentials are not intended for production use.
- The assessment-specific modules may require further integration during the take-home phase.
- External payment references are assumed to be globally unique for the current assessment implementation.
- Monetary values use decimal arithmetic rather than floating-point calculations.
- The current local demonstration is not intended to be exposed publicly.
- Performance targets are proposed and have not yet been established through full-scale benchmarking.
- Full authentication, authorisation and financial approval workflows remain part of the take-home POC scope.
- The project is not connected to live banking or government financial infrastructure.

## 16. Useful Development Commands

| Command | Description |
|---|---|
| `make infra-up` | Start infrastructure services |
| `make infra-down` | Stop infrastructure services |
| `make infra-status` | Inspect infrastructure status |
| `make infra-logs` | View infrastructure logs |
| `make migrate-up` | Apply database migrations |
| `make migrate-down` | Roll back database migrations |
| `make migrate-version` | Inspect migration version |
| `make db-seed` | Load synthetic demonstration records |
| `make db-shell` | Open PostgreSQL shell |
| `make redis-shell` | Open Redis shell |
| `make api` | Start backend API |
| `make test` | Run backend tests |
| `make test-reports` | Execute SQL reporting demonstrations |
| `make build` | Build backend application |
| `make fmt` | Format Go source code |
| `make vet` | Run Go static analysis |

## 17. Stopping the Application

Stop the frontend and backend processes using `Ctrl+C` in their respective terminals.

Stop the infrastructure services:

```bash
make infra-down
```

Database records are retained in Docker volumes unless those volumes are explicitly removed.

## 18. AI Assistance Declaration

AI-assisted tools, including ChatGPT, were used during this assessment to support solution design, code generation, debugging, documentation, test preparation and evaluation of implementation alternatives.

The candidate is responsible for reviewing, validating and explaining the submitted technical solutions, including their assumptions, limitations and architectural decisions.

## 19. Author

**Alfred Kamanda**

Software Engineer

[LinkedIn](https://www.linkedin.com/in/alfred-mk/)

Prepared for the Farsight Africa Group Software Developer Technical Assessment.

---

**Confidentiality:** This repository is intended for authorised assessment and evaluation purposes only.