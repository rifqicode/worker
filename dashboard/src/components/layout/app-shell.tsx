import {
  Bell,
  LayoutDashboard,
  LogOut,
  PlusCircle,
  Rows3,
  Search,
  UserRound,
} from "lucide-react";
import { useMemo, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Link, NavLink, Outlet, useLocation, useNavigate } from "react-router-dom";
import { logout, me } from "@/lib/api/auth";
import { clearAccessToken } from "@/lib/auth/session";

export function AppShell() {
  const navigate = useNavigate();
  const location = useLocation();
  const [userMenuOpen, setUserMenuOpen] = useState(false);
  const userQuery = useQuery({
    queryKey: ["navbar-user"],
    queryFn: me,
    staleTime: 60000,
  });

  const pageTitle = useMemo(() => {
    if (location.pathname === "/") return "Dashboard";
    if (location.pathname.startsWith("/jobs/new")) return "Create Job";
    if (location.pathname.startsWith("/jobs/")) return "Job Detail";
    if (location.pathname.startsWith("/jobs")) return "Jobs";
    if (location.pathname.startsWith("/queues")) return "Queue";
    return "Dashboard";
  }, [location.pathname]);

  const breadcrumb = useMemo(() => {
    if (location.pathname === "/") return "SYSTEMS  >  DASHBOARD";
    if (location.pathname.startsWith("/jobs/new")) return "JOBS  >  CREATE NEW JOB";
    if (location.pathname.startsWith("/jobs")) return "SYSTEMS  >  ACTIVE JOBS";
    if (location.pathname.startsWith("/queues")) return "JOBS  >  QUEUE DETAIL";
    return "SYSTEMS";
  }, [location.pathname]);

  async function onLogout() {
    try {
      await logout();
    } catch {
      // Intentionally ignore API logout failure and clear local token anyway.
    } finally {
      clearAccessToken();
      navigate("/login", { replace: true });
    }
  }

  return (
    <div className="app-root min-h-screen">
      <header className="app-globalbar">
        <div className="app-globalbar-inner">
          <div className="flex items-center gap-4">
            <Link to="/" className="inline-flex items-center gap-2 text-sm font-semibold tracking-wide">
              <span>Worker Controller</span>
            </Link>

            <label className="app-search hidden md:flex">
              <Search size={14} />
              <input placeholder="Search resources..." />
            </label>
          </div>

          <div className="flex items-center gap-2">
            <button className="icon-btn" type="button" title="Notifications">
              <Bell size={15} />
            </button>
            <div className="user-menu-wrap">
              <button
                className="icon-btn"
                type="button"
                title="User profile"
                onClick={() => setUserMenuOpen((v) => !v)}
                aria-expanded={userMenuOpen}
              >
                <UserRound size={15} />
              </button>

              {userMenuOpen ? (
                <div className="user-menu-panel">
                  <p className="user-menu-title">Signed in user</p>
                  <p className="user-menu-name">{userQuery.data?.name ?? "System Admin"}</p>
                  <p className="user-menu-email">{userQuery.data?.email ?? "-"}</p>
                  <button onClick={onLogout} className="user-menu-logout" type="button">
                    <LogOut size={14} />
                    Logout
                  </button>
                </div>
              ) : null}
            </div>
          </div>
        </div>
      </header>

      <div className="app-main">
        <aside className="app-sidebar border-r">
          <div className="admin-panel">
            <div className="admin-avatar">
              <UserRound size={15} />
            </div>
            <div>
              <strong className="block text-sm">{userQuery.data?.name ?? "System Admin"}</strong>
              <span className="block text-[10px] tracking-[0.12em] text-(--muted)">{userQuery.data?.email ?? "-"}</span>
            </div>
          </div>

          <nav className="side-nav">
            <NavLink to="/" className={({ isActive }) => `nav-item px-4 py-2 text-sm ${isActive ? "is-active" : ""}`} end>
              <LayoutDashboard size={15} />
              Dashboard
            </NavLink>

            <NavLink to="/jobs/new" className={({ isActive }) => `nav-item px-4 py-2 text-sm ${isActive ? "is-active" : ""}`}>
              <PlusCircle size={15} />
              Create Job
            </NavLink>

            <NavLink to="/jobs" className={({ isActive }) => `nav-item px-4 py-2 text-sm ${isActive ? "is-active" : ""}`} end>
              <Rows3 size={15} />
              List Jobs
            </NavLink>

          </nav>
        </aside>

        <main className="app-content">
          <div className="page-titlebar">
            <div>
              <p className="page-breadcrumb">{breadcrumb}</p>
              <h1 className="text-[2.35rem] font-semibold tracking-tight leading-none">{pageTitle}</h1>
            </div>
          </div>
          <div className="page-body">
            <Outlet />
          </div>
        </main>
      </div>
    </div>
  );
}
