import { useSearchParams } from 'react-router-dom';
import { api } from '../api/client';
import { TopicList } from '../components/TopicList';
import { useAsync } from '../lib/useAsync';

export default function SearchPage() {
  const [params] = useSearchParams();
  const q = params.get('q') ?? '';
  const results = useAsync(() => api.search(q), [q]);

  return (
    <div className="container single">
      <div className="card">
        <div className="card-header">Search results for “{q}”</div>
        {results.loading && <div className="empty">Searching…</div>}
        {results.error && <div className="error">{results.error}</div>}
        {results.data && <TopicList topics={results.data.items} />}
      </div>
    </div>
  );
}
