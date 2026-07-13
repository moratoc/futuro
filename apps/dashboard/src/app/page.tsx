import { RemittanceTable } from "@/components/RemittanceTable";
import { MetricsCards, DemoResetButton } from "@/components/MetricsCards";

export default function Home() {
  return (
    <main className="min-h-screen bg-gray-50 p-8">
      <div className="max-w-5xl mx-auto">
        <div className="flex items-center justify-between mb-8">
          <div>
            <h1 className="text-2xl font-bold text-gray-900">FUTURO — Dashboard</h1>
            <p className="text-sm text-gray-500 mt-1">Plataforma de remessas Portugal → Angola</p>
          </div>
          <div className="flex items-center gap-3">
            <DemoResetButton />
            <a href="/reconciliation" className="text-sm text-blue-600 hover:underline">
              Reconciliação
            </a>
            <a
              href="/remittances/new"
              className="rounded-md bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700"
            >
              + Nova remessa
            </a>
          </div>
        </div>

        <MetricsCards />

        <div className="bg-white rounded-lg border border-gray-200">
          <div className="px-6 py-4 border-b border-gray-100 flex items-center justify-between">
            <h2 className="font-semibold text-gray-900">Remessas recentes</h2>
            <span className="text-xs text-gray-400">Atualização automática a cada 5 s</span>
          </div>
          <div className="p-6">
            <RemittanceTable />
          </div>
        </div>
      </div>
    </main>
  );
}
