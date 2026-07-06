import { NextResponse } from "next/server";

// Proxy para a API Go — devolve dados mock até o endpoint GET /v1/remittances
// ser implementado no Marco 3. Formato idêntico ao que a API real irá devolver.
export async function GET() {
  const apiUrl = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";
  const apiKey = process.env.NEXT_PUBLIC_API_KEY ?? "dev-api-key-change-in-production";

  // Verifica se a API está acessível
  try {
    const health = await fetch(`${apiUrl}/health`, { signal: AbortSignal.timeout(2000) });
    if (!health.ok) throw new Error("API indisponível");
  } catch {
    return NextResponse.json([], { status: 200 });
  }

  // TODO Marco 3: GET /v1/remittances — por agora devolve lista vazia
  // quando a API real tiver o endpoint, substituir por:
  // const res = await fetch(`${apiUrl}/v1/remittances`, { headers: { "X-Api-Key": apiKey } });
  // return NextResponse.json(await res.json());
  void apiKey;
  return NextResponse.json([]);
}
