# **Section 3 — Business Analysis & System Design**

# **Revenue Compliance & Enforcement Module**

## **3.1 Functional Requirements**

The objective of the Revenue Compliance & Enforcement module is to automate the identification, notification, escalation and resolution of overdue tax assessments and water utility arrears while maintaining financial accuracy, accountability and regulatory compliance.

| ID    | Requirement                     | Description                                                                                                               | Priority    |
| ----- | ------------------------------- | ------------------------------------------------------------------------------------------------------------------------- | ----------- |
| FR-01 | Overdue detection               | Automatically identify unpaid tax assessments and water arrears overdue beyond 60 days.                                   | Must have   |
| FR-02 | Compliance case creation        | Create and maintain compliance cases against overdue obligations without creating duplicate active cases.                 | Must have   |
| FR-03 | Outstanding balance calculation | Calculate outstanding principal, applicable penalties and confirmed payments.                                             | Must have   |
| FR-04 | Payer notifications             | Send SMS and email notifications containing outstanding amounts, payment references and secure payment links.             | Must have   |
| FR-05 | Notification tracking           | Record notification attempts, delivery status, timestamps and failure reasons.                                            | Must have   |
| FR-06 | Tax escalation                  | Automatically escalate unresolved tax cases to compliance officers and auditors after 90 days overdue.                    | Must have   |
| FR-07 | Water enforcement               | Generate disconnection work orders after the configured notice period expires.                                            | Must have   |
| FR-08 | Payment plans                   | Allow authorized officers to create and approve installment-based payment plans.                                          | Must have   |
| FR-09 | Enforcement suspension          | Suspend enforcement while an approved payment plan remains compliant.                                                     | Must have   |
| FR-10 | Payment plan monitoring         | Detect missed installments and resume enforcement according to configured rules.                                          | Must have   |
| FR-11 | Payment integration             | Receive confirmed payment events and recalculate outstanding balances automatically.                                      | Must have   |
| FR-12 | Case resolution                 | Resolve compliance cases when the associated outstanding balance is fully settled.                                        | Must have   |
| FR-13 | Work order cancellation         | Cancel outstanding disconnection work orders when the relevant arrears are fully settled.                                 | Must have   |
| FR-14 | Reconnection                    | Generate reconnection work orders for previously disconnected accounts following settlement and applicable policy checks. | Must have   |
| FR-15 | Field operations                | Allow assigned field officers to update work order status, record notes and submit completion evidence.                   | Must have   |
| FR-16 | Rule configuration              | Allow authorized administrators to configure notification thresholds, escalation periods and enforcement rules.           | Must have   |
| FR-17 | Audit tracking                  | Record all compliance decisions, configuration changes, approvals and enforcement actions.                                | Must have   |
| FR-18 | FMIS integration                | Ensure confirmed collections are included in the existing FMIS posting workflow.                                          | Must have   |
| FR-19 | Compliance dashboard            | Display overdue balances, escalated cases, payment plans and enforcement statistics.                                      | Should have |
| FR-20 | Reporting                       | Allow authorized users to filter and export compliance reports.                                                           | Should have |

### **Business rules**

| Rule  | Description                                                                                                                   |
| ----- | ----------------------------------------------------------------------------------------------------------------------------- |
| BR-01 | An obligation becomes eligible for compliance processing when it is more than 60 days overdue and has an outstanding balance. |
| BR-02 | Tax obligations are eligible for escalation when they are more than 90 days overdue.                                          |
| BR-03 | Water disconnection requires an issued notice and expiration of the configured notice period.                                 |
| BR-04 | An active and compliant payment plan suspends enforcement against the obligations it covers.                                  |
| BR-05 | Only confirmed, successfully recorded payments reduce outstanding balances.                                                   |
| BR-06 | Full settlement resolves the corresponding compliance case.                                                                   |
| BR-07 | A completed physical disconnection cannot simply be cancelled; it requires a reconnection workflow.                           |
| BR-08 | Duplicate payment notifications must not result in duplicate financial or enforcement actions.                                |
| BR-09 | Officers must not approve payment plans they personally submitted for approval.                                               |
| BR-10 | All financial and enforcement actions must be traceable to an authorized user or system process.                              |

The 60-day and 90-day thresholds originate from the assessment. Additional rules concerning approvals, notification delivery, reconnection and payment plan defaults are proposed business rules requiring stakeholder approval.

## **3.2 Non-Functional Requirements**

The module handles sensitive taxpayer information, financial transactions and enforcement decisions. Its non-functional requirements must therefore prioritize correctness, security, reliability and accountability.

The following are proposed measurable acceptance targets, subject to validation with the Ministry of Finance and State Water Agency.

| ID     | Category         | Requirement                                                                                                       |
| ------ | ---------------- | ----------------------------------------------------------------------------------------------------------------- |
| NFR-01 | Performance      | Standard compliance API requests should achieve a p95 response time below 500 ms under agreed normal load.        |
| NFR-02 | Throughput       | Support the platform's target peak workload of 5,000 payments per minute without losing confirmed payment events. |
| NFR-03 | Scalability      | Support horizontal scaling of API instances and background workers.                                               |
| NFR-04 | Availability     | Target 99.9% monthly service availability.                                                                        |
| NFR-05 | Reliability      | Persist critical events durably and retry transient integration failures.                                         |
| NFR-06 | Data integrity   | Use database transactions, constraints, decimal monetary arithmetic and idempotent operations.                    |
| NFR-07 | Security         | Enforce role-based access control, least privilege and segregation of duties.                                     |
| NFR-08 | Encryption       | Encrypt sensitive information at rest and use TLS for network communication.                                      |
| NFR-09 | Data privacy     | Mask sensitive taxpayer information and restrict access according to user responsibilities.                       |
| NFR-10 | Auditability     | Maintain tamper-evident audit records containing actors, timestamps, actions and before/after values.             |
| NFR-11 | Recoverability   | Target a recovery point objective of five minutes and a recovery time objective of one hour.                      |
| NFR-12 | Maintainability  | Use modular components, documented interfaces, automated tests and version-controlled migrations.                 |
| NFR-13 | Observability    | Provide structured logs, metrics, correlation IDs and alerts for operational failures.                            |
| NFR-14 | Interoperability | Integrate with existing IRCUB services through documented APIs and versioned event contracts.                     |
| NFR-15 | Usability        | Provide responsive interfaces suitable for desktop users and field officers using tablets.                        |
| NFR-16 | Consistency      | Financial balances and enforcement eligibility must be validated against authoritative database records.          |
| NFR-17 | Configurability  | Allow authorized users to modify enforcement rules without requiring application redeployment.                    |
| NFR-18 | Data retention   | Retain financial and compliance records according to applicable government retention policies.                    |

### **Consistency strategy**

Financial transactions and enforcement decisions require strong consistency. Notifications, reporting and dashboard updates can tolerate eventual consistency.

| Operation                     | Consistency model             |
| ----------------------------- | ----------------------------- |
| Recording payments            | Strong                        |
| Updating outstanding balances | Strong                        |
| Approving payment plans       | Strong                        |
| Authorizing disconnection     | Strong                        |
| Cancelling work orders        | Strong                        |
| Sending SMS and email         | Eventual                      |
| Updating dashboards           | Eventual                      |
| Posting to FMIS               | Eventual, with reconciliation |
| Generating reports            | Eventual where appropriate    |

This distinction allows the platform to scale without compromising financial integrity or incorrectly disconnecting a customer who has already paid.

## **3.3 Assumptions and Scope**

### **Assumptions**

1. The existing IRCUB platform maintains authoritative payer, assessment, payment, water account and billing records.
2. Every assessment has a unique payment reference or control number.
3. Tax and water obligations can be distinguished using the associated revenue category.
4. Payment providers supply unique transaction references and verifiable payment notifications.
5. The existing IRCUB payment service validates and records confirmed payments.
6. The existing FMIS integration service handles financial journal posting and reconciliation.
7. SMS and email gateways provide delivery acknowledgements where supported.
8. The Ministry of Finance and State Water Agency define and approve enforcement policies.
9. Payment plan approval is performed by an authorized supervisor.
10. Field officers have access to an internet-enabled device for retrieving and updating work orders.
11. Financial balances are calculated in the applicable assessment currency.
12. All timestamps are stored in UTC, with business deadlines evaluated in the configured local timezone.
13. Disconnection eligibility is assessed against the relevant water account and its enforceable arrears, rather than unrelated tax obligations.
14. Payment links use opaque, expiring tokens that do not expose personal or financial information in the URL.

### **In scope**

| Area                 | Included functionality                               |
| -------------------- | ---------------------------------------------------- |
| Compliance detection | Identification of overdue tax and water obligations  |
| Notifications        | SMS, email and secure payment links                  |
| Tax enforcement      | Case escalation and assignment                       |
| Water enforcement    | Notices, disconnection and reconnection work orders  |
| Payment plans        | Approval, installment tracking and default detection |
| Payment integration  | Automatic settlement and enforcement updates         |
| Administration       | Configurable compliance rules                        |
| Audit                | Traceability of decisions and actions                |
| Reporting            | Compliance monitoring and operational reports        |

### **Out of scope**

The following are excluded from this module:

- Court proceedings, litigation and prosecution of taxpayers.
- Asset seizure and other physical tax recovery activities.
- Automated physical control of water meters or valves.
- Development of new banking and mobile money infrastructure.
- Replacement of the existing IRCUB billing or FMIS systems.
- Automated determination of statutory exemptions or legal disputes.
- Offline field officer synchronization.
- AI-based taxpayer risk scoring.

These exclusions keep the module focused on compliance workflow automation while allowing future extensions.

## **3.4 Data Model**

The compliance module will extend the existing IRCUB PostgreSQL database rather than duplicate financial and customer records.

### **Entity Relationship Diagram**

![ERD](erd.svg)


The compliance case is the central workflow entity. Existing IRCUB records remain the authoritative financial data source.

### **A. Existing entities**

| Entity          | Purpose                                                                     |
| --------------- | --------------------------------------------------------------------------- |
| `payer`         | Taxpayer and customer identity                                              |
| `assessment`    | Financial obligations and due dates                                         |
| `payment`       | Confirmed and historical payment records                                    |
| `revenue_type`  | Revenue category and GL mapping                                             |
| `water_account` | Water customer accounts and meters                                          |
| `users`         | Administrative, compliance and field officer identities; planned in the POC |

### **B. New entities**

**1.&#x20;**`compliance_rule`

Stores configurable and versioned enforcement policies.

| Column                    | Type        | Description                      |
| ------------------------- | ----------- | -------------------------------- |
| rule_id                   | UUID, PK    | Unique rule identifier           |
| name                      | VARCHAR     | Rule name                        |
| revenue_category          | VARCHAR     | TAX or WATER                     |
| overdue_threshold_days    | INTEGER     | Default 60                       |
| escalation_threshold_days | INTEGER     | Default 90 for tax               |
| notice_period_days        | INTEGER     | Configurable water notice period |
| version                   | INTEGER     | Policy version                   |
| effective_from            | TIMESTAMPTZ | Effective date                   |
| is_active                 | BOOLEAN     | Rule availability                |
| created_by                | UUID, FK    | Administrator                    |
| created_at                | TIMESTAMPTZ | Creation timestamp               |

Rule versioning ensures that historical enforcement decisions can be traced to the policy in effect when they were made.

**2.&#x20;**`compliance_case`

Represents an overdue financial obligation undergoing compliance processing.

| Column             | Type          | Description                      |
| ------------------ | ------------- | -------------------------------- |
| case_id            | UUID, PK      | Unique case identifier           |
| assessment_id      | UUID, FK      | Overdue assessment               |
| rule_id            | UUID, FK      | Applicable rule version          |
| water_account_no   | VARCHAR, FK   | Optional water account           |
| outstanding_amount | NUMERIC(18,2) | Last calculated balance snapshot |
| currency           | VARCHAR(3)    | Assessment currency              |
| status             | VARCHAR       | Current case status              |
| assigned_to        | UUID, FK      | Assigned officer                 |
| opened_at          | TIMESTAMPTZ   | Case creation time               |
| resolved_at        | TIMESTAMPTZ   | Resolution time                  |
| updated_at         | TIMESTAMPTZ   | Last modification                |

The outstanding amount is a snapshot for reporting. Enforcement decisions must recalculate the authoritative balance before execution.

A partial unique index on `assessment_id` for unresolved cases prevents duplicate active compliance cases.

**3.&#x20;**`compliance_notification`

Tracks notices and notification delivery attempts.

| Column             | Type        |
| ------------------ | ----------- |
| notification_id    | UUID, PK    |
| case_id            | UUID, FK    |
| notification_type  | VARCHAR     |
| channel            | VARCHAR     |
| recipient_masked   | VARCHAR     |
| payment_token_hash | VARCHAR     |
| provider_reference | VARCHAR     |
| status             | VARCHAR     |
| attempt_count      | INTEGER     |
| failure_reason     | TEXT        |
| sent_at            | TIMESTAMPTZ |
| delivered_at       | TIMESTAMPTZ |
| notice_expires_at  | TIMESTAMPTZ |

Notification types may include overdue reminders, escalation notices, disconnection notices, payment plan reminders and settlement confirmations.

**4.&#x20;**`compliance_escalation`

Records escalation history and officer assignments.

| Column           | Type        |
| ---------------- | ----------- |
| escalation_id    | UUID, PK    |
| case_id          | UUID, FK    |
| escalation_level | INTEGER     |
| assigned_to      | UUID, FK    |
| reason           | TEXT        |
| status           | VARCHAR     |
| escalated_at     | TIMESTAMPTZ |
| reviewed_at      | TIMESTAMPTZ |
| reviewed_by      | UUID, FK    |

**5.&#x20;**`payment_plan`

Represents an installment-based settlement agreement.

| Column            | Type          |
| ----------------- | ------------- |
| plan_id           | UUID, PK      |
| case_id           | UUID, FK      |
| agreed_amount     | NUMERIC(18,2) |
| currency          | VARCHAR(3)    |
| installment_count | INTEGER       |
| start_date        | DATE          |
| end_date          | DATE          |
| status            | VARCHAR       |
| created_by        | UUID, FK      |
| approved_by       | UUID, FK      |
| approved_at       | TIMESTAMPTZ   |
| created_at        | TIMESTAMPTZ   |

Possible statuses: `PENDING_APPROVAL`, `ACTIVE`, `COMPLETED`, `DEFAULTED`, `CANCELLED`, `REJECTED`.

**6.&#x20;**`payment_plan_installment`

Tracks individual installment obligations.

| Column             | Type          |
| ------------------ | ------------- |
| installment_id     | UUID, PK      |
| plan_id            | UUID, FK      |
| installment_number | INTEGER       |
| amount_due         | NUMERIC(18,2) |
| amount_paid        | NUMERIC(18,2) |
| due_date           | DATE          |
| status             | VARCHAR       |
| settled_at         | TIMESTAMPTZ   |

A supporting `installment_payment_allocation` table links confirmed payments to installments, recording the allocated amount. This supports partial payments and payments covering multiple installments without duplicating financial records.

**7.&#x20;**`enforcement_work_order`

Manages water disconnection and reconnection activities.

| Column              | Type        |
| ------------------- | ----------- |
| work_order_id       | UUID, PK    |
| case_id             | UUID, FK    |
| water_account_no    | VARCHAR, FK |
| work_order_type     | VARCHAR     |
| status              | VARCHAR     |
| assigned_to         | UUID, FK    |
| scheduled_at        | TIMESTAMPTZ |
| started_at          | TIMESTAMPTZ |
| completed_at        | TIMESTAMPTZ |
| cancelled_at        | TIMESTAMPTZ |
| cancellation_reason | TEXT        |
| completion_notes    | TEXT        |
| evidence_url        | TEXT        |
| created_at          | TIMESTAMPTZ |

Work order types are `DISCONNECTION` and `RECONNECTION`.

A unique constraint covering the water account and active work order type prevents multiple active disconnection orders for the same account.

**8.&#x20;**`compliance_audit_log`

Stores an append-only history of compliance actions.

| Column          | Type               |
| --------------- | ------------------ |
| audit_id        | UUID, PK           |
| case_id         | UUID, FK, nullable |
| entity_type     | VARCHAR            |
| entity_id       | VARCHAR            |
| actor_id        | UUID, nullable     |
| actor_type      | VARCHAR            |
| action          | VARCHAR            |
| previous_values | JSONB              |
| new_values      | JSONB              |
| correlation_id  | UUID               |
| previous_hash   | VARCHAR            |
| record_hash     | VARCHAR            |
| created_at      | TIMESTAMPTZ        |

System-generated actions use a system actor identity. Sensitive information is redacted before being written to audit records.

Hash chaining, restricted database permissions and periodic externally stored integrity checkpoints provide tamper detection.

### **Database indexing strategy**

| Table                    | Proposed index                         | Purpose                       |
| ------------------------ | -------------------------------------- | ----------------------------- |
| assessment               | `(due_date, status)`                   | Efficient overdue detection   |
| compliance_case          | `(status, opened_at)`                  | Case queues and reporting     |
| compliance_case          | `(assigned_to, status)`                | Officer work queues           |
| compliance_notification  | `(status, sent_at)`                    | Notification retry processing |
| compliance_escalation    | `(assigned_to, status)`                | Escalation review             |
| payment_plan_installment | `(status, due_date)`                   | Detect missed installments    |
| enforcement_work_order   | `(assigned_to, status)`                | Field officer work queues     |
| enforcement_work_order   | `(status, scheduled_at)`               | Scheduled enforcement         |
| compliance_audit_log     | `(entity_type, entity_id, created_at)` | Audit history retrieval       |

### **Compliance case lifecycle**

![Compliance case](compliance_case_lifecycle.svg)

Illustrative lifecycle. An approved payment plan or full settlement can occur at any eligible stage, not only after escalation.

A defaulted payment plan triggers a fresh evaluation of enforcement eligibility rather than automatically disconnecting the customer.

## **3.5 User Stories and Acceptance Criteria**

The original assessment specifically requires four user stories covering the payer, auditor, administrator and water field officer.

Acceptance criteria use the Given–When–Then format to make them directly convertible into automated or manual acceptance tests.

### **User Story 1 — Payer receiving an overdue notification**

**As a** taxpayer or water customer,

**I want** to receive a notification when my outstanding obligation becomes overdue,

**So that** I can understand the amount owed and settle it before enforcement action is taken.

| ID    | Given                                                                | When                                  | Then                                                                                              |
| ----- | -------------------------------------------------------------------- | ------------------------------------- | ------------------------------------------------------------------------------------------------- |
| AC-01 | An assessment has an unpaid balance and is more than 60 days overdue | The compliance scheduler runs         | A compliance case is created and a notification is queued.                                        |
| AC-02 | A notification is generated                                          | The payer receives it                 | It includes the outstanding amount, payment reference, secure payment link and relevant deadline. |
| AC-03 | A payer has a valid payment link                                     | The payer opens the link              | The correct obligation and current outstanding balance are displayed securely.                    |
| AC-04 | A payment link has expired                                           | The payer opens it                    | Access is rejected and a secure replacement process is offered.                                   |
| AC-05 | A notification fails to send                                         | The gateway returns a retryable error | The system records the failure and retries according to policy.                                   |
| AC-06 | The payer fully settles the obligation                               | The payment is confirmed              | The case is resolved and further enforcement notices are stopped.                                 |

### **User Story 2 — Auditor reviewing escalated cases**

**As an** auditor,

**I want** to review escalated compliance cases and their complete financial and operational history,

**So that** I can verify that enforcement decisions follow approved policies and financial regulations.

| ID    | Given                                                  | When                             | Then                                                                           |
| ----- | ------------------------------------------------------ | -------------------------------- | ------------------------------------------------------------------------------ |
| AC-07 | An unpaid tax assessment is more than 90 days overdue  | The escalation process runs      | The case appears in the authorized escalation review queue.                    |
| AC-08 | An auditor accesses the compliance dashboard           | Filters are applied              | Cases can be filtered by revenue type, date, status and outstanding amount.    |
| AC-09 | An auditor opens a case                                | The case details load            | Assessment, payment, notification, escalation and audit history are displayed. |
| AC-10 | A compliance decision was made using a historical rule | The auditor reviews the decision | The applicable rule version is available.                                      |
| AC-11 | An auditor attempts to modify a financial transaction  | The request is submitted         | The API rejects the request with HTTP 403.                                     |
| AC-12 | An auditor exports an authorized report                | The export completes             | Sensitive information is masked according to access permissions.               |

### **User Story 3 — Administrator configuring compliance rules**

**As a** system administrator,

**I want** to configure notification thresholds, escalation periods and enforcement policies,

**So that** IRCUB can adapt to approved government policies without requiring software changes.

| ID    | Given                                                   | When                          | Then                                                                 |
| ----- | ------------------------------------------------------- | ----------------------------- | -------------------------------------------------------------------- |
| AC-13 | An authorized administrator accesses rule configuration | A valid rule is submitted     | A new rule version is saved.                                         |
| AC-14 | An administrator enters invalid threshold values        | The rule is submitted         | The system rejects the configuration and displays validation errors. |
| AC-15 | An existing rule is modified                            | The changes are saved         | Historical rule versions remain available.                           |
| AC-16 | A new rule reaches its effective date                   | The compliance scheduler runs | Eligible new cases use the applicable rule version.                  |
| AC-17 | An unauthorized officer attempts to modify a rule       | The API receives the request  | Access is denied.                                                    |
| AC-18 | A rule is created or changed                            | The operation succeeds        | An audit record captures the administrator, timestamp and changes.   |

### **User Story 4 — Water field officer completing work orders**

**As a** water field officer,

**I want** to receive and complete assigned disconnection or reconnection work orders,

**So that** physical enforcement activities are carried out accurately and remain traceable.

| ID    | Given                                                     | When                                            | Then                                                                                |
| ----- | --------------------------------------------------------- | ----------------------------------------------- | ----------------------------------------------------------------------------------- |
| AC-19 | A work order is assigned to an officer                    | The officer opens the work queue                | The account, location, order type and instructions are displayed.                   |
| AC-20 | A disconnection order is pending                          | The officer requests authorization to start     | The system rechecks the outstanding balance, notice expiry and payment plan status. |
| AC-21 | The customer has fully settled the arrears                | The officer attempts to start the disconnection | The order is cancelled and execution is blocked.                                    |
| AC-22 | A valid payment plan has been approved                    | The officer attempts disconnection              | Enforcement is suspended and execution is blocked.                                  |
| AC-23 | A valid work order has been executed                      | The officer submits completion details          | The status, completion timestamp, notes and evidence are recorded.                  |
| AC-24 | A disconnected customer becomes eligible for reconnection | Settlement is confirmed                         | A reconnection order is generated according to policy.                              |
| AC-25 | An officer attempts to complete an unassigned order       | The request is submitted                        | The system rejects the operation.                                                   |

## **3.6 High-Level System Architecture**

### **Architectural approach**

![Architectural approach](high_level_system_architecture.svg)

I would implement the compliance module using a **modular monolith with asynchronous background workers and event-driven integrations**.

The existing IRCUB backend would remain responsible for the core financial and business operations. The compliance module would be introduced as a separate logical domain within the Go application.

This avoids unnecessary microservice complexity while preserving clear module boundaries and allowing high-volume background workloads to scale independently.

High-level logical architecture. External integrations use authenticated APIs; asynchronous events are delivered through durable queues.

### **Technology selection**

| Component      | Technology                              | Justification                                                 |
| -------------- | --------------------------------------- | ------------------------------------------------------------- |
| Frontend       | React and TypeScript                    | Responsive administrative and field officer interfaces        |
| Backend        | Go and Gin                              | Efficient concurrent processing and maintainable APIs         |
| Database       | PostgreSQL                              | ACID transactions, constraints and reliable financial storage |
| Message broker | RabbitMQ                                | Durable asynchronous processing, acknowledgements and retries |
| Cache          | Redis                                   | Fast access to frequently requested reports                   |
| Scheduler      | Go background worker                    | Periodic overdue detection and installment monitoring         |
| Integrations   | REST and JSON                           | Interoperability with external payment and government systems |
| Deployment     | Docker Compose                          | Reproducible development and POC environments                 |
| Monitoring     | Structured logs, Prometheus and Grafana | Operational visibility and performance monitoring             |

### **Core module responsibilities**

| Component               | Responsibility                                                     |
| ----------------------- | ------------------------------------------------------------------ |
| Compliance scheduler    | Periodically identify overdue obligations and expired notices      |
| Rule engine             | Evaluate applicable notification, escalation and enforcement rules |
| Case management service | Create, assign, update and resolve compliance cases                |
| Payment plan service    | Manage approvals, installments and default detection               |
| Work order service      | Generate, assign, cancel and complete enforcement orders           |
| Notification worker     | Deliver SMS and email messages asynchronously                      |
| Payment event handler   | Re-evaluate compliance cases following confirmed payments          |
| Audit service           | Record all significant decisions and changes                       |
| FMIS service            | Generate and post balanced financial journals                      |

### **Event-driven communication**

The module will publish and consume domain events such as:

| Event                       | Consumer            | Action                                       |
| --------------------------- | ------------------- | -------------------------------------------- |
| `assessment.overdue`        | Compliance service  | Open or update a case                        |
| `compliance.case.opened`    | Notification worker | Send overdue notice                          |
| `compliance.case.escalated` | Notification worker | Notify assigned officers                     |
| `payment.confirmed`         | Compliance service  | Recalculate enforcement eligibility          |
| `payment.confirmed`         | FMIS service        | Make collection eligible for journal posting |
| `payment_plan.approved`     | Work order service  | Suspend enforcement                          |
| `payment_plan.defaulted`    | Compliance service  | Re-evaluate enforcement                      |
| `work_order.cancelled`      | Notification worker | Notify assigned field officer                |
| `compliance.case.resolved`  | Notification worker | Send settlement confirmation                 |
| `fmis.posting.failed`       | Operations service  | Alert financial operations team              |

### **Reliability and transaction management**

![reliability](reliability_management.svg)
A transactional outbox pattern will ensure that database changes and their corresponding events are recorded atomically.

If the application crashes after recording a payment but before publishing its event, the event remains in the outbox table and can be published after recovery.

Consumers will use unique event identifiers and idempotent processing to handle duplicate deliveries safely.

Redis will not be used as the authoritative source for financial balances or enforcement eligibility.

## **3.7 End-to-End Payment and Enforcement Cancellation Flow**

### **Scenario**

A water customer has outstanding arrears, has received a disconnection notice and has a pending disconnection work order.

The customer subsequently pays the outstanding amount in full through mobile money.

### **Illustrative starting state**

| Attribute                | Value       |
| ------------------------ | ----------- |
| Water account            | WA-001      |
| Outstanding principal    | USD 100.00  |
| Outstanding penalties    | USD 15.00   |
| Total outstanding        | USD 115.00  |
| Days overdue             | 85          |
| Compliance status        | ENFORCEMENT |
| Disconnection work order | PENDING     |
| Payment plan             | None        |

All values are synthetic and are used solely to demonstrate the workflow.

### **Sequence diagram**

![sequence diagram](sequence_diagram.svg)
Successful payment and enforcement cancellation sequence. FMIS posting is asynchronous and independent of the immediate cancellation decision.

### **Detailed process flow**

**Step 1 — Payment initiation**

The customer opens the secure payment link included in the disconnection notice.

IRCUB validates the payment token, retrieves the current outstanding balance and displays the amount payable and payment reference.

The customer selects mobile money and authorizes payment of USD 115.00.

**Step 2 — Payment notification**

The mobile money provider sends an authenticated callback containing the transaction reference, assessment reference, amount, currency and payment status.

**Step 3 — Authentication and validation**

The payment service:

- Verifies the HMAC signature and timestamp.
- Checks the provider transaction reference for duplicates.
- Validates the assessment, payer, amount and currency.
- Confirms that the payment status is successful.

Invalid or suspicious transactions are recorded for review without modifying the customer's financial balance.

**Step 4 — Atomic payment recording**

Within a PostgreSQL transaction, the payment service locks the relevant financial records, records the successful payment, recalculates the balance, updates the assessment status and inserts a `payment.confirmed` event into the outbox.

The provider receives an acknowledgement only after the transaction commits.

**Step 5 — Compliance event processing**

The outbox relay publishes the payment event to RabbitMQ.

The compliance worker consumes the event and identifies unresolved compliance cases associated with the assessment and water account.

**Step 6 — Outstanding balance verification**

The compliance service retrieves authoritative assessment and payment records.

\[
\text{Outstanding} =
\max(0,\text{Principal}+\text{Penalties}-\text{Payments})
\]

\[
\max(0,100+15-115)=0
\]

The service also verifies whether other enforceable arrears exist against the same water account.

For this example, no other arrears exist.

**Step 7 — Compliance case resolution**

The service changes the compliance case status to `RESOLVED`, records the resolution timestamp and stops further overdue notifications.

**Step 8 — Work order cancellation**

The service identifies the pending disconnection work order and changes its status to `CANCELLED`.

The cancellation reason is recorded as `FULL_PAYMENT_RECEIVED`.

Case resolution and pending work order cancellation are performed in a single database transaction.

**Step 9 — Field officer notification**

A cancellation event is published to notify the assigned field officer.

The work order is removed from the officer's actionable work queue but remains available in historical records.

Before any physical disconnection, the field officer must obtain a fresh authorization from the backend. This protects against delayed notifications and stale field devices.

**Step 10 — Customer notification**

The notification worker sends the customer an SMS or email confirming that payment has been received and the pending disconnection order has been cancelled.

**Step 11 — FMIS journal preparation**

The confirmed payment becomes eligible for the daily FMIS posting batch.

The FMIS service aggregates eligible collections and retrieves the appropriate GL mappings.

An illustrative journal is shown below.

| Account                 | GL code | Debit (USD) | Credit (USD) |
| ----------------------- | ------- | ----------- | ------------ |
| Collection bank account | 110001  | 115.00      | —            |
| Water revenue           | 420001  | —           | 100.00       |
| Penalty revenue         | 420002  | —           | 15.00        |
| **Total**               |         | **115.00**  | **115.00**   |

The GL codes are illustrative. The actual mapping and whether collections credit revenue or receivables depend on the government's approved accounting policy.

**Step 12 — FMIS posting**

The service validates that total debits equal total credits and posts the journal to FMIS using a stable batch idempotency key.

**Step 13 — FMIS acknowledgement**

FMIS returns a successful response containing its journal reference.

IRCUB records the reference and marks the batch and associated payment allocations as `POSTED`.

**Step 14 — Reconciliation**

The reconciliation process compares IRCUB collection totals against FMIS journal totals by date, currency and GL code.

Discrepancies are flagged for authorized financial review.

**Step 15 — Audit completion**

All relevant actions remain traceable through payment references, compliance case identifiers, work order identifiers, FMIS journal references and correlation IDs.

### **Final system state**

| Original outstanding **$115.00** | Remaining outstanding **$0.00** |
|-|-|
| Payment | SUCCESS |
| Assessment | PAID |
| Compliance case | RESOLVED
| Disconnection work order| CANCELLED |
| Water service | ACTIVE |
| FMIS posting| POSTED |
| Audit trail | RECORDED |

### **Exception handling**

A senior-level system design should also explain what happens when the ideal workflow fails.

| Failure scenario                                   | System response                                                                                                     |
| -------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------- |
| Duplicate payment callback                         | Return an idempotent acknowledgement without recording another payment.                                             |
| Invalid callback signature                         | Reject the callback and record a security event.                                                                    |
| Partial payment                                    | Recalculate the balance and retain the compliance case unless policy permits suspension.                            |
| Other water arrears remain                         | Re-evaluate account-level enforcement eligibility before cancelling the order.                                      |
| Payment received while a work order is in progress | Notify the officer immediately, block further authorization and require confirmation of the physical service state. |
| Customer already disconnected                      | Generate a reconnection work order once eligibility is confirmed.                                                   |
| RabbitMQ unavailable                               | Retain unpublished events in the transactional outbox and retry publication.                                        |
| Notification gateway unavailable                   | Retry delivery without reversing the successful payment or cancellation.                                            |
| FMIS unavailable                                   | Retry posting with exponential backoff, up to three attempts, then flag the batch for manual review.                |
| FMIS response lost after successful posting        | Query the existing batch reference or retry using the same idempotency key to prevent duplicate journals.           |
| Confirmed payment subsequently reversed            | Recalculate the outstanding balance and re-evaluate compliance eligibility through the approved reversal workflow.  |

**Critical design decision:** A customer must not remain subject to disconnection simply because FMIS is unavailable. Once payment is authoritatively confirmed and the relevant arrears are settled, enforcement must be stopped independently of downstream financial posting.

# **Section 3 — Completion Review**

Business Analysis & System Design

# **7/7 answered**

Functional requirements

Non-functional requirements

Assumptions and scope

Data model and ERD

Four user stories with acceptance criteria

High-level architecture diagram

End-to-end payment and enforcement flow

| Deliverable                   | Quantity |
| ----------------------------- | -------- |
| Functional requirements       | 20       |
| Non-functional requirements   | 18       |
| Business rules                | 10       |
| Primary new database entities | 8        |
| User stories                  | 4        |
| Acceptance criteria           | 25       |
| System architecture           | 1        |
| End-to-end process steps      | 15       |
| Failure scenarios             | 11       |

## **Design decisions worth highlighting during the interview**

The strongest aspects of this solution are:

- **Financial integrity:** PostgreSQL remains the authoritative source of financial records.
- **Event reliability:** The transactional outbox prevents lost events following successful payments.
- **Customer protection:** Enforcement is revalidated immediately before physical disconnection.
- **Practical architecture:** A modular monolith avoids premature microservice complexity.
- **Configurability:** Versioned enforcement policies accommodate changing government requirements.
- **Accountability:** Tamper-evident auditing and segregation of duties protect against unauthorized actions.

### **Assumptions and limitations to disclose**

The performance targets, recovery objectives, accounting mappings, approval policies and additional business rules are proposed design decisions, not confirmed client requirements.

The architecture describes the intended system, not functionality already implemented in our repository. In particular, the transactional outbox, compliance services, user management and enforcement workflows have not been implemented. The diagrams are conceptual, and the detailed schema would require further normalization and stakeholder validation before production development.

## **Updated assessment progress**

| Section                               | Status                                        |
| ------------------------------------- | --------------------------------------------- |
| 1. Technical Coding Questions         | 🟡 All answers provided; verification pending |
| 2. Proof of Concept                   | ⚪ Deferred                                    |
| 3. Business Analysis & System Design  | 🟢 Written answers completed                  |
| 4. Project Planning, Security & QA    | 🔴 Next                                       |
| 5. Previous Application Demonstration | 🔴 Pending                                    |
| 6. Behavioural & Soft Skills          | 🔴 Pending                                    |

**Next: Section 4 — Project Planning, Security & Quality Assurance.**

That section will cover the security architecture, a realistic five-day POC implementation timeline, the complete testing strategy, at least ten manual test cases with expected results, and our CI/CD approach. No additional application development is required.