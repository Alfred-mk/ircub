# Section 4 — Project Planning, Security & Quality Assurance

## 4.1 Security & Compliance

IRCUB processes sensitive taxpayer information, utility billing records, government revenue collections and financial transactions. I would apply defence-in-depth, least privilege, secure-by-default configuration and segregation of duties.

### A. Authentication, authorisation and session management

| Control | Proposed implementation |
|---|---|
| Password storage | Argon2id with unique cryptographic salts |
| Password policy | Minimum 12 characters; reject commonly compromised passwords |
| Access tokens | Short-lived JWTs, expiring after 15 minutes |
| Refresh tokens | Cryptographically random, rotated after use and stored as hashes |
| Sessions | PostgreSQL-backed sessions with Redis-assisted revocation checks |
| Browser security | Secure, HttpOnly, SameSite cookies and CSRF protection |
| Failed login protection | Progressive delays and temporary throttling |
| MFA | TOTP for privileged production users |
| Logout and deactivation | Revoke sessions and enforce revocation on subsequent requests |

Authentication errors would not disclose whether an account exists.

Dynamic RBAC would use `users`, `roles`, `permissions`, `user_roles`, `role_permissions` and `user_sessions` tables.

| Role | Access boundary |
|---|---|
| System Administrator | Users, roles, permissions and configuration |
| Revenue Supervisor | Review, approve and reverse transactions |
| Revenue Officer | Register payers, create assessments and capture payments |
| Water Billing Officer | Capture meter readings and execute billing cycles |
| Auditor | Read-only transactions, reports and audit records |
| Taxpayer/Customer | Own assessments and water bills |

Granular permissions include `payer.create`, `payer.read`, `assessment.create`, `payment.capture`, `payment.reverse.request`, `payment.reverse.approve`, `billing.execute`, `audit.read`, `report.export` and `role.manage`.

```mermaid
flowchart TD
 A[HTTPS request] --> B[Authentication and session validation]
 B --> C[Permission check]
 C --> D[Resource ownership and scope]
 D --> E[Business rules and segregation of duties]
 E --> F[Execute operation and audit]
```

The backend enforces permissions regardless of frontend menu visibility. Reversals follow maker-checker approval: an officer submits a reason, a different authorised supervisor approves, and a compensating transaction preserves the original record. Users cannot approve their own requests even if they hold multiple roles.

| External integration | Authentication |
|---|---|
| Bank and mobile money callbacks | Provider-specific HMAC-SHA256 signatures and timestamp validation |
| Outgoing payment requests | OAuth 2.0 client credentials or provider-specific authentication |
| FMIS | OAuth 2.0 client credentials or mutual TLS, depending on interface |
| SMS/email | Restricted API credentials over HTTPS |
| Bulk submissions | Scoped machine credentials and signed requests |

Each integration has independently revocable credentials and endpoint-specific access.

### B. Protection of personal and financial data

Use HTTPS with TLS 1.2 or higher, certificate verification, HSTS, PostgreSQL and Redis TLS, AMQPS for RabbitMQ and restricted SSH/VPN access. Encrypt database storage, backups and documents at rest; use application-level encryption for particularly sensitive fields and separate key management. Passwords are hashed, not reversibly encrypted.

| Data | Synthetic masked example |
|---|---|
| TIN | TIN-******3456 |
| Phone | +254******456 |
| Email | c******@example.test |
| National ID | ****5678 |
| Bank account | ********9012 |
| API secrets | Fully redacted |
| Passwords | Never returned |

Apply masking in backend response models, exports and logs. Minimise data collection, restrict bulk exports, audit sensitive access and enforce approved retention policies. Use synthetic data in development and testing. Confirm applicable privacy laws, data residency and financial retention requirements with the client before production deployment.

### C. Secret and API key management

| Environment | Approach |
|---|---|
| Development | Git-ignored local `.env` files |
| Testing | Temporary credentials and isolated databases |
| CI/CD | GitHub Actions secrets and short-lived deployment credentials |
| Staging | Separate sandbox credentials |
| Production | Vault or managed cloud secret manager |

Maintain `.env.example` with configuration names but no real secrets. Separate credentials by environment and integration, restrict access, rotate periodically and after suspected exposure, scan commits for secrets and never embed secrets in frontend bundles or container images. Prefer short-lived workload identities where supported.

### D. Rate limiting, idempotency and callback protection

Use Redis-backed token bucket or sliding window limits, scoped to authenticated identity, provider and IP as appropriate.

| Endpoint | Proposed initial limit |
|---|---:|
| Login | 5 attempts/minute per account and IP |
| Password reset | 3 requests/15 minutes per account |
| Payer search | 60/minute per user |
| Standard API | 120/minute per user |
| Reports | 10/minute per user |
| Bulk upload | 10/minute per integration |
| Payment callbacks | 200/second per provider, subject to testing |

Return HTTP 429 with Retry-After when limits are exceeded. These are proposed limits, not measured capacity.

Request-level idempotency stores client ID, key, request hash, processing status, response status/body and expiry. Identical completed requests return the stored response; conflicting payloads return HTTP 409; in-progress requests receive retry guidance. Permanent database uniqueness on the external payment reference prevents duplicate financial transactions after request-level keys expire. The provider/reference namespace must be consistent with the approved uniqueness policy.

```mermaid
flowchart TD
 A[Receive raw callback] --> B[Verify HMAC and timestamp]
 B --> C[Check idempotency]
 C --> D[Validate payer, amount, currency and assessment]
 D --> E[Atomic payment, balance and outbox transaction]
 E --> F[Acknowledge committed payment]
```

Compute HMAC-SHA256 over `timestamp + "." + raw_body` using the provider secret, compare in constant time and enforce a five-minute timestamp window. Limit request sizes, validate payload integrity, use row-level locking and alert on repeated invalid signatures. Retries use fresh signatures but retain the original transaction reference.

### E. Prevention of common web vulnerabilities

| Risk | Mitigation |
|---|---|
| SQL injection | Parameterised pgx queries |
| Broken access control | Deny-by-default permissions and resource ownership checks |
| XSS | React escaping, sanitisation and Content Security Policy |
| CSRF | CSRF tokens, origin validation and SameSite cookies |
| Cryptographic failures | Strong encryption, password hashing and managed keys |
| Misconfiguration | Hardened containers, restricted ports, disabled debug endpoints |
| Vulnerable dependencies | Dependabot, govulncheck, npm audit and container scanning |
| SSRF | Approved integration endpoints and restricted outbound access |
| Authentication failures | MFA, revocation and throttling |
| Insecure design | Threat modelling, maker-checker and explicit financial transitions |
| Software integrity | Protected branches, review and immutable release artifacts |
| Logging failures | Structured logs, central monitoring and alerts |

Run containers as non-root with minimal capabilities and resource limits. Keep PostgreSQL, Redis and RabbitMQ off the public internet. Use least-privilege application database accounts and separate migration credentials.

### F. Audit trail integrity

Preserve original financial records; use authorised compensating entries for corrections. Audit fields include `audit_id`, `actor_id`, `action`, `entity_type`, `entity_id`, redacted `previous_values` and `new_values`, `reason`, `correlation_id`, `source_ip`, `created_at`, `previous_hash` and `record_hash`.

Each record hash is SHA256 of the previous hash and canonical record contents. Use append-only permissions, transactional audit insertion and sequencing to prevent concurrent forks, signed checkpoints stored independently, automated integrity verification, daily reconciliation and encrypted, tested backups. Hash chaining alone cannot prevent a privileged administrator rewriting an entire chain; independent checkpoints are essential.

## 4.2 Detailed Project Timeline

Assume one developer, five eight-hour working days, substantial reuse of Section 1, mock integrations, reusable React components, functional interfaces and Docker Compose.

| Phase | Tasks | Hours |
|---|---|---:|
| Requirements & Design | Requirements, acceptance criteria, ERD, dependencies | 2 |
| Environment & Backend Setup | Repository, migrations, Docker, configuration and CI | 2 |
| Core Modules | Authentication, RBAC, registry, assessments, payments, CSV, meter readings and billing | 11 |
| Integrations | Mock channels, FX, callbacks, retries, SMS/email, FMIS and reconciliation | 6 |
| UI & API Integration, Dashboard | Role-based UI, portal, reports, forecasting and anomaly detection | 8 |
| Testing & QA | Unit, integration, E2E, security, concurrency, load tests and fixes | 5 |
| Documentation, Deployment & Packaging | README, ERD, OpenAPI, test collection, Docker and demo | 3 |
| Contingency | Integration issues and critical defects | 3 |
| **Total** | | **40** |

| Day | Activities | Milestone |
|---|---|---|
| 1 | Requirements, environment, authentication and RBAC | Secure foundation |
| 2 | Registry, assessments, payments and billing | Core workflows |
| 3 | Mock integrations, FX, FMIS and reconciliation | End-to-end financial workflow |
| 4 | Interfaces, portal, dashboard and analytics | Demonstrable application |
| 5 | Tests, fixes, documentation and packaging | Submission-ready POC |

Testing and documentation also occur throughout development. Definition of done: acceptance criteria met, database integrity and permissions enforced, errors handled, tests passed and usage documented.

| Risk | Mitigation |
|---|---|
| Excessive scope | Reuse Section 1 and prioritise complete workflows |
| Payment defects | Early transaction and concurrency tests |
| Schema incompatibility | Integration tests against real migrations |
| Integration delays | Deterministic mocks |
| UI overruns | Reusable components and limited customisation |
| FMIS errors | Balanced journals and transaction traceability |
| Performance bottlenecks | Benchmark early and optimise measured bottlenecks |
| Unexpected defects | Three-hour contingency |

The 40-hour estimate is aggressive and conditional on substantial reuse, simplified UI and mocks. It is not a production delivery estimate. Communicate risks and agree priorities rather than silently omit mandatory requirements.

## 4.3 QA & Testing Strategy

Prioritise financial correctness, access control, concurrency, billing, audit integrity and reconciliation.

### 1. Unit testing

Use Go testing, Testify, httptest, race detector, fuzz testing, Miniredis, Vitest and React Testing Library. Target 80% statement coverage for critical business logic, with explicit coverage of financial branches and failures; coverage alone is not proof of correctness.

Test authentication, permissions, billing tiers, rollover, estimates, penalty rates and caps, payment validation, duplicate references, FX rounding, FMIS balancing and retries, reporting, cache invalidation, regression forecasting and anomaly thresholds.

| Domestic consumption | Expected bill |
|---|---:|
| 0 m³ | 200.00 |
| 5 m³ | 450.00 |
| 10 m³ | 700.00 |
| 11 m³ | 775.00 |
| 30 m³ | 2,200.00 |
| 31 m³ | 2,310.00 |
| 35 m³ | 2,750.00 |
| Rollover 99990 → 00015 | 1,825.00 |

### 2. Integration testing

Use isolated PostgreSQL, Redis and RabbitMQ via Testcontainers or Docker Compose. Verify payment persistence, balance updates, duplicate callbacks, concurrent payments, rollback, FX, overpayment policy, outbox and cache invalidation. Submit 100 concurrent requests with the same reference and assert exactly one financial transaction.

Billing tests verify effective tariff selection, correct meter association, monthly assessment creation, duplicate-cycle prevention, arrears without duplicated principal, historical tariff stability and meter replacement.

FMIS tests verify balanced journal posting and reference persistence, rejection of unbalanced journals, missing GL mapping, transient retries, FAILED after three attempts, duplicate prevention, recovery after lost response and reconciliation discrepancies.

### 3. UI and end-to-end testing

Use Playwright against the running application. Automate administrator user creation, payer registration and assessment creation, payment capture and receipt printing, customer self-service, meter reading and billing, maker-checker reversal, FMIS reconciliation, unauthorised access and dashboard totals. Verify tablet and desktop layouts, validation, loading states and errors.

### 4. Performance and load testing

Use k6. The required 5,000 payments/minute equals approximately 83.33 payments/second.

| Test | Payments/min | Duration |
|---|---:|---:|
| Baseline | 500 | 5 min |
| Normal | 2,000 | 10 min |
| Peak | 5,000 | 15 min |
| Stress | 7,500 | 10 min |
| Spike | 10,000 | 2 min |
| Soak | 5,000 | 60 min |

Peak generates 75,000 requests; soak generates 300,000. Run longer tests unattended where practical.

Proposed acceptance targets: sustained 5,000 valid payments/minute, p95 below 500 ms, p99 below 1 second, unexpected failure rate below 0.1%, zero duplicate or lost acknowledged payments, zero incorrect balances or unbalanced journals, stable queue backlog and no unexplained sustained memory growth.

Monitor application latency, goroutines, heap, CPU, errors; PostgreSQL query latency, locks and connections; Redis hit rate and memory; RabbitMQ queue depth and throughput; infrastructure CPU, RAM, disk and network; payment outcomes and FMIS retries/reconciliation. Optimise measured bottlenecks using pooling, bounded workers, indexes, asynchronous processing, pre-aggregation and caching.

### 5. Manual test cases

All data is synthetic. Results below are expected, not executed results.

| ID | Scenario / action | Expected result |
|---|---|---|
| TC-01 | Login with valid officer credentials | Authorised dashboard |
| TC-02 | Repeated incorrect passwords | Login denied and throttled |
| TC-03 | Auditor attempts payment creation | HTTP 403; no payment |
| TC-04 | Register existing TIN | Rejected; original unchanged |
| TC-05 | New TIN with existing phone | Flagged for review |
| TC-06 | Create USD 1,000 assessment | Unique control number; OPEN |
| TC-07 | Pay USD 400 | USD 600 balance; PART_PAID |
| TC-08 | Pay remaining USD 600 | Zero balance; PAID |
| TC-09 | Resubmit accepted reference | No duplicate or balance reduction |
| TC-10 | Zero or negative amount | Rejected with reason |
| TC-11 | Pay 10,000 local units at 100/USD | USD 100 credited; FX recorded |
| TC-12 | Modify signed callback | HTTP 401; no transaction |
| TC-13 | Bill domestic 35 m³ | 2,750 tariff currency units |
| TC-14 | Rollover 99990 to 00015 | 25 m³; bill 1,825 |
| TC-15 | 80 m³ against average 20 m³ | Abnormal consumption alert |
| TC-16 | Repeat monthly billing | No duplicate bill |
| TC-17 | Requester approves own reversal | Denied; original unchanged |
| TC-18 | Different supervisor approves reversal | Compensating entry; recalculated balance |
| TC-19 | Post balanced FMIS journal | Reference saved; POSTED |
| TC-20 | FMIS returns different total | Discrepancy with drill-down |

### 6. Failure scenario testing

Use configurable mocks, connection termination and Toxiproxy.

| Failure | Expected behaviour |
|---|---|
| Network timeout | Pending/unknown until provider verification |
| Duplicate callback (100 submissions) | Exactly one financial transaction |
| Declined payment | Failed; balance unchanged |
| Channel downtime | Status retries up to three attempts; supervisor alerted |
| FMIS unavailable | Exponential backoff; FAILED after three attempts |
| Lost FMIS response | Recover existing journal without duplication |
| Database failure | Rollback or verify ambiguous outcome before retry |
| RabbitMQ unavailable | Durable outbox retains events |
| Redis unavailable | Reports fall back to PostgreSQL |
| Invalid FX rate | Reject conversion |
| SMS unavailable | Retry notification; payment remains valid |
| Worker restart | Redeliver unacknowledged event idempotently |

Illustrative FMIS retry schedule: initial attempt, wait one second, second attempt, wait two seconds, third attempt, then manual review on failure. Retry transient failures only; verify uncertain outcomes before another financial operation.

### 7. API mocking and test data

Mock bank and mobile money initiation, status, signed callbacks, success/decline/pending and statements; configurable FX rates; FMIS journal validation, references, duplicate detection and failures; SMS/email acceptance, delivery and failures.

Tools: Go httptest and standalone mocks, WireMock where useful, Postman/Newman, Testcontainers, Mailpit, Toxiproxy and k6.

| Entity | Proposed synthetic records |
|---|---:|
| Users | 30 |
| Roles | 6 |
| Payers | 1,000 |
| Revenue types | 10 |
| Water accounts | 500 |
| Meter readings | 6,000 |
| Assessments | 10,000 |
| Historical payments | 50,000 |
| FMIS batches | 90 |

Generate separate unique-reference performance fixtures and, where resources permit, up to 50 million payment records for database optimisation. Use reproducible random seeds and no live taxpayer data.

### 8. CI/CD approach

Use GitHub Actions, short-lived feature branches, protected main and reproducible Docker images.

```mermaid
flowchart TD
 A[Feature branch] --> B[Pull request]
 B --> C[Lint, test, scan, build]
 C --> D[Protected main]
 D --> E[Versioned Docker images]
 E --> F[Staging migrations, smoke and E2E tests]
 F --> G[Production approval]
 G --> H[Deploy and monitor]
```

Pipeline checks: gofmt, go vet, golangci-lint, Go tests and race detector, govulncheck, ESLint, TypeScript, Vitest, Vite build, clean database migrations, integration tests, Playwright, Gitleaks and Trivy.

```bash
go fmt ./...
go vet ./...
go test -race ./...
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
govulncheck ./...
```

```bash
npm ci
npm run lint
npx tsc --noEmit
npm run test
npm run build
npx playwright test
```

Review correctness, security, transaction integrity, concurrency, error handling, performance and compatibility. Use structured self-review for the solo POC and independent peer approval for sensitive production changes. Publish versioned images to GHCR and promote the same verified image between environments. Check migrations, backups, readiness, smoke tests and monitoring.

For recovery, pause affected operations if needed, restore the previous compatible image, verify health and financial integrity, reconcile incident-period payments and add regression tests. Prefer backward-compatible expand-and-contract migrations; never blindly restore a database in a way that erases legitimate payments.

## 4.4 Bonus — QR-Enabled Water Bills and Assessments

Generate a unique payment reference and secure opaque token, embed a QR payment URL in the PDF bill, validate the token when scanned, retrieve the current balance and initiate a mock bank/mobile money payment. Confirm through the authenticated callback workflow.

Do not embed raw taxpayer information or credentials. Tokens are unguessable, scoped and time-limited; scanning does not authorise payment. Retrieve the current amount from the backend.

Illustrative bill: WA-001, November 2026, WTR-2026-001; 25 m³ consumption charge 1,625.00, service charge 200.00, previous arrears 500.00, total 2,325.00 tariff currency units.

| Task | Effort |
|---|---:|
| Secure token generation | 30 min |
| QR generation | 20 min |
| PDF integration | 30 min |
| Payment page integration | 30 min |
| Testing and documentation | 40 min |
| **Total** | **2.5 hours** |

This increases the estimated effort to 42.5 hours if additional to the original schedule. Implement only after mandatory requirements are satisfied.

## Assumptions and limitations

- The 40-hour timeline assumes substantial reuse of Section 1 work.
- Security settings, rate limits, performance targets and dataset sizes are proposed engineering decisions.
- Load tests have not been measured and manual cases have not been executed as part of this written answer.
- The security architecture, CI/CD pipeline and bonus feature are proposed, not claims of existing repository functionality.
- Production compliance and financial policies require client confirmation.
