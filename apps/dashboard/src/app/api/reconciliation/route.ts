import { NextResponse } from "next/server";

// Proxy para GET /v1/admin/reconciliation — mantém a API key no servidor.
export async function GET() {
  const apiUrl = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";
  const apiKey = process.env.NEXT_PUBLIC_API_KEY ?? "dev-api-key-change-in-production";

  try {
    const res = await fetch(`${apiUrl}/v1/admin/reconciliation`, {
      headers: { "X-Api-Key": apiKey },
      signal: AbortSignal.timeout(5000),
      cache: "no-store",
    });
    if (!res.ok) {
      return NextResponse.json({ error: `API devolveu ${res.status}` }, { status: 502 });
    }
    return NextResponse.json(await res.json());
  } catch (e) {
    return NextResponse.json({ error: (e as Error).message }, { status: 502 });
  }
}
