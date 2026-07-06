import { NextResponse } from "next/server";

// Proxy para GET /v1/remittances da API Go — evita expor a API key no browser.
export async function GET(request: Request) {
  const apiUrl = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";
  const apiKey = process.env.NEXT_PUBLIC_API_KEY ?? "dev-api-key-change-in-production";

  const { searchParams } = new URL(request.url);
  const qs = new URLSearchParams();
  for (const key of ["state", "limit", "offset"]) {
    const v = searchParams.get(key);
    if (v) qs.set(key, v);
  }

  try {
    const res = await fetch(`${apiUrl}/v1/remittances?${qs}`, {
      headers: { "X-Api-Key": apiKey },
      signal: AbortSignal.timeout(5000),
      cache: "no-store",
    });
    if (!res.ok) {
      return NextResponse.json({ data: [], total: 0 }, { status: 200 });
    }
    const body = await res.json();
    return NextResponse.json(body);
  } catch {
    return NextResponse.json({ data: [], total: 0 }, { status: 200 });
  }
}
