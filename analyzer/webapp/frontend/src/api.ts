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
  if (res.status === 204) return undefined as T;
  return res.json();
}

export class ApiError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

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
  description: string | null;
  params: unknown;
  args: unknown;
  result: string | null;
  called_at: string;
  created_at: string;
}

export interface AppHistoryListItem {
  app: string | null;
  last_message_sent_at: string | null;
}

export interface AppMessage {
  id: number;
  app: string;
  content: unknown;
  content_sha256: string;
  parent_id: number | null;
  created_at: string;
}

export interface ConversationSession {
  app: string;
  first_msg_time: string;
  last_msg_time: string;
  messages: AppMessage[];
}

export interface ConversationDetail {
  app: string;
  sessions: ConversationSession[];
}

export interface PolicyRule {
  description: string;
}

export interface PolicyContent {
  message_rules: PolicyRule[];
  conversation_rules: PolicyRule[];
}

export interface Policy {
  id: number;
  name: string;
  content: PolicyContent;
  created_at: string;
  updated_at: string;
}

export interface Violation {
  id: number;
  type: 'message' | 'conversation';
  frozen_policy_id: number;
  policy_name: string;
  rule_index: number;
  description: string;
  message_id?: number;
  message_app?: string;
  message_sent_at?: string;
  message_content?: string;
  conversation_app?: string;
  conversation_updated_at?: string;
  created_at: string;
  updated_at: string;
}

export interface Stats {
  response_count: number;
  tool_call_count: number;
  conversation_count: number;
  latest_response: string | null;
  latest_tool_call: string | null;
  latest_conversation: string | null;
}

export const data = {
  responses: (params?: Record<string, string>) =>
    request<ListResult<Response>>(`/responses?${new URLSearchParams(params)}`),
  response: (id: number) => request<Response>(`/responses/${id}`),
  toolCalls: (params?: Record<string, string>) =>
    request<ListResult<ToolCall>>(`/tool-calls?${new URLSearchParams(params)}`),
  toolCall: (id: number) => request<ToolCall>(`/tool-calls/${id}`),
  conversations: (params?: Record<string, string>) =>
    request<ListResult<AppHistoryListItem>>(`/conversations?${new URLSearchParams(params)}`),
  conversation: (app: string) => request<ConversationDetail>(`/conversations/${encodeURIComponent(app)}`),
  apps: () => request<string[]>('/apps'),
  toolNames: () => request<string[]>('/tool-names'),
  stats: () => request<Stats>('/stats'),
  policies: (params?: Record<string, string>) =>
    request<ListResult<Policy>>(`/policies?${new URLSearchParams(params)}`),
  policy: (id: number) => request<Policy>(`/policies/${id}`),
  createPolicy: (body: { name: string; content: PolicyContent }) =>
    request<Policy>('/policies', { method: 'POST', body: JSON.stringify(body) }),
  updatePolicy: (id: number, body: { name: string; content: PolicyContent }) =>
    request<Policy>(`/policies/${id}`, { method: 'PUT', body: JSON.stringify(body) }),
  deletePolicy: (id: number) =>
    request<void>(`/policies/${id}`, { method: 'DELETE' }),
  backfillPolicy: (id: number) =>
    request<void>(`/policies/${id}/backfill`, { method: 'POST' }),
  violations: (params?: Record<string, string> | URLSearchParams) => {
    const query = params
      ? (params instanceof URLSearchParams ? params.toString() : new URLSearchParams(params).toString())
      : '';
    return request<ListResult<Violation>>(`/violations?${query}`);
  },
  deleteViolations: (violations: { id: number; type: string }[]) =>
    request<void>('/violations', { method: 'DELETE', body: JSON.stringify({ violations }) }),
  violationPolicyNames: () => request<string[]>('/violation-policy-names'),
};
