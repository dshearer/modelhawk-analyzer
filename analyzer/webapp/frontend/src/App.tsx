import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom';
import Layout from './Layout';
import DashboardPage from './DashboardPage';
import ResponsesPage from './ResponsesPage';
import ResponseDetailPage from './ResponseDetailPage';
import ToolCallsPage from './ToolCallsPage';
import ToolCallDetailPage from './ToolCallDetailPage';
import ConversationsPage from './ConversationsPage';
import ConversationDetailPage from './ConversationDetailPage';
import PoliciesPage from './PoliciesPage';
import PolicyDetailPage from './PolicyDetailPage';
import ViolationsPage from './ViolationsPage';
import './index.css';

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route element={<Layout />}>
          <Route path="/" element={<DashboardPage />} />
          <Route path="/responses" element={<ResponsesPage />} />
          <Route path="/responses/:id" element={<ResponseDetailPage />} />
          <Route path="/tool-calls" element={<ToolCallsPage />} />
          <Route path="/tool-calls/:id" element={<ToolCallDetailPage />} />
          <Route path="/conversations" element={<ConversationsPage />} />
          <Route path="/conversations/:app" element={<ConversationDetailPage />} />
          <Route path="/policies" element={<PoliciesPage />} />
          <Route path="/policies/:id" element={<PolicyDetailPage />} />
          <Route path="/violations" element={<ViolationsPage />} />
          <Route path="*" element={<Navigate to="/" />} />
        </Route>
      </Routes>
    </BrowserRouter>
  );
}
