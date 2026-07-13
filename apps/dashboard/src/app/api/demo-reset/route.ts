import { NextResponse } from "next/server";
import { apiFetch } from "@/lib/server";

export async function POST() {
  try {
    const res = await apiFetch("/v1/admin/demo/reset", { method: "POST" });
    const body = await res.json();
    return NextResponse.json(body, { status: res.status });
  } catch (e) {
    return NextResponse.json({ error: (e as Error).message }, { status: 502 });
  }
}
