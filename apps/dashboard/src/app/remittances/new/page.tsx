"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";

interface Customer {
  id: string;
  full_name: string;
  kyc_status: string;
}

interface Beneficiary {
  id: string;
  name: string;
  lookup_key_type: string;
  lookup_key: string;
}

export default function NewRemittancePage() {
  const router = useRouter();
  const [customers, setCustomers] = useState<Customer[]>([]);
  const [beneficiaries, setBeneficiaries] = useState<Beneficiary[]>([]);
  const [customerId, setCustomerId] = useState("");
  const [beneficiaryId, setBeneficiaryId] = useState("");
  const [amount, setAmount] = useState("100");
  const [error, setError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  useEffect(() => {
    fetch("/api/customers")
      .then((r) => r.json())
      .then((b) => setCustomers((b.data ?? []).filter((c: Customer) => c.kyc_status === "approved")));
  }, []);

  useEffect(() => {
    if (!customerId) return setBeneficiaries([]);
    fetch(`/api/customers?beneficiaries=${customerId}`)
      .then((r) => r.json())
      .then((b) => setBeneficiaries(b.data ?? []));
  }, [customerId]);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    setSubmitting(true);
    try {
      const amountMinor = Math.round(parseFloat(amount.replace(",", ".")) * 100);
      const res = await fetch("/api/remittances", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          customer_id: customerId,
          beneficiary_id: beneficiaryId,
          amount_minor: amountMinor,
          currency: "EUR",
        }),
      });
      const body = await res.json();
      if (!res.ok) throw new Error(body.error ?? `Erro ${res.status}`);
      router.push(`/remittances/${body.id}`);
    } catch (err) {
      setError((err as Error).message);
      setSubmitting(false);
    }
  };

  return (
    <main className="min-h-screen bg-gray-50 p-8">
      <div className="max-w-lg mx-auto">
        <a href="/" className="text-sm text-blue-600 hover:underline">← Voltar</a>
        <h1 className="text-2xl font-bold text-gray-900 mt-2 mb-6">Nova remessa</h1>

        <form onSubmit={submit} className="bg-white rounded-lg border border-gray-200 p-6 space-y-5">
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1.5">Remetente</label>
            <select
              required
              value={customerId}
              onChange={(e) => setCustomerId(e.target.value)}
              className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm"
            >
              <option value="">Escolher remetente (KYC aprovado)…</option>
              {customers.map((c) => (
                <option key={c.id} value={c.id}>{c.full_name}</option>
              ))}
            </select>
          </div>

          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1.5">Beneficiário</label>
            <select
              required
              value={beneficiaryId}
              onChange={(e) => setBeneficiaryId(e.target.value)}
              disabled={!customerId}
              className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm disabled:bg-gray-50"
            >
              <option value="">Escolher beneficiário…</option>
              {beneficiaries.map((b) => (
                <option key={b.id} value={b.id}>
                  {b.name} ({b.lookup_key_type}: {b.lookup_key})
                </option>
              ))}
            </select>
          </div>

          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1.5">Montante (EUR)</label>
            <input
              required
              type="text"
              inputMode="decimal"
              value={amount}
              onChange={(e) => setAmount(e.target.value)}
              className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm"
              placeholder="100,00"
            />
            <p className="text-xs text-gray-400 mt-1">Limite por remessa: 2 000,00 EUR</p>
          </div>

          {error && <div className="rounded-md bg-red-50 p-3 text-sm text-red-700">{error}</div>}

          <button
            type="submit"
            disabled={submitting || !customerId || !beneficiaryId}
            className="w-full rounded-md bg-blue-600 py-2.5 text-sm font-medium text-white hover:bg-blue-700 disabled:opacity-50"
          >
            {submitting ? "A criar…" : "Criar remessa e obter cotação"}
          </button>
        </form>
      </div>
    </main>
  );
}
