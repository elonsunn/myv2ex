import type {
  AuthResponse,
  ListResponse,
  Me,
  Node,
  Notification,
  Reply,
  TopicDetail,
  TopicListItem,
  User,
} from './types';

// Base URL of the Go API. Override with VITE_API_URL in a .env file.
const BASE = import.meta.env.VITE_API_URL ?? 'http://localhost:8080/api';

// We keep the JWT in memory and mirror it to localStorage so a page refresh
// keeps the user logged in.
let authToken: string | null = localStorage.getItem('token');

export function setToken(token: string | null) {
  authToken = token;
  if (token) {
    localStorage.setItem('token', token);
  } else {
    localStorage.removeItem('token');
  }
}

export function getToken(): string | null {
  return authToken;
}

// ApiError carries the HTTP status so components can react (e.g. 401 -> login).
export class ApiError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
    this.name = 'ApiError';
  }
}

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const headers = new Headers(options.headers);
  if (options.body && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json');
  }
  if (authToken) {
    headers.set('Authorization', `Bearer ${authToken}`);
  }

  const res = await fetch(`${BASE}${path}`, { ...options, headers });

  if (res.status === 204) {
    return undefined as T;
  }

  const text = await res.text();
  const data = text ? JSON.parse(text) : null;

  if (!res.ok) {
    const message = (data && data.error) || res.statusText;
    throw new ApiError(res.status, message);
  }
  return data as T;
}

function qs(params: Record<string, string | number | undefined>): string {
  const sp = new URLSearchParams();
  for (const [k, v] of Object.entries(params)) {
    if (v !== undefined && v !== '') sp.set(k, String(v));
  }
  const s = sp.toString();
  return s ? `?${s}` : '';
}

// Typed wrappers around each backend endpoint.
export const api = {
  // ---- Auth ----
  register: (body: { username: string; email: string; password: string }) =>
    request<AuthResponse>('/auth/register', { method: 'POST', body: JSON.stringify(body) }),
  login: (body: { email: string; password: string }) =>
    request<AuthResponse>('/auth/login', { method: 'POST', body: JSON.stringify(body) }),
  me: () => request<Me>('/me'),
  updateProfile: (body: { bio: string; website: string; avatar_url: string }) =>
    request<Me>('/me', { method: 'PUT', body: JSON.stringify(body) }),

  // ---- Nodes ----
  listNodes: () => request<Node[]>('/nodes'),
  getNode: (name: string) => request<Node>(`/nodes/${name}`),
  listNodeTopics: (name: string, page = 1) =>
    request<ListResponse<TopicListItem>>(`/nodes/${name}/topics${qs({ page })}`),

  // ---- Topics ----
  listTopics: (page = 1) =>
    request<ListResponse<TopicListItem>>(`/topics${qs({ page })}`),
  getTopic: (id: number) => request<TopicDetail>(`/topics/${id}`),
  createTopic: (body: { title: string; content: string; node_id: number }) =>
    request<TopicDetail>('/topics', { method: 'POST', body: JSON.stringify(body) }),

  // ---- Replies ----
  listReplies: (topicId: number, page = 1) =>
    request<ListResponse<Reply>>(`/topics/${topicId}/replies${qs({ page })}`),
  createReply: (topicId: number, content: string) =>
    request<Reply>(`/topics/${topicId}/replies`, {
      method: 'POST',
      body: JSON.stringify({ content }),
    }),

  // ---- Favorites ----
  favorite: (topicId: number) =>
    request<void>(`/topics/${topicId}/favorite`, { method: 'PUT' }),
  unfavorite: (topicId: number) =>
    request<void>(`/topics/${topicId}/favorite`, { method: 'DELETE' }),
  listFavorites: (page = 1) =>
    request<ListResponse<TopicListItem>>(`/me/favorites${qs({ page })}`),

  // ---- Notifications ----
  listNotifications: (page = 1) =>
    request<ListResponse<Notification>>(`/me/notifications${qs({ page })}`),
  unreadCount: () => request<{ count: number }>('/me/notifications/unread-count'),
  markRead: (id: number) =>
    request<void>(`/me/notifications/${id}/read`, { method: 'POST' }),
  markAllRead: () => request<void>('/me/notifications/read-all', { method: 'POST' }),

  // ---- Users ----
  getUser: (username: string) => request<User>(`/users/${username}`),
  listUserTopics: (username: string, page = 1) =>
    request<ListResponse<TopicListItem>>(`/users/${username}/topics${qs({ page })}`),

  // ---- Search ----
  search: (q: string, page = 1) =>
    request<ListResponse<TopicListItem>>(`/search${qs({ q, page })}`),
};
