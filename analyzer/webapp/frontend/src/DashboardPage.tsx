import { useEffect, useState } from 'react';
import { data } from './api';
import type { Stats } from './api';

export default function DashboardPage() {
  const [stats, setStats] = useState<Stats | null>(null);

  useEffect(() => {
    data.stats().then(setStats).catch(() => {});
  }, []);

  if (!stats) return <div className="loading">Loading…</div>;

  return (
    <div className="page">
      <h2>Dashboard</h2>
      <div className="stats-grid">
        <div className="stat-card">
          <div className="stat-value">{stats.response_count}</div>
          <div className="stat-label">Responses</div>
          {stats.latest_response && (
            <div className="stat-sub">Latest: {formatDate(stats.latest_response)}</div>
          )}
        </div>
        <div className="stat-card">
          <div className="stat-value">{stats.tool_call_count}</div>
          <div className="stat-label">Tool Calls</div>
          {stats.latest_tool_call && (
            <div className="stat-sub">Latest: {formatDate(stats.latest_tool_call)}</div>
          )}
        </div>
        <div className="stat-card">
          <div className="stat-value">{stats.conversation_count}</div>
          <div className="stat-label">Conversations</div>
          {stats.latest_conversation && (
            <div className="stat-sub">Latest: {formatDate(stats.latest_conversation)}</div>
          )}
        </div>
      </div>
    </div>
  );
}

function formatDate(s: string) {
  return new Date(s).toLocaleString();
}
