import { useEffect, useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import { data } from './api';
import type { ConversationDetail } from './api';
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
  const [item, setItem] = useState<ConversationDetail | null>(null);
  const [error, setError] = useState('');
  const [rawContent, setRawContent] = useState<string | null>(null);
  const [expandedSessions, setExpandedSessions] = useState<Record<string, boolean>>({});

  useEffect(() => {
    if (!app) return;
    setError('');
    setItem(null);
    setExpandedSessions({});
    data.conversation(app)
      .then(setItem)
      .catch((e) => setError(e.message));
  }, [app]);

  const sessions = [...(item?.sessions ?? [])].sort((a, b) =>
    new Date(b.last_msg_time).getTime() - new Date(a.last_msg_time).getTime(),
  );
  const messageCount = sessions.reduce((acc, s) => acc + s.messages.length, 0);

  const toggleSession = (key: string) => {
    setExpandedSessions((prev) => ({
      ...prev,
      [key]: !prev[key],
    }));
  };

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
          <span className="detail-label">Sessions</span>
          <span>{sessions.length}</span>
        </div>
        <div className="detail-row">
          <span className="detail-label">Messages</span>
          <span>{messageCount}</span>
        </div>
      </div>

      <h3>Sessions</h3>
      {sessions.map((session, index) => (
        <section key={`${session.last_msg_time}-${index}`} className="session-section">
          {(() => {
            const sessionKey = `${session.last_msg_time}-${index}`;
            const isExpanded = !!expandedSessions[sessionKey];

            return (
              <>
                <button
                  type="button"
                  className="session-row"
                  onClick={() => toggleSession(sessionKey)}
                  aria-expanded={isExpanded}
                >
                  <span className="session-row-triangle" aria-hidden="true">{isExpanded ? '▼' : '▶'}</span>
                  <span className="session-row-summary">
                    <span className="session-row-field">
                      <span className="session-row-label">Last message:</span>
                      <span>{formatDate(session.last_msg_time)}</span>
                    </span>
                    <span className="session-row-field">
                      <span className="session-row-label">First message:</span>
                      <span>{formatDate(session.first_msg_time)}</span>
                    </span>
                    <span className="session-row-field session-row-field-number">
                      <span className="session-row-label">Number:</span>
                      <span>{session.messages.length}</span>
                    </span>
                  </span>
                </button>

                {isExpanded && (
                  <div className="session-messages">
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
                        {session.messages.map((m) => {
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
                        {session.messages.length === 0 && (
                          <tr><td colSpan={5} className="empty">No messages found in this session</td></tr>
                        )}
                      </tbody>
                    </table>
                  </div>
                )}
              </>
            );
          })()}
        </section>
      ))}
      {sessions.length === 0 && <div className="empty">No sessions found</div>}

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
