export interface CreatedLink {
  url: string;
  short: string;
  short_url: string;
  expires_at: string;
  rate_limit: number;
  rate_limit_reset: number;
}

export interface LinkStats {
  short: string;
  clicks: number;
  expires_at: string;
}

export class ApiError extends Error {
  constructor(
    readonly status: number,
    message: string,
  ) {
    super(message);
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  let response: Response;
  try {
    response = await fetch(path, init);
  } catch {
    throw new ApiError(0, "Can't reach the server. Check your connection and try again.");
  }

  const body = await response.json().catch(() => null);
  if (!response.ok || body === null) {
    throw new ApiError(response.status, errorMessage(response.status, body));
  }
  return body as T;
}

function errorMessage(status: number, body: { error?: string; rate_limit_reset?: number } | null): string {
  if (status === 429 && body?.rate_limit_reset) {
    const minutes = body.rate_limit_reset;
    return `You've used all your links for now. Try again in ${minutes} ${minutes === 1 ? "minute" : "minutes"}.`;
  }
  const message = body?.error ?? "something went wrong, try again later";
  return `${message.charAt(0).toUpperCase()}${message.slice(1)}.`;
}

export function createLink(input: { url: string; short: string; expiry: number }): Promise<CreatedLink> {
  return request("/api/v1", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  });
}

export function getStats(short: string): Promise<LinkStats> {
  return request(`/api/v1/${encodeURIComponent(short)}`);
}
