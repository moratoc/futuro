interface Event {
  id: string;
  from_state: string;
  to_state: string;
  actor: string;
  created_at: string;
}

const stateLabels: Record<string, string> = {
  initiated: "Iniciada",
  quoted: "Cotada",
  collected: "Recolhida",
  compliance_check: "Conformidade",
  paid: "Paga",
  reconciled: "Conciliada",
  failed: "Falhada",
  compensated: "Compensada",
};

export function StateTimeline({ events }: { events: Event[] }) {
  if (!events.length) return null;

  return (
    <div className="px-6 py-4 border-t border-gray-100">
      <h2 className="text-sm font-semibold text-gray-700 mb-4">Percurso da remessa</h2>
      <ol className="relative border-l border-gray-200 ml-2 space-y-4">
        {events.map((e) => {
          const failed = e.to_state === "failed";
          const compensated = e.to_state === "compensated";
          return (
            <li key={e.id} className="ml-4">
              <span
                className={`absolute -left-1.5 mt-1.5 h-3 w-3 rounded-full border-2 border-white ${
                  failed ? "bg-red-500" : compensated ? "bg-purple-500" : "bg-green-500"
                }`}
              />
              <p className="text-sm text-gray-900">
                {stateLabels[e.from_state] ?? e.from_state} → <strong>{stateLabels[e.to_state] ?? e.to_state}</strong>
              </p>
              <p className="text-xs text-gray-400">
                {new Date(e.created_at).toLocaleString("pt-PT")} · {e.actor}
              </p>
            </li>
          );
        })}
      </ol>
    </div>
  );
}
