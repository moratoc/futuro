import { NextResponse } from "next/server";
import { apiFetch } from "@/lib/server";

// Proxy para /v1/remittances da API Go — evita expor a API key no browser.
export async function GET(request: Request) {
  const { searchParams } = new URL(request.url);
  const qs = new URLSearchParams();
  for (const key of ["state", "limit", "offset"]) {
    const v = searchParams.get(key);
    if (v) qs.set(key, v);
  }

  try {
    const res = await apiFetch(`/v1/remittances?${qs}`);
    if (!res.ok) {
      return NextResponse.json({ data: [], total: 0 }, { status: 200 });
    }
    return NextResponse.json(await res.json());
  } catch {
    return NextResponse.json({ data: [], total: 0 }, { status: 200 });
  }
}

// Criação de remessa: gera a Idempotency-Key no servidor do dashboard.
export async function POST(request: Request) {
  const body = await request.json();
  try {
    const res = await apiFetch("/v1/remittances", {
      method: "POST",
      headers: { "Idempotency-Key": crypto.randomUUID() },
      body: JSON.stringify(body),
    });
    const payload = await res.json();
    return NextResponse.json(payload, { status: res.status });
  } catch (e) {
    return NextResponse.json({ error: (e as Error).message }, { status: 502 });
  }
}
