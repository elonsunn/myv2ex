import { useEffect, useState, type FormEvent } from 'react';
import { Link, useParams } from 'react-router-dom';
import { api } from '../api/client';
import type { Reply } from '../api/types';
import { useAuth } from '../auth/AuthContext';
import { Avatar } from '../components/Avatar';
import { timeAgo } from '../lib/format';
import { useAsync } from '../lib/useAsync';

export default function TopicPage() {
  const { id = '' } = useParams();
  const topicId = Number(id);
  const { user } = useAuth();

  const topicState = useAsync(() => api.getTopic(topicId), [topicId]);
  const repliesState = useAsync(() => api.listReplies(topicId), [topicId]);

  // Keep an editable copy of the replies so we can append after posting.
  const [replies, setReplies] = useState<Reply[]>([]);
  useEffect(() => {
    if (repliesState.data) setReplies(repliesState.data.items);
  }, [repliesState.data]);

  const [favorited, setFavorited] = useState(false);
  useEffect(() => {
    if (topicState.data) setFavorited(topicState.data.favorited);
  }, [topicState.data]);

  const [content, setContent] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const toggleFavorite = async () => {
    try {
      if (favorited) {
        await api.unfavorite(topicId);
        setFavorited(false);
      } else {
        await api.favorite(topicId);
        setFavorited(true);
      }
    } catch {
      // Ignore favorite errors for now.
    }
  };

  const submitReply = async (e: FormEvent) => {
    e.preventDefault();
    if (!content.trim()) return;
    setSubmitting(true);
    setError(null);
    try {
      const reply = await api.createReply(topicId, content.trim());
      setReplies((prev) => [...prev, reply]);
      setContent('');
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not post reply');
    } finally {
      setSubmitting(false);
    }
  };

  if (topicState.loading) {
    return (
      <div className="container single">
        <div className="empty">Loading…</div>
      </div>
    );
  }
  if (topicState.error || !topicState.data) {
    return (
      <div className="container single">
        <div className="error">{topicState.error ?? 'Topic not found'}</div>
      </div>
    );
  }
  const topic = topicState.data;

  return (
    <div className="container single">
      <div className="card">
        <div className="card-body topic-header">
          <div className="row">
            <Link to={`/go/${topic.node.name}`} className="node-tag">
              {topic.node.title}
            </Link>
            {user && (
              <>
                <span className="spacer" />
                <button className="btn secondary" onClick={toggleFavorite}>
                  {favorited ? '★ Favorited' : '☆ Favorite'}
                </button>
              </>
            )}
          </div>
          <h1>{topic.title}</h1>
          <div className="row">
            <Avatar
              name={topic.author.username}
              src={topic.author.avatar_url || undefined}
              size="sm"
            />
            <Link to={`/u/${topic.author.username}`}>{topic.author.username}</Link>
            <span className="muted">· {timeAgo(topic.created_at)}</span>
          </div>
          {topic.content && <div className="topic-content">{topic.content}</div>}
        </div>
      </div>

      <div className="card">
        <div className="card-header">{replies.length} Replies</div>
        {replies.length === 0 ? (
          <div className="empty">No replies yet. Be the first!</div>
        ) : (
          replies.map((r, i) => (
            <div className="reply-item" key={r.id}>
              <Avatar name={r.author.username} src={r.author.avatar_url || undefined} />
              <div className="reply-body">
                <div className="topic-meta">
                  <Link to={`/u/${r.author.username}`}>{r.author.username}</Link>
                  {' · '}
                  {timeAgo(r.created_at)}
                  {' · '}#{i + 1}
                </div>
                <div className="reply-content">{r.content}</div>
              </div>
            </div>
          ))
        )}
      </div>

      {user ? (
        <div className="card">
          <div className="card-header">Add a reply</div>
          <div className="card-body">
            {error && <div className="error">{error}</div>}
            <form onSubmit={submitReply}>
              <textarea
                value={content}
                onChange={(e) => setContent(e.target.value)}
                placeholder="Write your reply…"
              />
              <div style={{ marginTop: 10 }}>
                <button className="btn" disabled={submitting}>
                  {submitting ? 'Posting…' : 'Reply'}
                </button>
              </div>
            </form>
          </div>
        </div>
      ) : (
        <div className="card">
          <div className="card-body center muted">
            <Link to="/login">Sign in</Link> to reply.
          </div>
        </div>
      )}
    </div>
  );
}
