import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom';
import { AuthProvider, useAuth } from './AuthContext';
import LoginPage from './LoginPage';
import Layout from './Layout';
import DashboardPage from './DashboardPage';
import ResponsesPage from './ResponsesPage';
import ResponseDetailPage from './ResponseDetailPage';
import ToolCallsPage from './ToolCallsPage';
import ToolCallDetailPage from './ToolCallDetailPage';
import './index.css';

function AppRoutes() {
  const { status, loading } = useAuth();

  if (loading) {
    return <div className="loading">Loading&hellip;</div>;
  }

  if (!status?.logged_in) {
    return <LoginPage />;
  }

  return (
    <Routes>
      <Route element={<Layout />}>
        <Route path="/" element={<DashboardPage />} />
        <Route path="/responses" element={<ResponsesPage />} />
        <Route path="/responses/:id" element={<ResponseDetailPage />} />
        <Route path="/tool-calls" element={<ToolCallsPage />} />
        <Route path="/tool-calls/:id" element={<ToolCallDetailPage />} />
        <Route path="*" element={<Navigate to="/" />} />
      </Route>
    </Routes>
  );
}

export default function App() {
  return (
    <BrowserRouter>
      <AuthProvider>
        <AppRoutes />
      </AuthProvider>
    </BrowserRouter>
  );
}
