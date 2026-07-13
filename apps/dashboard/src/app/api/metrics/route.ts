import { NextResponse } from "next/server";
import { apiFetch } from "@/lib/server";

export async function GET() {
  try {
    const res = await apiFetch("/v1/admin/metrics");
    if (!res.ok) return NextResponse.json({ error: `API ${res.status}` }, { status: 502 });
    return NextResponse.json(await res.json());
  } catch (e) {
    return NextResponse.json({ error: (e as Error).message }, { status: 502 });
  }
}
