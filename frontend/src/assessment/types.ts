export interface Payer {
  payer_id: string;
  full_name: string;
  tin: string;
  phone: string;
}

export interface Assessment {
  assessment_id: string;
  revenue_code: string;
  revenue_name: string;
  control_number: string;
  currency: string;
  outstanding: string;
}

export type Channel =
  | "BANK"
  | "MOBILE_MONEY"
  | "CASH";

export interface PaymentLine {
  id: string;
  amount: string;
  channel: Channel;
  external_ref: string;
}

export interface PaymentRequest {
  payer_id: string;
  assessment_id: string;
  revenue_code: string;
  currency: string;
  amount: string;
  channel: Channel;
  external_ref: string;
}

export interface PaymentResult {
  external_ref: string;
  status: "ACCEPTED" | "REJECTED" | "FAILED";
  reason?: string;
}

export interface PaymentSummary {
  received: number;
  accepted: number;
  rejected: number;
  failed: number;
  results: PaymentResult[];
}