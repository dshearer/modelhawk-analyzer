import { useEffect, useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import { data } from './api';
import type { AppHistoryDetail } from './api';
import { formatDate } from './components';
import { MessageContentView } from './MessageContentView';

function getSentAtFromContent(content: unknown): string | null {
  if (!content || typeof content !== 'object') return null;
  const timestamp = (content as { timestamp?: unknown }).timestamp;
  if (typeof timestamp !== 'string' || timestamp.length === 0) return null;

  const parsed = new Date(timestamp);
  if (Number.isNaN(parsed.getTime())) return null;
  return timestamp;
}

export default function ConversationDetailPage() {
  const { app } = useParams();
  const [item, setItem] = useState<AppHistoryDetail | null>(null);
  const [error, setError] = useState('');
  const [rawContent, setRawContent] = useState<string | null>(null);

  useEffect(() => {
    if (!app) return;
    setError('');
    setItem(null);
    data.appHistory(app)
      .then(setItem)
      .catch((e) => setError(e.message));
  }, [app]);

  const messages = [...(item?.messages ?? [])].sort((a, b) => {
    const aSentAt = getSentAtFromContent(a.content);
    const bSentAt = getSentAtFromContent(b.content);

    if (aSentAt && bSentAt) {
      return new Date(bSentAt).getTime() - new Date(aSentAt).getTime();
    }
    if (aSentAt) return -1;
    if (bSentAt) return 1;

    return new Date(b.created_at).getTime() - new Date(a.created_at).getTime();
  });
  if (error) return <div className="page"><div className="error-banner">{error}</div></div>;
  if (!item) return <div className="loading">Loading…</div>;

  return (
    <div className="page">
      <Link to="/conversations" className="back-link">← Back to Conversations</Link>
      <h2>Conversation: {item.app}</h2>

      <div className="detail-grid">
        <div className="detail-row">
          <span className="detail-label">App</span>
          <span>{item.app}</span>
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
            <th>ID</th>
            <th>App</th>
            <th>Sent At</th>
            <th>Parent ID</th>
            <th>Content</th>
          </tr>
        </thead>
        <tbody>
          {messages.map((m) => {
            const sentAt = getSentAtFromContent(m.content);

            return (
              <tr key={m.id}>
                <td>{m.id}</td>
                <td>{m.app}</td>
                <td>{sentAt ? formatDate(sentAt) : 'N/A'}</td>
                <td>{m.parent_id ?? '—'}</td>
                <td>
                  <div className="message-content-cell">
                    <MessageContentView data={m.content} onRaw={setRawContent} />
                  </div>
                </td>
              </tr>
            );
          })}
          {messages.length === 0 && (
            <tr><td colSpan={5} className="empty">No messages found</td></tr>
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
