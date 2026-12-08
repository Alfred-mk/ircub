# Section 6 — Behavioural & Soft Skills Scenarios

## 6.1 Stakeholder Management

**Question:** You are working with the Ministry of Finance and the Water Agency, and both frequently change requirements. How would you ensure the project stays on track while accommodating their needs?

**Answer:**

I would establish a structured requirements management and change control process that accommodates evolving business needs without compromising delivery commitments.

- **Establishing a baseline:** Agree on the initial scope, business objectives, acceptance criteria and delivery milestones with both stakeholders.
- **Centralising requirements:** Maintain a shared, prioritised product backlog that provides visibility into requested changes and their status.
- **Impact assessment:** Evaluate each change against implementation effort, dependencies, security, financial integrity and delivery timelines.
- **Prioritisation:** Distinguish mandatory regulatory and operational requirements from desirable enhancements.
- **Change approval:** Obtain agreement from designated decision-makers before introducing changes that affect committed scope, budget or timelines.
- **Iterative delivery:** Conduct regular demonstrations and feedback sessions to identify misunderstandings early.
- **Configurable architecture:** Where appropriate, implement configurable tariffs, revenue types, approval workflows and escalation rules instead of hardcoding frequently changing business policies.

If the Ministry of Finance and Water Agency have conflicting requirements, I would facilitate a joint discussion, present the technical and business implications of each option, and obtain a documented decision.

My objective would not be to prevent change, but to ensure that changes are understood, prioritised and introduced in a controlled manner.

## 6.2 Conflict Resolution

**Question:** A fellow developer submitted poorly written code that caused delays. How would you address this while maintaining team morale?

**Answer:**

I would address the technical problem without making the situation personal or creating a culture of blame.

First, I would review the affected code to understand the specific issues, their impact and whether contributing factors included unclear requirements, time pressure, insufficient experience or architectural complexity.

1. Speak privately with the developer and discuss specific technical concerns rather than criticising their abilities.
2. Explain the impact using concrete examples, such as failing tests, transaction inconsistencies or maintainability issues.
3. Agree on a remediation plan, prioritising defects that block delivery or introduce significant risks.
4. Offer support through pair programming, architectural guidance or targeted code reviews.
5. Introduce regression tests to prevent the identified defects from recurring.
6. Strengthen team-wide engineering standards through automated checks, coding conventions and pull request reviews.

If the affected code handled financial transactions, I would prevent its deployment until the integrity issues were resolved.

If the problem persisted despite guidance and support, I would escalate it appropriately to the engineering manager with documented evidence.

My responsibility as a senior engineer is both to maintain engineering quality and to help other developers improve.

## 6.3 Deadline Management

**Question:** A critical module is delayed, and the go-live date is two weeks away. What steps would you take to meet the deadline without compromising quality?

**Answer:**

I would immediately assess the actual delivery risk, identify the causes of the delay and establish a recovery plan based on the remaining time and available resources.

| Action | Approach |
|---|---|
| Assess the situation | Identify incomplete functionality, blockers, dependencies and outstanding defects |
| Determine critical scope | Separate go-live requirements from non-essential enhancements |
| Re-estimate effort | Break remaining work into smaller, measurable deliverables |
| Reallocate resources | Assign available engineers to critical-path activities |
| Remove blockers | Resolve outstanding technical and stakeholder decisions |
| Parallelise work | Run implementation, testing and documentation concurrently where possible |
| Increase visibility | Conduct daily progress reviews and communicate risks early |
| Establish release gates | Define mandatory security, financial integrity and acceptance checks |

### Proposed two-week recovery plan

| Activity | Working days |
|---|---|
| Assessment and planning | 1 |
| Critical implementation | 2–6 |
| Integration testing | 3–7 |
| Defect resolution | 5–8 |
| User acceptance testing | 7–8 |
| Release readiness | 9 |
| Go-live | 10 |

This schedule is illustrative and assumes sufficient engineering resources.

I would consider feature flags or phased deployment to defer non-essential functionality without destabilising the system.

However, I would not compromise authentication, authorisation, payment integrity, reconciliation, auditability or critical testing simply to meet a deadline.

If the remaining work cannot be completed safely, I would present stakeholders with realistic alternatives, including a reduced approved scope, phased rollout or revised go-live date.

A deadline should never justify introducing unacceptable financial or operational risks.

## 6.4 Production Incident

**Question:** On the last day of the financial year, payments are being received from banks but are not being posted to FMIS. Describe how you would investigate, communicate with stakeholders, and resolve the issue.

**Answer:**

I would classify this as a critical production incident because it affects government financial reporting, reconciliation and year-end closure.

My immediate priorities would be preserving incoming payments, preventing duplicate FMIS postings, establishing the extent of the failure and restoring normal operations.

### A. Incident containment

I would activate the incident response process, establish an incident owner and confirm that incoming bank payments are still being successfully recorded in IRCUB.

I would avoid stopping payment collection unless there was evidence that continuing to accept payments would compromise financial integrity.

Where necessary, I would pause the affected FMIS posting workers to prevent uncontrolled retries or duplicate journals.

### B. Technical investigation

Investigation path: Bank callback → IRCUB committed payment → Outbox/RabbitMQ → FMIS posting worker → Journal validation → FMIS API.

Successful receipt and persistence must be confirmed rather than assumed.

| Component | Investigation |
|---|---|
| Payment database | Confirm successful payments and identify unposted transactions |
| RabbitMQ | Check queue depth, consumer availability, unacknowledged messages and dead-letter queues |
| FMIS worker | Review application logs, exceptions and retry history |
| Journal generation | Validate debit and credit totals, GL mappings and currency |
| Authentication | Check expired API credentials, tokens and certificates |
| Network | Check DNS, connectivity, TLS and API timeouts |
| FMIS | Confirm service availability, maintenance windows and fiscal period restrictions |
| Recent deployments | Identify configuration or application changes preceding the incident |

Given that the incident occurs at financial year-end, I would specifically investigate whether FMIS has closed the accounting period or rejected journals due to fiscal-year validation rules.

### C. Quantify the financial impact

I would produce an incident reconciliation report containing the number and value of affected payments, broken down by revenue type, currency, channel and posting status.

| Illustrative metric | USD |
|---|---:|
| Bank collections | 1,250,000 |
| Recorded in IRCUB | 1,250,000 |
| Confirmed in FMIS | 875,000 |
| Unreconciled amount | 375,000 |

These synthetic figures illustrate 70% posted and 30% unreconciled. An unreconciled amount does not necessarily indicate lost revenue. Some journals may have been accepted by FMIS without IRCUB receiving confirmation.

### D. Stakeholder communication

I would immediately notify the Ministry of Finance, relevant Water Agency representatives, the ICT team and FMIS support personnel.

An initial communication would be:

> **Critical Incident — FMIS Posting Delays**
>
> We have identified an interruption affecting the posting of revenue collections from IRCUB to FMIS.
>
> Our immediate priority is to verify that incoming payments remain securely recorded, establish the value of affected transactions and prevent duplicate financial postings.
>
> The technical team is investigating the integration failure and coordinating with FMIS support.
>
> We will provide progress updates every 30 minutes, including the confirmed financial impact, recovery status and any operational actions required.

I would maintain a regular communication cadence without providing speculative root causes or unverified recovery timelines.

### E. Resolution and recovery

1. Correct the affected configuration, application component or integration dependency.
2. Verify the fix against a controlled test journal.
3. Query FMIS to identify journals that may already have been accepted.
4. Reconcile existing FMIS references against IRCUB batch identifiers.
5. Resume posting outstanding journals using their original idempotency keys.
6. Process the backlog in controlled batches while monitoring error rates.
7. Reconcile totals between bank statements, IRCUB and FMIS.
8. Obtain confirmation from the finance team before closing the incident.

If the accounting period has closed, I would coordinate with authorised finance personnel to determine the approved posting procedure rather than manually changing financial transaction dates.

### F. Post-incident review

After recovery, I would document the root cause, incident timeline, financial impact, resolution and preventive measures.

Potential improvements would include automated reconciliation alerts, queue backlog monitoring, credential expiry alerts, fiscal-period validation, durable retry mechanisms and year-end operational readiness testing.

The incident would only be considered resolved once financial records are fully reconciled, not merely when the FMIS API starts responding again.

## 6.5 Integrity & Ethics

**Question:** A senior official asks you to directly edit a payment record in the production database to clear a taxpayer's arrears without following the approved reversal process. How would you respond?

**Answer:**

I would respectfully decline the request because directly modifying financial records outside the approved process would compromise audit integrity, financial accountability and potentially violate regulatory requirements.

I would explain that such an alteration could introduce inconsistencies between the taxpayer's balance, bank records, IRCUB reports and FMIS.

1. Establish the legitimate business reason behind the requested adjustment.
2. Explain the approved reversal, waiver or financial adjustment procedure.
3. Request the necessary supporting documentation and authorisation.
4. Ensure the adjustment is initiated and approved by separate authorised individuals.
5. Preserve the original transaction and record an appropriate compensating entry.
6. Ensure that the adjustment is reflected in the audit trail and FMIS reconciliation.
7. Document and escalate any continued pressure to bypass established controls through the appropriate governance channels.

I would communicate my position professionally:

> I understand the need to resolve the taxpayer's outstanding balance. However, directly modifying the production payment record would bypass our financial controls and compromise reconciliation. I can facilitate the approved adjustment process so that the issue is resolved correctly and remains fully auditable.

My obligation is to protect the integrity of the system and its financial records, regardless of the seniority of the person requesting the change.

## 6.6 Knowledge Transfer

**Question:** The client's ICT team will take over first-line support after go-live. How would you prepare them?

**Answer:**

I would treat knowledge transfer as a formal project deliverable that begins before go-live rather than as a single handover meeting.

My objective would be to ensure that the client's ICT team can independently operate, monitor, troubleshoot and escalate issues within IRCUB.

### A. Documentation deliverables

| Document | Contents |
|---|---|
| System architecture | Application components, infrastructure and integration dependencies |
| Technical documentation | Repository structure, technology stack and configuration |
| Deployment guide | Installation, upgrades, migrations and rollback procedures |
| API documentation | OpenAPI specification, authentication and integration examples |
| Database documentation | ERD, table relationships and financial integrity constraints |
| Operations manual | Monitoring, service management and routine maintenance |
| Troubleshooting runbook | Common errors, diagnostic commands and recovery procedures |
| Security guide | User management, permissions, credential rotation and incident reporting |
| Disaster recovery guide | Backup schedules, restoration procedures and recovery objectives |
| Escalation matrix | Support responsibilities, severity levels and contact procedures |
| User manuals | Role-specific operational workflows |

### B. Practical training

I would organise hands-on training sessions using a staging environment populated with synthetic data.

| Session | Training focus |
|---|---|
| 1 | System architecture and infrastructure |
| 2 | User management, RBAC and security |
| 3 | Payer registry, assessments and water billing |
| 4 | Payment channels, callbacks and reconciliation |
| 5 | FMIS posting, failed batches and recovery |
| 6 | Monitoring, troubleshooting and incident management |
| 7 | Deployment, backups and disaster recovery |

The ICT team would perform practical exercises rather than only observe demonstrations.

### C. Support responsibility model

| Level | Responsibility |
|---|---|
| Level 1 — Client ICT Support | User assistance, account management, monitoring, initial diagnosis and incident logging |
| Level 2 — Application & Infrastructure Support | Advanced troubleshooting, failed integrations, service recovery and configuration issues |
| Level 3 — Engineering Team | Software defects, architectural issues, complex data integrity incidents and code changes |

First-line support would not receive unrestricted production database access. Their permissions would be limited to approved operational activities.

### D. Operational readiness assessment

Before completing the handover, I would require the ICT team to demonstrate that they can independently perform essential operational tasks.

- [ ] Create and deactivate users.
- [ ] Configure roles and permissions.
- [ ] Investigate a failed payment callback.
- [ ] Identify and escalate a reconciliation discrepancy.
- [ ] Investigate a failed FMIS batch.
- [ ] Inspect application logs and service health.
- [ ] Restart an authorised application service safely.
- [ ] Restore a database backup in a test environment.
- [ ] Execute a staging deployment.
- [ ] Follow the incident escalation procedure.

### E. Post-go-live support

I would recommend an agreed hypercare period of two to four weeks, during which the development team remains available while the client's ICT team gradually assumes operational responsibility.

This would include joint incident reviews, scheduled support meetings, documentation improvements and progressive transfer of responsibilities.

The handover would conclude with formal acceptance from the client, confirmation of operational readiness and an agreed ongoing support arrangement.

Success would be measured by the client's ability to operate the system independently, not simply by the number of training sessions conducted.

---

**Assumptions:** The incident figures, recovery schedule, communication cadence and hypercare period are illustrative proposals, not claims about actual incidents or completed activities.
