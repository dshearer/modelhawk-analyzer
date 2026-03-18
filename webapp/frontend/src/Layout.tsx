import { Outlet, NavLink, useNavigate } from 'react-router-dom';
import { auth } from './api';
import { useAuth } from './AuthContext';

export default function Layout() {
  const { refresh } = useAuth();
  const navigate = useNavigate();

  const handleLogout = async () => {
    await auth.logout();
    await refresh();
    navigate('/');
  };

  return (
    <div className="layout">
      <nav className="sidebar">
        <div className="sidebar-brand">ModelHawk</div>
        <div className="sidebar-links">
          <NavLink to="/" end>Dashboard</NavLink>
          <NavLink to="/responses">Responses</NavLink>
          <NavLink to="/tool-calls">Tool Calls</NavLink>
        </div>
        <button onClick={handleLogout} className="btn btn-logout">Logout</button>
      </nav>
      <main className="content">
        <Outlet />
      </main>
    </div>
  );
}
