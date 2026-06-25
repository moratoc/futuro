// URL da API — configurar via variável de ambiente no build
const BASE_URL = process.env.EXPO_PUBLIC_API_URL ?? "http://localhost:8080";

export async function apiRequest<T>(
  path: string,
  options?: RequestInit & { apiKey: string }
): Promise<T> {
  const { apiKey, ...init } = options ?? { apiKey: "" };
  const res = await fetch(`${BASE_URL}${path}`, {
    ...init,
    headers: {
      "Content-Type": "application/json",
      "X-Api-Key": apiKey,
      ...init?.headers,
    },
  });

  if (!res.ok) {
    const body = await res.text();
    throw new Error(`Erro ${res.status}: ${body}`);
  }

  return res.json() as Promise<T>;
}
