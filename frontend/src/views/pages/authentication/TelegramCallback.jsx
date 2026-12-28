import { useEffect, useRef, useState } from 'react';
import { Link, useNavigate, useSearchParams } from 'react-router-dom';

import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Stack from '@mui/material/Stack';
import Typography from '@mui/material/Typography';

import AuthWrapper1 from './AuthWrapper1';
import AuthCardWrapper from './AuthCardWrapper';
import Logo from 'ui-component/Logo';
import Loader from 'ui-component/Loader';
import { useAuth } from 'contexts/AuthContext';

export default function TelegramCallback() {
  const [searchParams] = useSearchParams();
  const navigate = useNavigate();
  const { loginViaTelegramToken } = useAuth();
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(true);
  const started = useRef(false);

  useEffect(() => {
    if (started.current) return;
    started.current = true;

    const token = searchParams.get('token');
    if (!token) {
      setError('Token login tidak ditemukan.');
      setLoading(false);
      return;
    }

    loginViaTelegramToken(token)
      .then(() => {
        navigate('/dashboard/default', { replace: true });
      })
      .catch((err) => {
        setError(err.message || 'Token login tidak valid atau kedaluwarsa.');
      })
      .finally(() => setLoading(false));
  }, [searchParams, loginViaTelegramToken, navigate]);

  return (
    <AuthWrapper1>
      <Stack sx={{ justifyContent: 'center', alignItems: 'center', minHeight: '100vh', p: 2 }}>
        <AuthCardWrapper>
          <Stack sx={{ alignItems: 'center', gap: 2 }}>
            <Logo />
            <Typography variant="h4">Login via Telegram</Typography>
            {loading ? (
              <Loader />
            ) : error ? (
              <Box sx={{ width: 1 }}>
                <Alert severity="error">{error}</Alert>
                <Typography component={Link} to="/pages/login" variant="subtitle1" sx={{ display: 'block', mt: 2, textDecoration: 'none' }}>
                  Kembali ke Sign In
                </Typography>
              </Box>
            ) : (
              <Typography variant="body2">Berhasil login, mengarahkan...</Typography>
            )}
          </Stack>
        </AuthCardWrapper>
      </Stack>
    </AuthWrapper1>
  );
}
