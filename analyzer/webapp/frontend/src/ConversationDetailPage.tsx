import { useEffect, useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import { data } from './api';
import type { ConversationDetail } from './api';
import { formatDate } from './components';
import { MessageContentView } from './MessageContentView';

function shortHash(value: string | null | undefined) {
  if (!value) return 'N/A';
  if (value.length <= 16) return value;
  return `${value.slice(0, 8)}`;
}

export default function ConversationDetailPage() {
  const { id } = useParams();
  const [item, setItem] = useState<ConversationDetail | null>(null);
  const [error, setError] = useState('');
  const [rawContent, setRawContent] = useState<string | null>(null);

  useEffect(() => {
    if (!id) return;
    data.conversation(parseInt(id))
      .then(setItem)
      .catch((e) => setError(e.message));
  }, [id]);

  const messages = item?.messages ?? [];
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
              <td>
                <div className="message-content-cell">
                  <MessageContentView data={m.content} onRaw={setRawContent} />
                </div>
              </td>
            </tr>
          ))}
          {messages.length === 0 && (
            <tr><td colSpan={6} className="empty">No messages found</td></tr>
          )}
        </tbody>
      </table>

      {rawContent !== null && (
        <div className="modal-overlay" role="dialog" aria-modal="true" onClick={() => setRawContent(null)}>
          <div className="modal" onClick={(e) => e.stopPropagation()}>
            <div className="modal-header">
              <h4>Raw Content</h4>
              <button className="btn btn-sm" onClick={() => setRawContent(null)}>Close</button>
            </div>
            <div className="modal-body">
              <pre className="json-block pretty-block">{rawContent}</pre>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
