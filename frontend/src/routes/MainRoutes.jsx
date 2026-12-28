import { Navigate } from 'react-router-dom';

// project imports
import MainLayout from 'layout/MainLayout';
import Loadable from 'ui-component/Loadable';
import RequireAuth, { RequireAdmin } from './RequireAuth';

// pages
const DashboardHome = Loadable(() => import('views/dashboard/Home'));
const ProfilePage = Loadable(() => import('views/account/Profile'));
const Mt5AccountsPage = Loadable(() => import('views/account/Mt5Accounts'));
const AdminMt5AccountsPage = Loadable(() => import('views/admin/Mt5Accounts'));
const AdminSignalsPage = Loadable(() => import('views/admin/Signals'));
const AdminSignalDetailPage = Loadable(() => import('views/admin/SignalDetail'));
const AdminTelegramPage = Loadable(() => import('views/admin/TelegramStatus'));
const AdminPaymentsPage = Loadable(() => import('views/admin/Payments'));
const AdminBridgePage = Loadable(() => import('views/admin/Bridge'));
const AdminAuditPage = Loadable(() => import('views/admin/AuditLogs'));
const AdminRuntimePage = Loadable(() => import('views/admin/Runtime'));
const MemberSignalsPage = Loadable(() => import('views/account/Signals'));
const MemberPositionsPage = Loadable(() => import('views/account/Positions'));
const BillingPage = Loadable(() => import('views/account/Billing'));

// ==============================|| MAIN ROUTING ||============================== //

const MainRoutes = {
  path: '/',
  element: (
    <RequireAuth>
      <MainLayout />
    </RequireAuth>
  ),
  children: [
    {
      index: true,
      element: <Navigate to="/dashboard/default" replace />
    },
    {
      path: 'dashboard/default',
      element: <DashboardHome />
    },
    {
      path: 'account/profile',
      element: <ProfilePage />
    },
    {
      path: 'account/mt5',
      element: <Mt5AccountsPage />
    },
    {
      path: 'account/signals',
      element: <MemberSignalsPage />
    },
    {
      path: 'account/positions',
      element: <MemberPositionsPage />
    },
    {
      path: 'account/billing',
      element: <BillingPage />
    },
    {
      path: 'admin/mt5-accounts',
      element: (
        <RequireAdmin>
          <AdminMt5AccountsPage />
        </RequireAdmin>
      )
    },
    {
      path: 'admin/signals',
      element: (
        <RequireAdmin>
          <AdminSignalsPage />
        </RequireAdmin>
      )
    },
    {
      path: 'admin/signals/:id',
      element: (
        <RequireAdmin>
          <AdminSignalDetailPage />
        </RequireAdmin>
      )
    },
    {
      path: 'admin/telegram',
      element: (
        <RequireAdmin>
          <AdminTelegramPage />
        </RequireAdmin>
      )
    },
    {
      path: 'admin/payments',
      element: (
        <RequireAdmin>
          <AdminPaymentsPage />
        </RequireAdmin>
      )
    },
    {
      path: 'admin/bridge',
      element: (
        <RequireAdmin>
          <AdminBridgePage />
        </RequireAdmin>
      )
    },
    {
      path: 'admin/audit',
      element: (
        <RequireAdmin>
          <AdminAuditPage />
        </RequireAdmin>
      )
    },
    {
      path: 'admin/runtime',
      element: (
        <RequireAdmin>
          <AdminRuntimePage />
        </RequireAdmin>
      )
    }
  ]
};

export default MainRoutes;
