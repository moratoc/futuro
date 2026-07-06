"use client";

import { useEffect, useState } from "react";
import { formatMinor } from "@/lib/api";

interface Position {
  account_code: string;
  account_type: string;
  currency: string;
  balance_minor: number;
  entry_count: number;
}

interface Violation {
  ledger_transaction_id: string;
  currency: string;
  imbalance_minor: number;
}

interface Report {
  generated_at: string;
  positions: Position[];
  violations: Violation[];
  healthy: boolean;
}

export default function ReconciliationPage() {
  const [report, setReport] = useState<Report | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    fetch("/api/reconciliation")
      .then((r) => r.json())
      .then((body) => {
        if (body.error) setError(body.error);
        else setReport(body);
      })
      .catch((e) => setError(e.message));
  }, []);

  return (
    <main className="min-h-screen bg-gray-50 p-8">
      <div className="max-w-4xl mx-auto">
        <div className="mb-6 flex items-center justify-between">
          <div>
            <a href="/" className="text-sm text-blue-600 hover:underline">← Voltar</a>
            <h1 className="text-2xl font-bold text-gray-900 mt-2">Reconciliação interna</h1>
          </div>
          {report && (
            <span
              className={`inline-flex items-center gap-1.5 text-sm px-3 py-1.5 rounded-full ${
                report.healthy ? "text-green-700 bg-green-50" : "text-red-700 bg-red-50"
              }`}
            >
              <span className={`w-2 h-2 rounded-full ${report.healthy ? "bg-green-500" : "bg-red-500"}`} />
              {report.healthy ? "Ledger íntegro" : `${report.violations.length} violações`}
            </span>
          )}
        </div>

        {error && <div className="rounded-md bg-red-50 p-4 text-sm text-red-700 mb-6">{error}</div>}

        {report && report.violations.length > 0 && (
          <div className="bg-white rounded-lg border border-red-200 mb-6">
            <div className="px-6 py-4 border-b border-red-100 bg-red-50 rounded-t-lg">
              <h2 className="font-semibold text-red-900">Violações de invariante (soma ≠ 0)</h2>
            </div>
            <table className="min-w-full text-sm">
              <tbody className="divide-y divide-gray-100">
                {report.violations.map((v) => (
                  <tr key={`${v.ledger_transaction_id}-${v.currency}`}>
                    <td className="px-6 py-3 font-mono text-xs">{v.ledger_transaction_id}</td>
                    <td className="px-6 py-3">{v.currency}</td>
                    <td className="px-6 py-3 text-red-700 font-medium">
                      {formatMinor(v.imbalance_minor, v.currency)}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}

        {report && (
          <div className="bg-white rounded-lg border border-gray-200">
            <div className="px-6 py-4 border-b border-gray-100">
              <h2 className="font-semibold text-gray-900">Posição por conta</h2>
              <p className="text-xs text-gray-400 mt-1">
                Gerado em {new Date(report.generated_at).toLocaleString("pt-PT")}
              </p>
            </div>
            <table className="min-w-full text-sm">
              <thead className="bg-gray-50">
                <tr>
                  <th className="px-6 py-3 text-left font-medium text-gray-500">Conta</th>
                  <th className="px-6 py-3 text-left font-medium text-gray-500">Tipo</th>
                  <th className="px-6 py-3 text-right font-medium text-gray-500">Saldo</th>
                  <th className="px-6 py-3 text-right font-medium text-gray-500">Lançamentos</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-gray-100">
                {report.positions.map((p) => (
                  <tr key={p.account_code} className="hover:bg-gray-50">
                    <td className="px-6 py-3 font-mono text-xs text-gray-700">{p.account_code}</td>
                    <td className="px-6 py-3 text-gray-500">{p.account_type}</td>
                    <td className="px-6 py-3 text-right font-medium text-gray-900">
                      {formatMinor(p.balance_minor, p.currency)}
                    </td>
                    <td className="px-6 py-3 text-right text-gray-500">{p.entry_count}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}

        {!report && !error && <p className="text-sm text-gray-400">A carregar…</p>}
      </div>
    </main>
  );
}
