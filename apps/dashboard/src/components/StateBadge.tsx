import type { RemittanceState } from "@/lib/api";

const stateConfig: Record<RemittanceState, { label: string; className: string }> = {
  initiated:        { label: "Iniciada",         className: "bg-gray-100 text-gray-700" },
  quoted:           { label: "Cotada",            className: "bg-blue-100 text-blue-700" },
  collected:        { label: "Recolhida",         className: "bg-yellow-100 text-yellow-700" },
  compliance_check: { label: "Conformidade",      className: "bg-orange-100 text-orange-700" },
  paid:             { label: "Paga",              className: "bg-green-100 text-green-700" },
  reconciled:       { label: "Conciliada",        className: "bg-emerald-100 text-emerald-700" },
  failed:           { label: "Falhada",           className: "bg-red-100 text-red-700" },
  compensated:      { label: "Compensada",        className: "bg-purple-100 text-purple-700" },
};

export function StateBadge({ state }: { state: RemittanceState }) {
  const cfg = stateConfig[state] ?? { label: state, className: "bg-gray-100 text-gray-500" };
  return (
    <span className={`inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium ${cfg.className}`}>
      {cfg.label}
    </span>
  );
}
