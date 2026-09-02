// Thin fetch wrapper around the courier backend API. The backend returns bare
// JSON DTOs on success and a {service, code, message, error} error body on
// failure (vita error middleware), which is normalized into a thrown Error.
//
// Requests go directly to the backend (vserver enables CORS with origins "*");
// NEXT_PUBLIC_API_BASE_URL can point at any environment, and defaults to local
// development.
const API_BASE =
  process.env.NEXT_PUBLIC_API_BASE_URL ?? "http://localhost:8090";

// Admin calls are small JSON round-trips; 15s covers slow links without
// hanging the UI on a dead backend.
const REQUEST_TIMEOUT_MS = 15_000;

export async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    ...init,
    signal: AbortSignal.timeout(REQUEST_TIMEOUT_MS),
    headers: { "Content-Type": "application/json", ...(init?.headers ?? {}) },
  });
  if (!res.ok) {
    let message = `${res.status}: ${res.statusText}`;
    try {
      const body = (await res.json()) as {
        message?: string;
        error?: string;
      };
      message = body.message || body.error || message;
    } catch {
      // keep the status-line message
    }
    throw new Error(message);
  }
  if (res.status === 204) return undefined as T;
  return (await res.json()) as T;
}

/** Wraps a body in the backend's {"body": {...}} request envelope. */
export function envelope(body: unknown): string {
  return JSON.stringify({ body });
}
