export interface Restaurant { id: number; name: string; cuisine: string; imageUrl: string; rating: number }
export interface MenuItem { id: number; restaurantId: number; name: string; description: string; priceCents: number; imageUrl: string }
export interface User { id: number; email: string; name: string }
export interface OrderResult { id: number; status: string; totalCents: number; clientSecret: string }

let token: string | null = null;
export const setToken = (t: string | null) => { token = t; };

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const headers: Record<string, string> = { "Content-Type": "application/json" };
  if (token) headers.Authorization = `Bearer ${token}`;
  const res = await fetch(path, { ...init, headers });
  if (!res.ok) {
    const err = new Error((await res.json().catch(() => ({}))).error ?? res.statusText) as Error & { status: number };
    err.status = res.status;
    throw err;
  }
  return res.status === 202 || res.status === 204 ? (undefined as T) : res.json();
}

export const api = {
  restaurants: () => request<Restaurant[]>("/api/restaurants"),
  menu: (id: number) => request<MenuItem[]>(`/api/restaurants/${id}/menu`),
  loginWithGoogle: (credential: string) =>
    request<{ token: string; user: User }>("/api/auth/google", { method: "POST", body: JSON.stringify({ credential }) }),
  me: () => request<User>("/api/me"),
  createOrder: (body: { restaurantId: number; items: { menuItemId: number; quantity: number }[] }) =>
    request<OrderResult>("/api/orders", { method: "POST", body: JSON.stringify(body) }),
  track: (type: string, payload: Record<string, unknown> = {}) =>
    request<void>("/api/events", { method: "POST", body: JSON.stringify({ type, payload }) }).catch(() => {}),
};

export const money = (cents: number) => `$${(cents / 100).toFixed(2)}`;
