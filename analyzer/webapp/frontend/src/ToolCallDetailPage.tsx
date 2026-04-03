import { useEffect, useState } from 'react';
import { useParams, Link } from 'react-router-dom';
import { data } from './api';
import type { ToolCall } from './api';
import { formatDate } from './components';

export default function ToolCallDetailPage() {
  const { id } = useParams();
  const [item, setItem] = useState<ToolCall | null>(null);
  const [error, setError] = useState('');

  useEffect(() => {
    if (!id) return;
    data.toolCall(parseInt(id))
      .then(setItem)
      .catch((e) => setError(e.message));
  }, [id]);

  if (error) return <div className="page"><div className="error-banner">{error}</div></div>;
  if (!item) return <div className="loading">Loading…</div>;

  return (
    <div className="page">
      <Link to="/tool-calls" className="back-link">← Back to Tool Calls</Link>
      <h2>Tool Call #{item.id}</h2>
      <div className="detail-grid">
        <div className="detail-row">
          <span className="detail-label">App</span>
          <span>{item.app}</span>
        </div>
        <div className="detail-row">
          <span className="detail-label">Name</span>
          <span><code>{item.name}</code></span>
        </div>
        {item.description && (
          <div className="detail-row">
            <span className="detail-label">Description</span>
            <span>{item.description}</span>
          </div>
        )}
        <div className="detail-row">
          <span className="detail-label">Called At</span>
          <span>{formatDate(item.called_at)}</span>
        </div>
        <div className="detail-row">
          <span className="detail-label">Created At</span>
          <span>{formatDate(item.created_at)}</span>
        </div>
      </div>
      <h3>Parameters Schema</h3>
      <pre className="json-block">{JSON.stringify(item.params, null, 2)}</pre>
      <h3>Arguments</h3>
      <pre className="json-block">{JSON.stringify(item.args, null, 2)}</pre>
      {item.result && (
        <>
          <h3>Result</h3>
          <pre className="json-block">{item.result}</pre>
        </>
      )}
    </div>
  );
}
