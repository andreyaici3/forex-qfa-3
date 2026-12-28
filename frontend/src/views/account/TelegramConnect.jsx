import { useState } from 'react';

import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Stack from '@mui/material/Stack';
import Typography from '@mui/material/Typography';

import MainCard from 'ui-component/cards/MainCard';
import { authApi } from 'api/client';
import { useAuth } from 'contexts/AuthContext';

export default function TelegramConnect() {
  const { user, refresh } = useAuth();
  const [deepLink, setDeepLink] = useState('');
  const [expiresAt, setExpiresAt] = useState('');
  const [loading, setLoading] = useState(false);
  const [refreshing, setRefreshing] = useState(false);
  const [error, setError] = useState('');

  const handleLink = async () => {
    setLoading(true);
    setError('');
    setDeepLink('');
    try {
      const data = await authApi.telegramLinkStart();
      setDeepLink(data.deep_link);
      setExpiresAt(data.expires_at);
    } catch (err) {
      setError(err.message || 'Gagal membuat link Telegram');
    } finally {
      setLoading(false);
    }
  };

  const handleRefresh = async () => {
    setRefreshing(true);
    try {
      await refresh();
    } finally {
      setRefreshing(false);
    }
  };

  return (
    <MainCard title="Hubungkan Telegram">
      <Stack spacing={2}>
        {user?.telegram_user_id ? (
          <Alert severity="success">
            Telegram sudah terhubung{user.telegram_username ? ` (@${user.telegram_username})` : ''}.
          </Alert>
        ) : (
          <Alert severity="info">Telegram belum terhubung ke akun ini.</Alert>
        )}

        {error && <Alert severity="error">{error}</Alert>}

        <Typography variant="body2">
          Klik tombol di bawah, buka link di Telegram, lalu tekan Start. Telegram Anda akan terhubung ke akun ini.
        </Typography>

        <Box>
          <Button variant="contained" onClick={handleLink} disabled={loading}>
            {loading ? 'Membuat link...' : 'Hubungkan Telegram'}
          </Button>
        </Box>

        {deepLink && (
          <Stack spacing={1}>
            <Typography variant="subtitle2">Link Telegram:</Typography>
            <Button
              component="a"
              href={deepLink}
              target="_blank"
              rel="noreferrer"
              variant="outlined"
              sx={{ justifyContent: 'flex-start', wordBreak: 'break-all', textAlign: 'left' }}
            >
              {deepLink}
            </Button>
            {expiresAt && (
              <Typography variant="caption" color="text.secondary">
                Berlaku sampai {new Date(expiresAt).toLocaleString('id-ID')}
              </Typography>
            )}
            <Box>
              <Button variant="text" onClick={handleRefresh} disabled={refreshing}>
                {refreshing ? 'Mengecek...' : 'Cek status koneksi'}
              </Button>
            </Box>
          </Stack>
        )}
      </Stack>
    </MainCard>
  );
}
