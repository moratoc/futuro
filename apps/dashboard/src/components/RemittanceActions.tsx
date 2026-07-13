"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import type { RemittanceState } from "@/lib/api";

// Acções disponíveis por estado — espelha a máquina de estados da saga.
const nextActions: Partial<Record<RemittanceState, { action: string; label: string; body?: object }>> = {
  quoted: { action: "collect", label: "Confirmar recolha", body: { customer_ref: "DASH" } },
  collected: {
    action: "compliance",
    label: "Executar conformidade (AML)",
    body: { sender_country: "PT", receiver_country: "AO", purpose: "family_support" },
  },
  compliance_check: { action: "pay", label: "Pagar beneficiário" },
  failed: { action: "compensate", label: "Compensar (devolver fundos)" },
};

export function RemittanceActions({
  id,
  state,
  senderName,
  beneficiaryName,
  lookupKeyType,
  lookupKey,
}: {
  id: string;
  state: RemittanceState;
  senderName: string;
  beneficiaryName: string;
  lookupKeyType: string;
  lookupKey: string;
}) {
  const router = useRouter();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const next = nextActions[state];
  if (!next) return null;

  const run = async () => {
    setBusy(true);
    setError(null);

    let body: object = next.body ?? {};
    if (next.action === "compliance") {
      body = { ...body, sender_name: senderName, receiver_name: beneficiaryName };
    }
    if (next.action === "pay") {
      body = { beneficiary_name: beneficiaryName, lookup_key_type: lookupKeyType, lookup_key: lookupKey };
    }

    try {
      const res = await fetch(`/api/remittances/${id}/actions`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ action: next.action, body }),
      });
      const payload = await res.json();
      if (!res.ok) throw new Error(payload.error ?? `Erro ${res.status}`);
      router.refresh();
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="px-6 py-4 border-t border-gray-100">
      {error && <div className="rounded-md bg-red-50 p-3 text-sm text-red-700 mb-3">{error}</div>}
      <button
        onClick={run}
        disabled={busy}
        className={`w-full rounded-md py-2.5 text-sm font-medium text-white disabled:opacity-50 ${
          next.action === "compensate" ? "bg-purple-600 hover:bg-purple-700" : "bg-blue-600 hover:bg-blue-700"
        }`}
      >
        {busy ? "A processar…" : next.label}
      </button>
    </div>
  );
}
