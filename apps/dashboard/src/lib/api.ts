const BASE_URL = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";
const API_KEY = process.env.NEXT_PUBLIC_API_KEY ?? "";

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
  post: <T>(path: string, body: unknown) =>
    request<T>(path, { method: "POST", body: JSON.stringify(body) }),
};

// Tipos gerados do OpenAPI (stub — serão gerados automaticamente no Marco 1)
export type RemittanceState =
  | "initiated"
  | "quoted"
  | "collected"
  | "compliance_check"
  | "paid"
  | "reconciled"
  | "failed"
  | "compensated";

export interface Remittance {
  id: string;
  customer_id: string;
  beneficiary_id: string;
  state: RemittanceState;
  state_updated_at: string;
  created_at: string;
  error_code?: string;
}
