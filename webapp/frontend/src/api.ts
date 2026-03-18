const API_BASE = '/api';

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...options?.headers,
    },
  });
  if (!res.ok) {
    const body = await res.json().catch(() => ({ error: res.statusText }));
    throw new ApiError(res.status, body.error || res.statusText);
  }
  return res.json();
}

export class ApiError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

// Auth
export interface AuthStatus {
  registered: boolean;
  logged_in: boolean;
}

export const auth = {
  status: () => request<AuthStatus>('/auth/status'),
  registerBegin: () => request<PublicKeyCredentialCreationOptionsJSON>('/auth/register/begin', { method: 'POST' }),
  registerFinish: (body: unknown) => request<{ status: string }>('/auth/register/finish', { method: 'POST', body: JSON.stringify(body) }),
  loginBegin: () => request<PublicKeyCredentialRequestOptionsJSON>('/auth/login/begin', { method: 'POST' }),
  loginFinish: (body: unknown) => request<{ status: string }>('/auth/login/finish', { method: 'POST', body: JSON.stringify(body) }),
  logout: () => request<{ status: string }>('/auth/logout', { method: 'POST' }),
};

// Data
export interface ListResult<T> {
  items: T[];
  total: number;
  page: number;
  per_page: number;
  total_pages: number;
}

export interface Response {
  id: number;
  app: string;
  context: unknown;
  message: unknown;
  sent_at: string;
  created_at: string;
}

export interface ToolCall {
  id: number;
  app: string;
  name: string;
  description?: string;
  params: unknown;
  args: unknown;
  result?: string;
  called_at: string;
  created_at: string;
}

export interface Stats {
  response_count: number;
  tool_call_count: number;
  latest_response: string | null;
  latest_tool_call: string | null;
}

export const data = {
  responses: (params?: Record<string, string>) =>
    request<ListResult<Response>>(`/responses?${new URLSearchParams(params)}`),
  response: (id: number) => request<Response>(`/responses/${id}`),
  toolCalls: (params?: Record<string, string>) =>
    request<ListResult<ToolCall>>(`/tool-calls?${new URLSearchParams(params)}`),
  toolCall: (id: number) => request<ToolCall>(`/tool-calls/${id}`),
  apps: () => request<string[]>('/apps'),
  toolNames: () => request<string[]>('/tool-names'),
  stats: () => request<Stats>('/stats'),
};
