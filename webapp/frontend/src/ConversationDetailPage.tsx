import { useEffect, useMemo, useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import { data } from './api';
import type { ConversationDetail } from './api';
import { formatDate, JsonView } from './components';

function sortBySentAt(items: ConversationDetail['messages']) {
  return [...items].sort((a, b) => new Date(a.sent_at).getTime() - new Date(b.sent_at).getTime());
}

function shortHash(value: string | null | undefined) {
  if (!value) return 'N/A';
  if (value.length <= 16) return value;
  return `${value.slice(0, 8)}…${value.slice(-8)}`;
}

export default function ConversationDetailPage() {
  const { id } = useParams();
  const [item, setItem] = useState<ConversationDetail | null>(null);
  const [error, setError] = useState('');

  useEffect(() => {
    if (!id) return;
    data.conversation(parseInt(id))
      .then(setItem)
      .catch((e) => setError(e.message));
  }, [id]);

  const messages = useMemo(() => (item ? sortBySentAt(item.messages) : []), [item]);

  if (error) return <div className="page"><div className="error-banner">{error}</div></div>;
  if (!item) return <div className="loading">Loading…</div>;

  return (
    <div className="page">
      <Link to="/conversations" className="back-link">← Back to Conversations</Link>
      <h2>Conversation #{item.id}</h2>

      <div className="detail-grid">
        <div className="detail-row">
          <span className="detail-label">ID</span>
          <span>{item.id}</span>
        </div>
        <div className="detail-row">
          <span className="detail-label">Messages</span>
          <span>{messages.length}</span>
        </div>
      </div>

      <h3>Messages</h3>
      <table className="data-table">
        <thead>
          <tr>
            <th>#</th>
            <th>App</th>
            <th>Sent At</th>
            <th>SHA</th>
            <th>Parent</th>
            <th>Content</th>
          </tr>
        </thead>
        <tbody>
          {messages.map((m, idx) => (
            <tr key={m.sha256}>
              <td>{idx + 1}</td>
              <td>{m.app}</td>
              <td>{formatDate(m.sent_at)}</td>
              <td className="mono">{shortHash(m.sha256)}</td>
              <td className="mono">{shortHash(m.parent_sha256)}</td>
              <td><JsonView data={m.content} /></td>
            </tr>
          ))}
          {messages.length === 0 && (
            <tr><td colSpan={6} className="empty">No messages found</td></tr>
          )}
        </tbody>
      </table>
    </div>
  );
}
