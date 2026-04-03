import { useEffect, useState, useCallback } from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';
import { data } from './api';
import type { ConversationListItem, ListResult } from './api';
import { Pagination, formatDate } from './components';

export default function ConversationsPage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const navigate = useNavigate();
  const [result, setResult] = useState<ListResult<ConversationListItem> | null>(null);
  const [loading, setLoading] = useState(true);

  const page = parseInt(searchParams.get('page') || '1');

  const fetchData = useCallback(async () => {
    setLoading(true);
    try {
      const r = await data.conversations({ page: String(page) });
      setResult(r);
    } catch {
      // handled by app-level error UI
    } finally {
      setLoading(false);
    }
  }, [page]);

  useEffect(() => {
    fetchData();
  }, [fetchData]);

  return (
    <div className="page">
      <h2>Conversations</h2>

      {loading && <div className="loading">Loading…</div>}

      {result && (
        <>
          <div className="result-info">{result.total} total results</div>
          <table className="data-table">
            <thead>
              <tr>
                <th>ID</th>
                <th>Last Message</th>
              </tr>
            </thead>
            <tbody>
              {result.items.map((c) => (
                <tr key={c.id} onClick={() => navigate(`/conversations/${c.id}`)} className="clickable">
                  <td>{c.id}</td>
                  <td>{c.last_message_sent_at ? formatDate(c.last_message_sent_at) : 'N/A'}</td>
                </tr>
              ))}
              {result.items.length === 0 && (
                <tr><td colSpan={2} className="empty">No conversations found</td></tr>
              )}
            </tbody>
          </table>

          <Pagination
            page={result.page}
            totalPages={result.total_pages}
            onPageChange={(p) => {
              const next = new URLSearchParams(searchParams);
              next.set('page', String(p));
              setSearchParams(next);
            }}
          />
        </>
      )}
    </div>
  );
}
