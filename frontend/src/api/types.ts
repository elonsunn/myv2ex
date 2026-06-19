// Types that mirror the JSON the Go backend returns.
// Keeping them in one place gives us end-to-end type safety in the UI.

export interface Author {
  id: number;
  username: string;
  avatar_url: string;
}

export interface Me {
  id: number;
  username: string;
  email: string;
  avatar_url: string;
  bio: string;
  website: string;
  created_at: string;
}

export interface User {
  id: number;
  username: string;
  avatar_url: string;
  bio: string;
  website: string;
  created_at: string;
}

export interface NodeRef {
  id: number;
  name: string;
  title: string;
}

export interface Node {
  id: number;
  name: string;
  title: string;
  description: string;
  topics_count: number;
}

export interface TopicListItem {
  id: number;
  title: string;
  replies_count: number;
  last_replied_at: string | null;
  created_at: string;
  author: Author;
  node: NodeRef;
}

export interface TopicDetail {
  id: number;
  title: string;
  content: string;
  replies_count: number;
  last_replied_at: string | null;
  created_at: string;
  author: Author;
  node: NodeRef;
  favorited: boolean;
}

export interface Reply {
  id: number;
  content: string;
  created_at: string;
  author: Author;
}

export interface Notification {
  id: number;
  type: string;
  is_read: boolean;
  created_at: string;
  actor: Author;
  topic_id: number | null;
  topic_title: string;
}

export interface AuthResponse {
  token: string;
  user: Me;
}

// Generic paginated list wrapper.
export interface ListResponse<T> {
  items: T[];
  page: number;
  limit: number;
}
