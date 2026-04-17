import { useAuthStore } from '@/entities/user/model/store';

const BASE_URL = import.meta.env.VITE_API_URL ?? '/api';

type ApiErrorPayload = {
  error?: {
    code?: string;
    message?: string;
  };
  message?: string;
};

async function request<T>(
  method: string,
  path: string,
  body?: unknown,
  retry = true
): Promise<T> {
  const options: RequestInit = {
    method,
    credentials: 'include',
    headers: {
      'Content-Type': 'application/json',
    },
  };

  const { token, user, setToken, logout } = useAuthStore.getState();
  if (token) {
    (options.headers as Record<string, string>).Authorization = `Bearer ${token}`;
  }
  if (user?.id) {
    (options.headers as Record<string, string>)['X-User-ID'] = user.id;
  }

  if (body) {
    options.body = JSON.stringify(body);
  }

  const response = await fetch(BASE_URL + path, options);

  if (response.status === 401 && retry && path !== '/auth/login' && path !== '/auth/refresh' && path !== '/auth/register') {
    const refreshResponse = await fetch(BASE_URL + '/auth/refresh', {
      method: 'POST',
      credentials: 'include',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({}),
    });

    if (refreshResponse.ok) {
      const refreshed = (await refreshResponse.json()) as { token?: string; access_token?: string };
      const nextToken = refreshed.access_token ?? refreshed.token;
      if (nextToken) {
        setToken(nextToken);
        return request<T>(method, path, body, false);
      }
    }

    logout();
  }

  if (!response.ok) {
    const errorText = await response.text();
    let message = errorText || `HTTP ${response.status}`;

    try {
      const parsed = JSON.parse(errorText) as ApiErrorPayload;
      message = parsed.error?.message || parsed.message || message;
    } catch {
      message = errorText || `HTTP ${response.status}`;
    }

    throw new Error(message);
  }

  if (response.status === 204) {
    return undefined as T;
  }

  return response.json();
}

export const api = {
  get: <T>(path: string) => request<T>('GET', path),
  post: <T>(path: string, body?: unknown) => request<T>('POST', path, body),
  put: <T>(path: string, body?: unknown) => request<T>('PUT', path, body),
  patch: <T>(path: string, body?: unknown) => request<T>('PATCH', path, body),
  delete: <T>(path: string) => request<T>('DELETE', path),
};
