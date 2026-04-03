import { useEffect, useState, useCallback } from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';
import { data } from './api';
import type { ListResult, Response as ApiResponse } from './api';
import { Pagination, formatDate, JsonView } from './components';

export default function ResponsesPage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const navigate = useNavigate();
  const [result, setResult] = useState<ListResult<ApiResponse> | null>(null);
  const [apps, setApps] = useState<string[]>([]);
  const [loading, setLoading] = useState(true);

  const page = parseInt(searchParams.get('page') || '1');
  const app = searchParams.get('app') || '';
  const from = searchParams.get('from') || '';
  const to = searchParams.get('to') || '';

  const fetchData = useCallback(async () => {
    setLoading(true);
    try {
      const params: Record<string, string> = { page: String(page) };
      if (app) params.app = app;
      if (from) params.from = from;
      if (to) params.to = to;
      const r = await data.responses(params);
      setResult(r);
    } catch {
      // handled by auth context
    } finally {
      setLoading(false);
    }
  }, [page, app, from, to]);

  useEffect(() => {
    fetchData();
  }, [fetchData]);

  useEffect(() => {
    data.apps().then(setApps).catch(() => {});
  }, []);

  const setFilter = (key: string, value: string) => {
    const next = new URLSearchParams(searchParams);
    if (value) {
      next.set(key, value);
    } else {
      next.delete(key);
    }
    next.set('page', '1');
    setSearchParams(next);
  };

  return (
    <div className="page">
      <h2>Responses</h2>

      <div className="filters">
        <select value={app} onChange={(e) => setFilter('app', e.target.value)}>
          <option value="">All apps</option>
          {apps.map((a) => (
            <option key={a} value={a}>{a}</option>
          ))}
        </select>
        <label>
          From: <input type="datetime-local" value={from} onChange={(e) => setFilter('from', e.target.value ? new Date(e.target.value).toISOString() : '')} />
        </label>
        <label>
          To: <input type="datetime-local" value={to} onChange={(e) => setFilter('to', e.target.value ? new Date(e.target.value).toISOString() : '')} />
        </label>
      </div>

      {loading && <div className="loading">Loading…</div>}

      {result && (
        <>
          <div className="result-info">{result.total} total results</div>
          <table className="data-table">
            <thead>
              <tr>
                <th>ID</th>
                <th>App</th>
                <th>Message</th>
                <th>Sent At</th>
              </tr>
            </thead>
            <tbody>
              {result.items.map((r) => (
                <tr key={r.id} onClick={() => navigate(`/responses/${r.id}`)} className="clickable">
                  <td>{r.id}</td>
                  <td>{r.app}</td>
                  <td><JsonView data={r.message} /></td>
                  <td>{formatDate(r.sent_at)}</td>
                </tr>
              ))}
              {result.items.length === 0 && (
                <tr><td colSpan={4} className="empty">No responses found</td></tr>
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
