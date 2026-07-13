import { NextResponse } from "next/server";
import { apiFetch } from "@/lib/server";

const allowed = new Set(["collect", "compliance", "pay", "compensate"]);

// Encaminha acções da saga: POST /api/remittances/{id}/actions {action, body}
export async function POST(req: Request, { params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  const { action, body } = await req.json();

  if (!allowed.has(action)) {
    return NextResponse.json({ error: "acção inválida" }, { status: 400 });
  }

  try {
    const res = await apiFetch(`/v1/remittances/${id}/${action}`, {
      method: "POST",
      body: JSON.stringify(body ?? {}),
    });
    const payload = await res.json();
    return NextResponse.json(payload, { status: res.status });
  } catch (e) {
    return NextResponse.json({ error: (e as Error).message }, { status: 502 });
  }
}
