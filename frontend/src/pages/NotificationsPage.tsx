import { useState } from 'react';
import { Link } from 'react-router-dom';
import { api } from '../api/client';
import { Avatar } from '../components/Avatar';
import { timeAgo } from '../lib/format';
import { useAsync } from '../lib/useAsync';

export default function NotificationsPage() {
  const [refreshKey, setRefreshKey] = useState(0);
  const state = useAsync(() => api.listNotifications(), [refreshKey]);

  const markAll = async () => {
    await api.markAllRead();
    setRefreshKey((k) => k + 1);
  };

  return (
    <div className="container single">
      <div className="card">
        <div className="card-header">
          Notifications
          <span className="spacer" />
          <button className="btn secondary" onClick={markAll}>
            Mark all read
          </button>
        </div>
        {state.loading && <div className="empty">Loading…</div>}
        {state.error && <div className="error">{state.error}</div>}
        {state.data && state.data.items.length === 0 && (
          <div className="empty">No notifications yet.</div>
        )}
        {state.data?.items.map((n) => (
          <div className={`reply-item${n.is_read ? '' : ' unread'}`} key={n.id}>
            <Avatar name={n.actor.username} src={n.actor.avatar_url || undefined} />
            <div className="reply-body">
              <div>
                <Link to={`/u/${n.actor.username}`}>{n.actor.username}</Link>{' '}
                replied to your topic{' '}
                {n.topic_id ? (
                  <Link to={`/t/${n.topic_id}`}>{n.topic_title}</Link>
                ) : (
                  <span className="muted">(deleted)</span>
                )}
              </div>
              <div className="topic-meta">{timeAgo(n.created_at)}</div>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}
