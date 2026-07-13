import { NextResponse } from "next/server";
import { apiFetch } from "@/lib/server";

// GET /api/customers            → lista de clientes
// GET /api/customers?beneficiaries=<customerId> → beneficiários desse cliente
export async function GET(request: Request) {
  const { searchParams } = new URL(request.url);
  const beneficiariesOf = searchParams.get("beneficiaries");

  const path = beneficiariesOf
    ? `/v1/customers/${beneficiariesOf}/beneficiaries`
    : "/v1/customers?limit=50";

  try {
    const res = await apiFetch(path);
    if (!res.ok) return NextResponse.json({ data: [] }, { status: res.status });
    return NextResponse.json(await res.json());
  } catch {
    return NextResponse.json({ data: [] }, { status: 502 });
  }
}
