import { useEffect, useState, type FormEvent } from 'react';
import { Link, useParams } from 'react-router-dom';
import { api } from '../api/client';
import { useAuth } from '../auth/AuthContext';
import { Avatar } from '../components/Avatar';
import { TopicList } from '../components/TopicList';
import { timeAgo } from '../lib/format';
import { useAsync } from '../lib/useAsync';

export default function ProfilePage() {
  const { username = '' } = useParams();
  const { user, setUser } = useAuth();
  const isMe = user?.username === username;

  const profile = useAsync(() => api.getUser(username), [username]);
  const topics = useAsync(() => api.listUserTopics(username), [username]);

  // Local edit form state (only used when viewing your own profile).
  const [editing, setEditing] = useState(false);
  const [bio, setBio] = useState('');
  const [website, setWebsite] = useState('');
  const [avatarUrl, setAvatarUrl] = useState('');
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (user && isMe) {
      setBio(user.bio);
      setWebsite(user.website);
      setAvatarUrl(user.avatar_url);
    }
  }, [user, isMe]);

  const save = async (e: FormEvent) => {
    e.preventDefault();
    setSaving(true);
    try {
      const updated = await api.updateProfile({
        bio,
        website,
        avatar_url: avatarUrl,
      });
      setUser(updated);
      setEditing(false);
    } finally {
      setSaving(false);
    }
  };

  if (profile.loading) {
    return (
      <div className="container single">
        <div className="empty">Loading…</div>
      </div>
    );
  }
  if (profile.error || !profile.data) {
    return (
      <div className="container single">
        <div className="error">{profile.error ?? 'User not found'}</div>
      </div>
    );
  }
  const p = profile.data;

  return (
    <div className="container single">
      <div className="card">
        <div className="card-body">
          <div className="row" style={{ alignItems: 'flex-start' }}>
            <Avatar name={p.username} src={p.avatar_url || undefined} size="lg" />
            <div className="stack">
              <h1 style={{ margin: 0 }}>{p.username}</h1>
              {p.bio && <div>{p.bio}</div>}
              {p.website && (
                <a href={p.website} target="_blank" rel="noreferrer">
                  {p.website}
                </a>
              )}
              <span className="muted">Joined {timeAgo(p.created_at)}</span>
            </div>
            {isMe && (
              <>
                <span className="spacer" />
                <div className="stack">
                  <button className="btn secondary" onClick={() => setEditing((v) => !v)}>
                    {editing ? 'Cancel' : 'Edit profile'}
                  </button>
                  <Link to="/favorites" className="btn secondary">
                    My favorites
                  </Link>
                </div>
              </>
            )}
          </div>

          {isMe && editing && (
            <form onSubmit={save} style={{ marginTop: 16 }}>
              <label htmlFor="bio">Bio</label>
              <input id="bio" value={bio} onChange={(e) => setBio(e.target.value)} />
              <label htmlFor="website">Website</label>
              <input
                id="website"
                value={website}
                onChange={(e) => setWebsite(e.target.value)}
                placeholder="https://"
              />
              <label htmlFor="avatar">Avatar URL</label>
              <input
                id="avatar"
                value={avatarUrl}
                onChange={(e) => setAvatarUrl(e.target.value)}
                placeholder="https://…/avatar.png"
              />
              <div style={{ marginTop: 12 }}>
                <button className="btn" disabled={saving}>
                  {saving ? 'Saving…' : 'Save'}
                </button>
              </div>
            </form>
          )}
        </div>
      </div>

      <div className="card">
        <div className="card-header">Topics by {p.username}</div>
        {topics.loading && <div className="empty">Loading…</div>}
        {topics.data && <TopicList topics={topics.data.items} />}
      </div>
    </div>
  );
}
