import { Link } from 'react-router-dom';
import type { TopicListItem } from '../api/types';
import { timeAgo } from '../lib/format';
import { Avatar } from './Avatar';

// Renders a list of topics in the compact "feed" style used across the site.
export function TopicList({ topics }: { topics: TopicListItem[] }) {
  if (topics.length === 0) {
    return <div className="empty">No topics here yet.</div>;
  }
  return (
    <div>
      {topics.map((t) => (
        <div className="topic-row" key={t.id}>
          <Avatar name={t.author.username} src={t.author.avatar_url || undefined} />
          <div className="topic-main">
            <Link className="topic-title" to={`/t/${t.id}`}>
              {t.title}
            </Link>
            <div className="topic-meta">
              <Link to={`/go/${t.node.name}`} className="node-tag">
                {t.node.title}
              </Link>
              {' · '}
              <Link to={`/u/${t.author.username}`}>{t.author.username}</Link>
              {' · '}
              {timeAgo(t.last_replied_at ?? t.created_at)}
            </div>
          </div>
          {t.replies_count > 0 && <span className="reply-count">{t.replies_count}</span>}
        </div>
      ))}
    </div>
  );
}
