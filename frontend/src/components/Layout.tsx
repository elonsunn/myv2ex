import { useEffect, useState, type FormEvent } from 'react';
import { Link, NavLink, Outlet, useNavigate } from 'react-router-dom';
import { api } from '../api/client';
import { useAuth } from '../auth/AuthContext';
import { Avatar } from './Avatar';

export function Layout() {
  const { user, logout } = useAuth();
  const navigate = useNavigate();
  const [q, setQ] = useState('');
  const [unread, setUnread] = useState(0);

  // Poll the unread-notification count while logged in.
  useEffect(() => {
    if (!user) {
      setUnread(0);
      return;
    }
    let active = true;
    const load = () =>
      api
        .unreadCount()
        .then((r) => active && setUnread(r.count))
        .catch(() => {});
    load();
    const id = setInterval(load, 30000);
    return () => {
      active = false;
      clearInterval(id);
    };
  }, [user]);

  const onSearch = (e: FormEvent) => {
    e.preventDefault();
    const term = q.trim();
    if (term) navigate(`/search?q=${encodeURIComponent(term)}`);
  };

  return (
    <>
      <header className="site-header">
        <div className="header-inner">
          <Link to="/" className="logo">
            V2EX
          </Link>
          <form className="header-search" onSubmit={onSearch}>
            <input
              placeholder="Search topics…"
              value={q}
              onChange={(e) => setQ(e.target.value)}
            />
          </form>
          <nav className="header-nav">
            <NavLink to="/">Home</NavLink>
            {user ? (
              <>
                <NavLink to="/new">New</NavLink>
                <NavLink to="/favorites">Favorites</NavLink>
                <NavLink to="/notifications">
                  Inbox
                  {unread > 0 && <span className="badge">{unread}</span>}
                </NavLink>
                <Link to={`/u/${user.username}`} title={user.username}>
                  <Avatar name={user.username} src={user.avatar_url || undefined} size="sm" />
                </Link>
                <a onClick={logout} style={{ cursor: 'pointer' }}>
                  Logout
                </a>
              </>
            ) : (
              <>
                <NavLink to="/login">Sign in</NavLink>
                <NavLink to="/register">Sign up</NavLink>
              </>
            )}
          </nav>
        </div>
      </header>
      <Outlet />
    </>
  );
}
