import PropTypes from 'prop-types';
import { Navigate, useLocation } from 'react-router-dom';

import Loader from 'ui-component/Loader';
import { useAuth } from 'contexts/AuthContext';

export default function RequireAuth({ children }) {
  const { user, loading } = useAuth();
  const location = useLocation();

  if (loading) return <Loader />;
  if (!user) return <Navigate to="/pages/login" replace state={{ from: location }} />;
  return children;
}

RequireAuth.propTypes = { children: PropTypes.node };

export function GuestOnly({ children }) {
  const { user, loading } = useAuth();

  if (loading) return <Loader />;
  if (user) return <Navigate to="/dashboard/default" replace />;
  return children;
}

GuestOnly.propTypes = { children: PropTypes.node };

export function RequireAdmin({ children }) {
  const { user, loading } = useAuth();

  if (loading) return <Loader />;
  if (!user) return <Navigate to="/pages/login" replace />;
  if (user.role !== 'admin') return <Navigate to="/dashboard/default" replace />;
  return children;
}

RequireAdmin.propTypes = { children: PropTypes.node };
