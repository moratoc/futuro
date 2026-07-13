import { notFound } from "next/navigation";
import { StateBadge } from "@/components/StateBadge";
import { StateTimeline } from "@/components/StateTimeline";
import { RemittanceActions } from "@/components/RemittanceActions";
import { formatMinor, type Remittance } from "@/lib/api";
import { apiFetch } from "@/lib/server";

export const dynamic = "force-dynamic";

async function getJSON<T>(path: string): Promise<T | null> {
  try {
    const res = await apiFetch(path);
    if (!res.ok) return null;
    return res.json();
  } catch {
    return null;
  }
}

export default async function RemittancePage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  const rem = await getJSON<Remittance>(`/v1/remittances/${id}`);
  if (!rem) notFound();

  const [events, customer, beneficiary] = await Promise.all([
    getJSON<{ data: never[] }>(`/v1/admin/remittances/${id}/events`),
    getJSON<{ full_name: string }>(`/v1/customers/${rem.customer_id}`),
    getJSON<{ data: { id: string; name: string; lookup_key_type: string; lookup_key: string }[] }>(
      `/v1/customers/${rem.customer_id}/beneficiaries`
    ),
  ]);

  const ben = beneficiary?.data?.find((b) => b.id === rem.beneficiary_id);

  const fields = [
    { label: "Estado", value: <StateBadge state={rem.state} /> },
    { label: "Remetente", value: customer?.full_name ?? rem.customer_id },
    { label: "Beneficiário", value: ben ? `${ben.name} (${ben.lookup_key})` : rem.beneficiary_id },
    { label: "Criada", value: new Date(rem.created_at).toLocaleString("pt-PT") },
    ...(rem.error_code ? [{ label: "Código de erro", value: rem.error_code }] : []),
  ];

  return (
    <main className="min-h-screen bg-gray-50 p-8">
      <div className="max-w-3xl mx-auto">
        <div className="mb-6">
          <a href="/" className="text-sm text-blue-600 hover:underline">← Voltar</a>
        </div>

        <div className="bg-white rounded-lg border border-gray-200">
          <div className="px-6 py-4 border-b border-gray-100">
            <h1 className="font-semibold text-gray-900">Remessa</h1>
            <p className="text-xs font-mono text-gray-400 mt-1">{rem.id}</p>
          </div>

          <dl className="divide-y divide-gray-100">
            {fields.map(({ label, value }) => (
              <div key={label} className="px-6 py-3 flex items-center justify-between">
                <dt className="text-sm text-gray-500 w-40 shrink-0">{label}</dt>
                <dd className="text-sm text-gray-900 text-right break-all">{value}</dd>
              </div>
            ))}
          </dl>

          {rem.quote && (
            <div className="px-6 py-4 border-t border-gray-100">
              <h2 className="text-sm font-semibold text-gray-700 mb-3">Cotação</h2>
              <dl className="divide-y divide-gray-100 rounded-md border border-gray-100">
                {[
                  { label: "Enviado", value: formatMinor(rem.quote.amount_in_minor, rem.quote.from_currency) },
                  { label: "Recebido", value: formatMinor(rem.quote.amount_out_minor, rem.quote.to_currency) },
                  { label: "Taxa câmbio", value: `1 EUR = ${rem.quote.rate} AOA` },
                  { label: "Comissão", value: formatMinor(rem.quote.fee_minor, rem.quote.fee_currency) },
                ].map(({ label, value }) => (
                  <div key={label} className="px-4 py-2.5 flex justify-between text-sm">
                    <span className="text-gray-500">{label}</span>
                    <span className="text-gray-900 font-medium">{value}</span>
                  </div>
                ))}
              </dl>
            </div>
          )}

          <StateTimeline events={events?.data ?? []} />

          <RemittanceActions
            id={rem.id}
            state={rem.state}
            senderName={customer?.full_name ?? ""}
            beneficiaryName={ben?.name ?? ""}
            lookupKeyType={ben?.lookup_key_type ?? "phone"}
            lookupKey={ben?.lookup_key ?? ""}
          />
        </div>
      </div>
    </main>
  );
}
