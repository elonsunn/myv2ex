import { useEffect, useState, type FormEvent } from 'react';
import { useNavigate } from 'react-router-dom';
import { api } from '../api/client';
import type { Node } from '../api/types';

export default function NewTopicPage() {
  const navigate = useNavigate();
  const [nodes, setNodes] = useState<Node[]>([]);
  const [title, setTitle] = useState('');
  const [content, setContent] = useState('');
  const [nodeId, setNodeId] = useState<number | ''>('');
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    api.listNodes().then((ns) => {
      setNodes(ns);
      if (ns.length > 0) setNodeId(ns[0].id);
    });
  }, []);

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    if (nodeId === '') return;
    setLoading(true);
    setError(null);
    try {
      const topic = await api.createTopic({
        title: title.trim(),
        content,
        node_id: nodeId,
      });
      navigate(`/t/${topic.id}`);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not create topic');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="container single">
      <div className="card" style={{ maxWidth: 680, margin: '0 auto' }}>
        <div className="card-header">New Topic</div>
        <div className="card-body">
          {error && <div className="error">{error}</div>}
          <form onSubmit={submit}>
            <label htmlFor="node">Node</label>
            <select
              id="node"
              value={nodeId}
              onChange={(e) => setNodeId(Number(e.target.value))}
            >
              {nodes.map((n) => (
                <option key={n.id} value={n.id}>
                  {n.title}
                </option>
              ))}
            </select>

            <label htmlFor="title">Title</label>
            <input
              id="title"
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              placeholder="What's on your mind?"
              required
            />

            <label htmlFor="content">Content</label>
            <textarea
              id="content"
              value={content}
              onChange={(e) => setContent(e.target.value)}
              placeholder="Write the details here…"
              style={{ minHeight: 180 }}
            />

            <div style={{ marginTop: 16 }}>
              <button className="btn" disabled={loading}>
                {loading ? 'Publishing…' : 'Publish'}
              </button>
            </div>
          </form>
        </div>
      </div>
    </div>
  );
}
