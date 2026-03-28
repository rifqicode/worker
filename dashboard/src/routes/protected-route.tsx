import { Navigate, Outlet, useLocation } from "react-router-dom";
import { getAccessToken } from "@/lib/auth/session";

export function ProtectedRoute() {
  const location = useLocation();
  const token = getAccessToken();

  if (!token) {
    return <Navigate to="/login" replace state={{ from: location.pathname }} />;
  }

  return <Outlet />;
}
