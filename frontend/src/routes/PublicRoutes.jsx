
import PublicLayout from 'layout/PublicLayout';
import Loadable from 'ui-component/Loadable';

const PublicLive = Loadable(() => import('views/public/PublicLive'));
const PublicHistory = Loadable(() => import('views/public/PublicHistory'));

const PublicRoutes = {
  path: '/',
  element: <PublicLayout />,
  children: [
    { path: 'signals', element: <PublicLive /> },
    { path: 'history', element: <PublicHistory /> }
  ]
};

export default PublicRoutes;
