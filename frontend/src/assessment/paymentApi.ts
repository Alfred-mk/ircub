import type {
  Payer,
  Assessment,
  PaymentRequest,
  PaymentSummary,
} from "./types";

const BASE = "/api/v1/capture";

async function request<T>(
  path: string,
  options?: RequestInit,
): Promise<T> {
  const response = await fetch(`${BASE}${path}`, options);
  const data = await response.json();

  if (!response.ok) {
    throw new Error(data.error || "Request failed");
  }

  return data as T;
}

export function searchPayers(search: string) {
  return request<Payer[]>(
    `/payers?search=${encodeURIComponent(search)}`,
  );
}

export function getAssessments(payerId: string) {
  return request<Assessment[]>(
    `/payers/${encodeURIComponent(payerId)}/assessments`,
  );
}

export async function submitPayments(
  payments: PaymentRequest[],
): Promise<PaymentSummary> {

  const response = await fetch(`${BASE}/payments`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(payments),
  });

  const data = await response.json();

  // HTTP 503 may contain partially successful results.
  if (
    response.status === 503 &&
    Array.isArray(data.results)
  ) {
    return data as PaymentSummary;
  }

  if (!response.ok) {
    throw new Error(data.error || "Submission failed");
  }

  return data as PaymentSummary;
}