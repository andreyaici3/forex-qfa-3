
// project imports
import Loadable from 'ui-component/Loadable';
import MinimalLayout from 'layout/MinimalLayout';
import { GuestOnly } from './RequireAuth';

// authentication routing
const LoginPage = Loadable(() => import('views/pages/authentication/Login'));
const RegisterPage = Loadable(() => import('views/pages/authentication/Register'));

// ==============================|| AUTHENTICATION ROUTING ||============================== //

const AuthenticationRoutes = {
  path: '/',
  element: <MinimalLayout />,
  children: [
    {
      path: '/pages/login',
      element: (
        <GuestOnly>
          <LoginPage />
        </GuestOnly>
      )
    },
    {
      path: '/pages/register',
      element: (
        <GuestOnly>
          <RegisterPage />
        </GuestOnly>
      )
    }
  ]
};

export default AuthenticationRoutes;
