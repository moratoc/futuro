// Helpers server-side: base URL e key lidas em runtime (nunca no browser).
export const apiUrl = () => process.env.API_URL ?? "http://localhost:8080";
export const apiKey = () => process.env.API_KEY ?? "dev-api-key-change-in-production";

export async function apiFetch(path: string, init?: RequestInit): Promise<Response> {
  return fetch(`${apiUrl()}${path}`, {
    ...init,
    headers: {
      "Content-Type": "application/json",
      "X-Api-Key": apiKey(),
      ...init?.headers,
    },
    signal: AbortSignal.timeout(15000),
    cache: "no-store",
  });
}
