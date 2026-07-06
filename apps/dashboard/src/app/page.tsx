import { RemittanceTable } from "@/components/RemittanceTable";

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
            <a href="/reconciliation" className="text-sm text-blue-600 hover:underline">
              Reconciliação
            </a>
            <span className="inline-flex items-center gap-1.5 text-xs text-green-700 bg-green-50 px-3 py-1.5 rounded-full">
              <span className="w-1.5 h-1.5 bg-green-500 rounded-full" />
              API online
            </span>
          </div>
        </div>

        <div className="grid grid-cols-3 gap-4 mb-8">
          {[
            { label: "Remessas hoje", value: "—" },
            { label: "Volume EUR", value: "—" },
            { label: "Taxa de sucesso", value: "—" },
          ].map((stat) => (
            <div key={stat.label} className="bg-white rounded-lg border border-gray-200 p-4">
              <p className="text-xs text-gray-500 uppercase tracking-wide">{stat.label}</p>
              <p className="text-2xl font-semibold text-gray-900 mt-1">{stat.value}</p>
            </div>
          ))}
        </div>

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
