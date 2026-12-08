import { useState } from "react";

import {
    searchPayers,
    getAssessments,
    submitPayments,
} from "./paymentApi";

import type {
    Payer,
    Assessment,
    PaymentLine,
    PaymentRequest,
    PaymentSummary,
    Channel,
} from "./types";

import "./PaymentCapture.css";

const newLine = (): PaymentLine => ({
    id: crypto.randomUUID(),
    amount: "",
    channel: "CASH",
    external_ref: "",
});

// Convert decimal strings to integer cents.
function toCents(value: string): bigint {
    const [whole, fraction = ""] = value.split(".");

    return (
        BigInt(whole) * 100n +
        BigInt(fraction.padEnd(2, "0"))
    );
}

function formatCents(value: bigint): string {
    return `${value / 100n}.${(value % 100n)
        .toString()
        .padStart(2, "0")}`;
}

const validAmount = (value: string) =>
    /^\d{1,16}(\.\d{1,2})?$/.test(value) &&
    toCents(value) > 0n;

export default function PaymentCapture() {
    const [step, setStep] = useState(1);
    const [search, setSearch] = useState("");
    const [payers, setPayers] = useState<Payer[]>([]);
    const [payer, setPayer] = useState<Payer | null>(null);

    const [assessments, setAssessments] =
        useState<Assessment[]>([]);

    const [assessment, setAssessment] =
        useState<Assessment | null>(null);

    const [lines, setLines] =
        useState<PaymentLine[]>([newLine()]);

    const [summary, setSummary] =
        useState<PaymentSummary | null>(null);

    const [submitted, setSubmitted] =
        useState<PaymentRequest[]>([]);

    const [errors, setErrors] = useState<string[]>([]);
    const [busy, setBusy] = useState(false);

    const total = lines.reduce(
        (sum, line) =>
            sum + (
                validAmount(line.amount)
                    ? toCents(line.amount)
                    : 0n
            ),
        0n,
    );

    function updateLine(
        id: string,
        changes: Partial<PaymentLine>,
    ) {
        setLines((current) =>
            current.map((line) =>
                line.id === id
                    ? { ...line, ...changes }
                    : line,
            ),
        );
    }

    async function handleSearch() {
        setErrors([]);
        setPayer(null);
        setAssessment(null);
        setAssessments([]);
        setPayers([]);

        if (!search.trim()) {
            setErrors(["Enter a TIN, phone or water account."]);
            return;
        }

        setBusy(true);

        try {
            const results = await searchPayers(search.trim());

            setPayers(results);

            if (!results.length) {
                setErrors(["No matching payer found."]);
            }
        } catch (error) {
            setErrors([(error as Error).message]);
        } finally {
            setBusy(false);
        }
    }

    async function selectPayer(selected: Payer) {
        setPayer(selected);
        setAssessment(null);
        setAssessments([]);
        setErrors([]);
        setBusy(true);

        try {
            const results = await getAssessments(
                selected.payer_id,
            );

            setAssessments(results);

            if (!results.length) {
                setErrors(["No outstanding assessments found."]);
            }
        } catch (error) {
            setErrors([(error as Error).message]);
        } finally {
            setBusy(false);
        }
    }

    function validatePayments(): string[] {
        const messages: string[] = [];
        const references = new Set<string>();

        if (!payer || !assessment) {
            messages.push("Select a payer and assessment.");
        }

        if (lines.length < 1 || lines.length > 50) {
            messages.push("Provide between 1 and 50 payment lines.");
        }

        lines.forEach((line, index) => {
            const prefix = `Line ${index + 1}`;
            const reference = line.external_ref.trim();

            if (!validAmount(line.amount)) {
                messages.push(`${prefix}: Invalid amount.`);
            }

            if (!["BANK", "MOBILE_MONEY", "CASH"]
                .includes(line.channel)) {
                messages.push(`${prefix}: Invalid channel.`);
            }

            if (!reference || reference.length > 150) {
                messages.push(`${prefix}: Invalid reference.`);
            } else if (references.has(reference)) {
                messages.push(`${prefix}: Duplicate reference.`);
            }

            references.add(reference);
        });

        if (
            assessment &&
            total > toCents(assessment.outstanding)
        ) {
            messages.push(
                "Total payment exceeds the outstanding balance.",
            );
        }

        return messages;
    }

    async function handleSubmit() {
        if (busy) return;

        const validationErrors = validatePayments();

        setErrors(validationErrors);

        if (validationErrors.length || !payer || !assessment) {
            return;
        }

        const payload: PaymentRequest[] = lines.map((line) => ({
            payer_id: payer.payer_id,
            assessment_id: assessment.assessment_id,
            revenue_code: assessment.revenue_code,
            currency: assessment.currency,
            amount: line.amount,
            channel: line.channel,
            external_ref: line.external_ref.trim(),
        }));

        setBusy(true);

        try {
            const result = await submitPayments(payload);

            setSubmitted(payload);
            setSummary(result);
            setStep(3);
        } catch (error) {
            setErrors([
                (error as Error).message,
                "Check transaction status before retrying. Retain the original references.",
            ]);
        } finally {
            setBusy(false);
        }
    }

    function reset() {
        setStep(1);
        setSearch("");
        setPayers([]);
        setPayer(null);
        setAssessment(null);
        setAssessments([]);
        setLines([newLine()]);
        setSubmitted([]);
        setSummary(null);
        setErrors([]);
    }

    return (
        <main className="capture-container">
            <header className="capture-header">
                <span>IRCUB · Revenue Collection</span>
                <h1>Capture Payment</h1>
                <p>Register payments against outstanding assessments.</p>
            </header>

            <nav className="stepper" aria-label="Payment progress">
                {["Payer details", "Payment lines", "Confirmation"]
                    .map((label, index) => (
                        <div
                            key={label}
                            className={step >= index + 1 ? "active" : ""}
                            aria-current={
                                step === index + 1 ? "step" : undefined
                            }
                        >
                            {index + 1}. {label}
                        </div>
                    ))}
            </nav>

            {errors.length > 0 && (
                <div className="error-box" role="alert">
                    {errors.map((error, index) => (
                        <p key={index}>{error}</p>
                    ))}
                </div>
            )}

            {step === 1 && (
                <section className="capture-panel">
                    <h2>Find a payer</h2>

                    <label htmlFor="payer-search">
                        TIN, phone or water account number
                    </label>

                    <div className="search-row">
                        <input
                            id="payer-search"
                            value={search}
                            disabled={busy}
                            onChange={(e) => setSearch(e.target.value)}
                            placeholder="e.g. TIN-DEMO-001"
                            onKeyDown={(e) => {
                                if (e.key === "Enter" && !busy) {
                                    void handleSearch();
                                }
                            }}
                        />

                        <button
                            disabled={busy}
                            onClick={handleSearch}
                        >
                            {busy ? "Please wait..." : "Search"}
                        </button>
                    </div>

                    {payers.map((item) => (
                        <button
                            key={item.payer_id}
                            className={`payer-option ${payer?.payer_id === item.payer_id
                                ? "selected"
                                : ""
                                }`}
                            disabled={busy}
                            onClick={() => selectPayer(item)}
                        >
                            <strong>{item.full_name}</strong>
                            <span>{item.tin} · {item.phone}</span>
                        </button>
                    ))}

                    {payer && (
                        <>
                            <label htmlFor="assessment">
                                Revenue type and assessment
                            </label>

                            <select
                                id="assessment"
                                disabled={busy}
                                value={assessment?.assessment_id || ""}
                                onChange={(e) =>
                                    setAssessment(
                                        assessments.find(
                                            (a) => a.assessment_id === e.target.value,
                                        ) || null,
                                    )
                                }
                            >
                                <option value="">Select assessment</option>

                                {assessments.map((item) => (
                                    <option
                                        key={item.assessment_id}
                                        value={item.assessment_id}
                                    >
                                        {item.revenue_name} — {item.control_number}
                                    </option>
                                ))}
                            </select>

                            {assessment && (
                                <p className="balance">
                                    Outstanding: {assessment.currency}{" "}
                                    {assessment.outstanding}
                                </p>
                            )}
                        </>
                    )}

                    <button
                        className="primary-button"
                        disabled={!payer || !assessment || busy}
                        onClick={() => {
                            setErrors([]);
                            setStep(2);
                        }}
                    >
                        Continue to payment
                    </button>
                </section>
            )}

            {step === 2 && (
                <section className="capture-panel">
                    <h2>Enter payment details</h2>

                    <div className="payer-summary">
                        <strong>{payer?.full_name}</strong>
                        <p>{assessment?.revenue_name}</p>
                        <p>
                            Outstanding: {assessment?.currency}{" "}
                            {assessment?.outstanding}
                        </p>
                    </div>

                    {lines.map((line, index) => (
                        <fieldset key={line.id} disabled={busy}>
                            <legend>Payment line {index + 1}</legend>

                            <div className="payment-grid">
                                <label>
                                    Amount ({assessment?.currency})
                                    <input
                                        inputMode="decimal"
                                        value={line.amount}
                                        placeholder="0.00"
                                        onChange={(e) =>
                                            updateLine(line.id, {
                                                amount: e.target.value,
                                            })
                                        }
                                    />
                                </label>

                                <label>
                                    Channel
                                    <select
                                        value={line.channel}
                                        onChange={(e) =>
                                            updateLine(line.id, {
                                                channel: e.target.value as Channel,
                                            })
                                        }
                                    >
                                        <option value="CASH">Cash</option>
                                        <option value="BANK">Bank</option>
                                        <option value="MOBILE_MONEY">
                                            Mobile money
                                        </option>
                                    </select>
                                </label>

                                <label className="reference-field">
                                    External reference
                                    <input
                                        value={line.external_ref}
                                        maxLength={150}
                                        onChange={(e) =>
                                            updateLine(line.id, {
                                                external_ref: e.target.value,
                                            })
                                        }
                                    />
                                </label>
                            </div>

                            <button
                                className="secondary-button"
                                disabled={lines.length === 1 || busy}
                                onClick={() =>
                                    setLines((current) =>
                                        current.filter((l) => l.id !== line.id),
                                    )
                                }
                            >
                                Remove line
                            </button>
                        </fieldset>
                    ))}

                    <button
                        className="secondary-button"
                        disabled={busy || lines.length >= 50}
                        onClick={() =>
                            setLines((current) => [...current, newLine()])
                        }
                    >
                        + Add payment line
                    </button>

                    <div className="payment-total">
                        <span>Total payment</span>
                        <strong>
                            {assessment?.currency} {formatCents(total)}
                        </strong>
                    </div>

                    <div className="action-row">
                        <button
                            className="secondary-button"
                            disabled={busy}
                            onClick={() => {
                                setErrors([]);
                                setStep(1);
                            }}
                        >
                            Back
                        </button>

                        <button
                            disabled={busy}
                            onClick={handleSubmit}
                        >
                            {busy ? "Processing..." : "Submit payments"}
                        </button>
                    </div>
                </section>
            )}

            {step === 3 && summary && (() => {
                const acceptedReferences = new Set(
                    summary.results
                        .filter((r) => r.status === "ACCEPTED")
                        .map((r) => r.external_ref),
                );

                const acceptedPayments = submitted.filter(
                    (p) => acceptedReferences.has(p.external_ref),
                );

                const acceptedTotal = acceptedPayments.reduce(
                    (sum, p) => sum + toCents(p.amount),
                    0n,
                );

                return (
                    <section className="capture-panel">
                        <div className="no-print">
                            <h2>Payment processing results</h2>

                            <div className="summary-grid">
                                <div>Received <strong>{summary.received}</strong></div>
                                <div>Accepted <strong>{summary.accepted}</strong></div>
                                <div>Rejected <strong>{summary.rejected}</strong></div>
                                <div>Failed <strong>{summary.failed}</strong></div>
                            </div>

                            {summary.results.map((result, index) => (
                                <div
                                    key={index}
                                    className={`result-row ${result.status.toLowerCase()}`}
                                >
                                    <strong>{result.external_ref}</strong>
                                    <span>{result.status}</span>
                                    {result.reason && <p>{result.reason}</p>}
                                </div>
                            ))}

                            {summary.failed > 0 && (
                                <p role="alert">
                                    Some payments could not be confirmed.
                                    Verify their status before retrying.
                                </p>
                            )}
                        </div>

                        {acceptedPayments.length > 0 && (
                            <article id="receipt" className="receipt">
                                <h2>IRCUB Payment Receipt</h2>

                                <p>Payer: {payer?.full_name}</p>
                                <p>TIN: {payer?.tin}</p>
                                <p>Revenue: {assessment?.revenue_name}</p>
                                <p>Assessment: {assessment?.control_number}</p>

                                <table>
                                    <thead>
                                        <tr>
                                            <th>Reference</th>
                                            <th>Channel</th>
                                            <th>Amount</th>
                                        </tr>
                                    </thead>
                                    <tbody>
                                        {acceptedPayments.map((payment) => (
                                            <tr key={payment.external_ref}>
                                                <td>{payment.external_ref}</td>
                                                <td>{payment.channel}</td>
                                                <td>
                                                    {formatCents(toCents(payment.amount))}
                                                </td>
                                            </tr>
                                        ))}
                                    </tbody>
                                </table>

                                <h3>
                                    Total received: {assessment?.currency}{" "}
                                    {formatCents(acceptedTotal)}
                                </h3>
                            </article>
                        )}

                        <div className="action-row no-print">
                            <button
                                className="secondary-button"
                                onClick={reset}
                            >
                                New payment
                            </button>

                            <button
                                disabled={!acceptedPayments.length}
                                onClick={() => window.print()}
                            >
                                Print receipt
                            </button>
                        </div>
                    </section>
                );
            })()}
        </main>
    );
}