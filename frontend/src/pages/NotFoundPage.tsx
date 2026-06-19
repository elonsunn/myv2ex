import { Link } from 'react-router-dom';

export default function NotFoundPage() {
  return (
    <div className="container single">
      <div className="card">
        <div className="card-body center">
          <h1>404</h1>
          <p className="muted">This page doesn't exist.</p>
          <Link to="/" className="btn">
            Go home
          </Link>
        </div>
      </div>
    </div>
  );
}
