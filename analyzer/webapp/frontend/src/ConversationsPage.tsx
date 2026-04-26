import { useEffect, useState, useCallback } from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';
import { data } from './api';
import type { AppHistoryListItem, ListResult } from './api';
import { Pagination, formatDate } from './components';

export default function ConversationsPage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const navigate = useNavigate();
  const [result, setResult] = useState<ListResult<AppHistoryListItem> | null>(null);
  const [loading, setLoading] = useState(true);

  const page = parseInt(searchParams.get('page') || '1');

  const fetchData = useCallback(async () => {
    setLoading(true);
    try {
      const r = await data.conversations({ page: String(page) });
      setResult({
        ...r,
        items: Array.isArray(r?.items) ? r.items : [],
      });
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
                <th>App</th>
                <th>Latest Message</th>
              </tr>
            </thead>
            <tbody>
              {(result.items ?? []).map((c) => (
                <tr key={c.app ?? ''} onClick={() => navigate(`/conversations/${encodeURIComponent(c.app ?? '')}`)} className="clickable">
                  <td>{c.app}</td>
                  <td>{c.last_message_sent_at ? formatDate(c.last_message_sent_at) : 'N/A'}</td>
                </tr>
              ))}
              {(result.items ?? []).length === 0 && (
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
