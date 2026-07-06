const BASE_URL = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";
const API_KEY = process.env.NEXT_PUBLIC_API_KEY ?? "dev-api-key-change-in-production";

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${BASE_URL}${path}`, {
    ...init,
    headers: {
      "Content-Type": "application/json",
      "X-Api-Key": API_KEY,
      ...init?.headers,
    },
  });

  if (!res.ok) {
    const body = await res.text();
    throw new Error(`${res.status} ${res.statusText}: ${body}`);
  }

  return res.json() as Promise<T>;
}

export const api = {
  get: <T>(path: string) => request<T>(path),
  post: <T>(path: string, body: unknown, extraHeaders?: HeadersInit) =>
    request<T>(path, {
      method: "POST",
      body: JSON.stringify(body),
      headers: extraHeaders,
    }),
};

export type RemittanceState =
  | "initiated"
  | "quoted"
  | "collected"
  | "compliance_check"
  | "paid"
  | "reconciled"
  | "failed"
  | "compensated";

export interface Quote {
  id: string;
  from_currency: string;
  to_currency: string;
  rate: string;
  fee_minor: number;
  fee_currency: string;
  amount_in_minor: number;
  amount_out_minor: number;
  expires_at: string;
}

export interface Remittance {
  id: string;
  customer_id: string;
  beneficiary_id: string;
  state: RemittanceState;
  quote?: Quote;
  state_updated_at: string;
  created_at: string;
  error_code?: string;
}

export interface Customer {
  id: string;
  full_name: string;
  email: string;
  kyc_status: string;
  created_at: string;
}

export interface Beneficiary {
  id: string;
  customer_id: string;
  name: string;
  lookup_key_type: string;
  lookup_key: string;
  sponsor_account_id?: string;
  created_at: string;
}

// Formata valor minor em string legível: 100000 EUR → "1 000,00 EUR"
export function formatMinor(amountMinor: number, currency: string): string {
  const major = amountMinor / 100;
  return (
    new Intl.NumberFormat("pt-PT", {
      minimumFractionDigits: 2,
      maximumFractionDigits: 2,
    }).format(major) +
    " " +
    currency
  );
}
