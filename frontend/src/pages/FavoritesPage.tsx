import { useState } from 'react';
import { api } from '../api/client';
import { Pager } from '../components/Pager';
import { TopicList } from '../components/TopicList';
import { useAsync } from '../lib/useAsync';

export default function FavoritesPage() {
  const [page, setPage] = useState(1);
  const favorites = useAsync(() => api.listFavorites(page), [page]);

  return (
    <div className="container single">
      <div className="card">
        <div className="card-header">My Favorites</div>
        {favorites.loading && <div className="empty">Loading…</div>}
        {favorites.error && <div className="error">{favorites.error}</div>}
        {favorites.data && <TopicList topics={favorites.data.items} />}
      </div>
      {favorites.data && (
        <Pager
          page={page}
          hasNext={favorites.data.items.length >= favorites.data.limit}
          onChange={setPage}
        />
      )}
    </div>
  );
}
