import { useState } from 'react';
import { Link } from 'react-router-dom';
import { api } from '../api/client';
import { Pager } from '../components/Pager';
import { TopicList } from '../components/TopicList';
import { useAsync } from '../lib/useAsync';

export default function HomePage() {
  const [page, setPage] = useState(1);
  const topics = useAsync(() => api.listTopics(page), [page]);
  const nodes = useAsync(() => api.listNodes(), []);

  return (
    <div className="container">
      <main>
        <div className="card">
          <div className="card-header">Latest Topics</div>
          {topics.loading && <div className="empty">Loading…</div>}
          {topics.error && <div className="error">{topics.error}</div>}
          {topics.data && <TopicList topics={topics.data.items} />}
        </div>
        {topics.data && (
          <Pager
            page={page}
            hasNext={topics.data.items.length >= topics.data.limit}
            onChange={setPage}
          />
        )}
      </main>

      <aside className="sidebar">
        <div className="card">
          <div className="card-header">Nodes</div>
          {nodes.data?.map((n) => (
            <Link key={n.id} to={`/go/${n.name}`} className="node-link">
              <span>{n.title}</span>
              <span className="muted">{n.topics_count}</span>
            </Link>
          ))}
        </div>
      </aside>
    </div>
  );
}
