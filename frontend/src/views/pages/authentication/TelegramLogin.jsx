import { useState } from 'react';
import { Link } from 'react-router-dom';

import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Divider from '@mui/material/Divider';
import InputLabel from '@mui/material/InputLabel';
import OutlinedInput from '@mui/material/OutlinedInput';
import Stack from '@mui/material/Stack';
import Typography from '@mui/material/Typography';

import AuthWrapper1 from './AuthWrapper1';
import AuthCardWrapper from './AuthCardWrapper';
import Logo from 'ui-component/Logo';
import AuthFooter from 'ui-component/cards/AuthFooter';
import AnimateButton from 'ui-component/extended/AnimateButton';
import CustomFormControl from 'ui-component/extended/Form/CustomFormControl';
import { authApi } from 'api/client';

export default function TelegramLogin() {
  const [email, setEmail] = useState('');
  const [message, setMessage] = useState('');
  const [error, setError] = useState('');
  const [submitting, setSubmitting] = useState(false);

  const handleSubmit = async (event) => {
    event.preventDefault();
    setError('');
    setMessage('');
    setSubmitting(true);
    try {
      const data = await authApi.telegramLoginStart(email);
      setMessage(data?.message || 'Jika email terdaftar dan Telegram terhubung, link login sudah dikirim ke bot Telegram.');
    } catch (err) {
      setError(err.message || 'Gagal mengirim link login');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <AuthWrapper1>
      <Stack sx={{ justifyContent: 'flex-end', minHeight: '100vh' }}>
        <Stack sx={{ justifyContent: 'center', alignItems: 'center', minHeight: 'calc(100vh - 68px)' }}>
          <Box sx={{ m: { xs: 1, sm: 3 }, mb: 0 }}>
            <AuthCardWrapper>
              <Stack sx={{ alignItems: 'center', justifyContent: 'center', gap: 2 }}>
                <Box sx={{ mb: 3 }}>
                  <Link to="/pages/login" aria-label="logo">
                    <Logo />
                  </Link>
                </Box>
                <Stack sx={{ alignItems: 'center', justifyContent: 'center', gap: 1 }}>
                  <Typography variant="h2" sx={{ color: 'secondary.main' }}>
                    Login via Telegram
                  </Typography>
                  <Typography variant="caption" sx={{ fontSize: '16px', textAlign: 'center' }}>
                    Masukkan email akun yang sudah dihubungkan ke Telegram. Bot akan mengirim magic link.
                  </Typography>
                </Stack>

                <Box component="form" onSubmit={handleSubmit} sx={{ width: 1 }}>
                  <Stack spacing={2}>
                    {message && <Alert severity="success">{message}</Alert>}
                    {error && <Alert severity="error">{error}</Alert>}

                    <CustomFormControl fullWidth>
                      <InputLabel htmlFor="telegram-login-email">Email</InputLabel>
                      <OutlinedInput
                        id="telegram-login-email"
                        type="email"
                        value={email}
                        onChange={(e) => setEmail(e.target.value)}
                        required
                      />
                    </CustomFormControl>

                    <AnimateButton>
                      <Button color="secondary" fullWidth size="large" type="submit" variant="contained" disabled={submitting}>
                        {submitting ? 'Mengirim...' : 'Kirim Magic Link'}
                      </Button>
                    </AnimateButton>
                  </Stack>
                </Box>

                <Divider sx={{ width: 1 }} />
                <Typography component={Link} to="/pages/login" variant="subtitle1" sx={{ textDecoration: 'none' }}>
                  Kembali ke Sign In
                </Typography>
              </Stack>
            </AuthCardWrapper>
          </Box>
        </Stack>
        <Box sx={{ px: 3, my: 3 }}>
          <AuthFooter />
        </Box>
      </Stack>
    </AuthWrapper1>
  );
}
