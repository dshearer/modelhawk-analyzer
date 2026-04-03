import { useState } from 'react';

export function JsonView({ data }: { data: unknown }) {
  const [expanded, setExpanded] = useState(false);

  const formatted = JSON.stringify(data, null, 2);
  const preview = JSON.stringify(data);
  const isLong = preview.length > 80;

  if (!isLong) {
    return <code className="json-inline">{preview}</code>;
  }

  return (
    <div className="json-view">
      <button className="btn btn-sm" onClick={() => setExpanded(!expanded)}>
        {expanded ? 'Collapse' : 'Expand'}
      </button>
      {expanded ? (
        <pre className="json-block">{formatted}</pre>
      ) : (
        <code className="json-inline">{preview.slice(0, 80)}…</code>
      )}
    </div>
  );
}

export function Pagination({
  page,
  totalPages,
  onPageChange,
}: {
  page: number;
  totalPages: number;
  onPageChange: (p: number) => void;
}) {
  if (totalPages <= 1) return null;
  return (
    <div className="pagination">
      <button disabled={page <= 1} onClick={() => onPageChange(page - 1)} className="btn btn-sm">
        ← Prev
      </button>
      <span>
        Page {page} of {totalPages}
      </span>
      <button disabled={page >= totalPages} onClick={() => onPageChange(page + 1)} className="btn btn-sm">
        Next →
      </button>
    </div>
  );
}

export function formatDate(s: string) {
  return new Date(s).toLocaleString();
}
