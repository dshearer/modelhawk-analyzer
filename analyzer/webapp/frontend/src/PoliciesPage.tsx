import { useEffect, useState, useCallback } from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';
import { data } from './api';
import type { Policy, ListResult } from './api';
import { Pagination, formatDate } from './components';

export default function PoliciesPage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const navigate = useNavigate();
  const [result, setResult] = useState<ListResult<Policy> | null>(null);
  const [loading, setLoading] = useState(true);
  const [backfillingId, setBackfillingId] = useState<number | null>(null);
  const [backfillError, setBackfillError] = useState<string | null>(null);

  const page = parseInt(searchParams.get('page') || '1');

  const fetchData = useCallback(async () => {
    setLoading(true);
    try {
      const r = await data.policies({ page: String(page) });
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

  const handleBackfill = async (policyId: number) => {
    setBackfillError(null);
    setBackfillingId(policyId);
    try {
      await data.backfillPolicy(policyId);
    } catch {
      setBackfillError('Failed to enqueue backfill job');
    } finally {
      setBackfillingId(null);
    }
  };

  return (
    <div className="page">
      <div className="page-header">
        <h2>Policies</h2>
        <button className="btn btn-primary" onClick={() => navigate('/policies/new')}>
          New Policy
        </button>
      </div>

      {loading && <div className="loading">Loading…</div>}
      {backfillError && <div className="error-banner">{backfillError}</div>}

      {result && (
        <>
          <div className="result-info">{result.total} total</div>
          <table className="data-table">
            <thead>
              <tr>
                <th>ID</th>
                <th>Name</th>
                <th>Message Rules</th>
                <th>Conversation Rules</th>
                <th>Updated</th>
                <th>Actions</th>
              </tr>
            </thead>
            <tbody>
              {result.items.map((p) => (
                <tr key={p.id} onClick={() => navigate(`/policies/${p.id}`)} className="clickable">
                  <td>{p.id}</td>
                  <td>{p.name}</td>
                  <td>{p.content.message_rules?.length ?? 0}</td>
                  <td>{p.content.conversation_rules?.length ?? 0}</td>
                  <td>{formatDate(p.updated_at)}</td>
                  <td>
                    <button
                      type="button"
                      className="btn btn-sm"
                      disabled={backfillingId === p.id}
                      onClick={(e) => {
                        e.stopPropagation();
                        void handleBackfill(p.id);
                      }}
                    >
                      {backfillingId === p.id ? 'Enqueuing…' : 'Backfill'}
                    </button>
                  </td>
                </tr>
              ))}
              {result.items.length === 0 && (
                <tr><td colSpan={6} className="empty">No policies found</td></tr>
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
