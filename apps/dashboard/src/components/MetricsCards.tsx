"use client";

import { useEffect, useState } from "react";
import { formatMinor } from "@/lib/api";

interface Metrics {
  remittances_today: number;
  volume_today_minor: number;
  volume_currency: string;
  success_rate: number;
}

export function MetricsCards() {
  const [m, setM] = useState<Metrics | null>(null);

  useEffect(() => {
    const load = () => fetch("/api/metrics").then((r) => r.json()).then((b) => !b.error && setM(b));
    load();
    const t = setInterval(load, 10000);
    return () => clearInterval(t);
  }, []);

  const cards = [
    { label: "Remessas hoje", value: m ? String(m.remittances_today) : "—" },
    { label: "Volume hoje", value: m ? formatMinor(m.volume_today_minor, m.volume_currency) : "—" },
    { label: "Taxa de sucesso", value: m ? `${Math.round(m.success_rate * 100)}%` : "—" },
  ];

  return (
    <div className="grid grid-cols-3 gap-4 mb-8">
      {cards.map((c) => (
        <div key={c.label} className="bg-white rounded-lg border border-gray-200 p-4">
          <p className="text-xs text-gray-500 uppercase tracking-wide">{c.label}</p>
          <p className="text-2xl font-semibold text-gray-900 mt-1">{c.value}</p>
        </div>
      ))}
    </div>
  );
}

export function DemoResetButton() {
  const [busy, setBusy] = useState(false);

  const reset = async () => {
    if (!confirm("Repor o ambiente de demonstração? Todos os dados são substituídos.")) return;
    setBusy(true);
    await fetch("/api/demo-reset", { method: "POST" });
    window.location.reload();
  };

  return (
    <button
      onClick={reset}
      disabled={busy}
      className="text-sm text-gray-500 hover:text-gray-700 border border-gray-200 rounded-md px-3 py-1.5 disabled:opacity-50"
    >
      {busy ? "A repor…" : "↺ Reset demo"}
    </button>
  );
}
