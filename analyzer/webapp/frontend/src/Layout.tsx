import { Outlet, NavLink } from 'react-router-dom';

export default function Layout() {
  return (
    <div className="layout">
      <nav className="sidebar">
        <div className="sidebar-brand">ModelHawk</div>
        <div className="sidebar-links">
          <NavLink to="/" end>Dashboard</NavLink>
          <NavLink to="/responses">Responses</NavLink>
          <NavLink to="/tool-calls">Tool Calls</NavLink>
          <NavLink to="/conversations">Conversations</NavLink>
          <NavLink to="/policies">Policies</NavLink>
          <NavLink to="/violations">Violations</NavLink>
        </div>
      </nav>
      <main className="content">
        <Outlet />
      </main>
    </div>
  );
}
