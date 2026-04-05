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

export interface ConversationListItem {
  id: number;
  last_message_sent_at: string | null;
}

export interface ConversationMessage {
  sha256: string;
  app: string;
  sent_at: string;
  content: unknown;
  parent_sha256: string | null;
  created_at: string;
}

export interface ConversationDetail {
  id: number;
  messages: ConversationMessage[];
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
    request<ListResult<ConversationListItem>>(`/conversations?${new URLSearchParams(params)}`),
  conversation: (id: number) => request<ConversationDetail>(`/conversations/${id}`),
  apps: () => request<string[]>('/apps'),
  toolNames: () => request<string[]>('/tool-names'),
  stats: () => request<Stats>('/stats'),
};
