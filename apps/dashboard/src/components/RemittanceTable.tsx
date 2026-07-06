"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { api, formatMinor, type Remittance } from "@/lib/api";
import { StateBadge } from "@/components/StateBadge";

export function RemittanceTable() {
  const [remittances, setRemittances] = useState<Remittance[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    // Polling simples: atualiza a cada 5 s (Marco 2 — webhooks no Marco 3)
    const load = async () => {
      try {
        // A API não tem endpoint de listagem global ainda; usamos dados mock em dev
        // TODO Marco 3: GET /v1/remittances com paginação
        const res = await fetch("/api/remittances");
        if (!res.ok) throw new Error("Falha ao carregar remessas");
        const data = await res.json();
        setRemittances(data);
      } catch (e) {
        setError((e as Error).message);
      } finally {
        setLoading(false);
      }
    };
    load();
    const interval = setInterval(load, 5000);
    return () => clearInterval(interval);
  }, []);

  if (loading) return <p className="text-sm text-gray-400">A carregar...</p>;
  if (error)
    return (
      <div className="rounded-md bg-red-50 p-4 text-sm text-red-700">
        {error} —{" "}
        <a href="/api/remittances" className="underline" target="_blank">
          ver API
        </a>
      </div>
    );
  if (remittances.length === 0)
    return <p className="text-sm text-gray-400">Sem remessas registadas.</p>;

  return (
    <div className="overflow-x-auto">
      <table className="min-w-full divide-y divide-gray-200 text-sm">
        <thead className="bg-gray-50">
          <tr>
            <th className="px-4 py-3 text-left font-medium text-gray-500">ID</th>
            <th className="px-4 py-3 text-left font-medium text-gray-500">Estado</th>
            <th className="px-4 py-3 text-left font-medium text-gray-500">Valor</th>
            <th className="px-4 py-3 text-left font-medium text-gray-500">Criada</th>
            <th className="px-4 py-3" />
          </tr>
        </thead>
        <tbody className="divide-y divide-gray-100 bg-white">
          {remittances.map((r) => (
            <tr key={r.id} className="hover:bg-gray-50">
              <td className="px-4 py-3 font-mono text-xs text-gray-500">{r.id.slice(0, 8)}…</td>
              <td className="px-4 py-3">
                <StateBadge state={r.state} />
              </td>
              <td className="px-4 py-3 text-gray-900">
                {r.quote ? formatMinor(r.quote.amount_in_minor, r.quote.from_currency) : "—"}
              </td>
              <td className="px-4 py-3 text-gray-500">
                {new Date(r.created_at).toLocaleString("pt-PT")}
              </td>
              <td className="px-4 py-3 text-right">
                <Link href={`/remittances/${r.id}`} className="text-blue-600 hover:underline text-xs">
                  Ver →
                </Link>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
