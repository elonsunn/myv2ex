import { useState } from 'react';
import { useParams } from 'react-router-dom';
import { api } from '../api/client';
import { Pager } from '../components/Pager';
import { TopicList } from '../components/TopicList';
import { useAsync } from '../lib/useAsync';

export default function NodePage() {
  const { name = '' } = useParams();
  const [page, setPage] = useState(1);
  const node = useAsync(() => api.getNode(name), [name]);
  const topics = useAsync(() => api.listNodeTopics(name, page), [name, page]);

  return (
    <div className="container single">
      <div className="card">
        <div className="card-header">
          {node.data ? node.data.title : name}
          {node.data && <span className="muted">· {node.data.topics_count} topics</span>}
        </div>
        {node.data?.description && (
          <div className="card-body muted">{node.data.description}</div>
        )}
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
    </div>
  );
}
