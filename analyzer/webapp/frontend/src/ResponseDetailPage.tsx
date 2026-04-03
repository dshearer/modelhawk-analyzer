import { useEffect, useState } from 'react';
import { useParams, Link } from 'react-router-dom';
import { data } from './api';
import type { Response as ApiResponse } from './api';
import { formatDate } from './components';

export default function ResponseDetailPage() {
  const { id } = useParams();
  const [item, setItem] = useState<ApiResponse | null>(null);
  const [error, setError] = useState('');

  useEffect(() => {
    if (!id) return;
    data.response(parseInt(id))
      .then(setItem)
      .catch((e) => setError(e.message));
  }, [id]);

  if (error) return <div className="page"><div className="error-banner">{error}</div></div>;
  if (!item) return <div className="loading">Loading…</div>;

  return (
    <div className="page">
      <Link to="/responses" className="back-link">← Back to Responses</Link>
      <h2>Response #{item.id}</h2>
      <div className="detail-grid">
        <div className="detail-row">
          <span className="detail-label">App</span>
          <span>{item.app}</span>
        </div>
        <div className="detail-row">
          <span className="detail-label">Sent At</span>
          <span>{formatDate(item.sent_at)}</span>
        </div>
        <div className="detail-row">
          <span className="detail-label">Created At</span>
          <span>{formatDate(item.created_at)}</span>
        </div>
      </div>
      <h3>Context</h3>
      <pre className="json-block">{JSON.stringify(item.context, null, 2)}</pre>
      <h3>Message</h3>
      <pre className="json-block">{JSON.stringify(item.message, null, 2)}</pre>
    </div>
  );
}
