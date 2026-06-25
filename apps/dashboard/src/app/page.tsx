export default function Home() {
  return (
    <main className="min-h-screen bg-gray-50 p-8">
      <div className="max-w-4xl mx-auto">
        <h1 className="text-2xl font-bold text-gray-900 mb-2">FUTURO — Dashboard</h1>
        <p className="text-gray-500 mb-8">Plataforma de remessas Portugal → Angola</p>

        <div className="grid grid-cols-3 gap-4 mb-8">
          {[
            { label: "Remessas hoje", value: "—" },
            { label: "Volume EUR", value: "—" },
            { label: "Taxa de sucesso", value: "—" },
          ].map((stat) => (
            <div key={stat.label} className="bg-white rounded-lg border border-gray-200 p-4">
              <p className="text-sm text-gray-500">{stat.label}</p>
              <p className="text-2xl font-semibold text-gray-900 mt-1">{stat.value}</p>
            </div>
          ))}
        </div>

        <div className="bg-white rounded-lg border border-gray-200 p-6">
          <h2 className="font-semibold text-gray-900 mb-4">Remessas recentes</h2>
          <p className="text-sm text-gray-400">
            A aguardar ligação à API (Marco 1). Dados mock disponíveis após{" "}
            <code className="bg-gray-100 px-1 rounded">make dev</code>.
          </p>
        </div>
      </div>
    </main>
  );
}
