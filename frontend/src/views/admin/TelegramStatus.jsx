import { useCallback, useEffect, useState } from 'react';

import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import Chip from '@mui/material/Chip';
import CircularProgress from '@mui/material/CircularProgress';
import Divider from '@mui/material/Divider';
import Grid from '@mui/material/Grid';
import List from '@mui/material/List';
import ListItem from '@mui/material/ListItem';
import ListItemText from '@mui/material/ListItemText';
import Stack from '@mui/material/Stack';
import Typography from '@mui/material/Typography';

import RefreshOutlinedIcon from '@mui/icons-material/RefreshOutlined';

import MainCard from 'ui-component/cards/MainCard';
import { telegramApi } from 'api/client';

function StatusTile({ label, value, color, sub }) {
  return (
    <Card variant="outlined" sx={{ height: '100%' }}>
      <Box sx={{ p: 2 }}>
        <Typography variant="caption" color="text.secondary" sx={{ textTransform: 'uppercase', letterSpacing: 0.6 }}>
          {label}
        </Typography>
        <Typography variant="h4" sx={{ mt: 0.5, color: color || 'text.primary', wordBreak: 'break-word' }}>
          {value}
        </Typography>
        {sub && (
          <Typography variant="caption" color="text.secondary">
            {sub}
          </Typography>
        )}
      </Box>
    </Card>
  );
}

const guideMeta = [
  { key: 'new_signal', title: '/new-signal — buat signal baru', color: 'primary' },
  { key: 'update', title: 'Reply gambar baru — revisi signal', color: 'info' },
  { key: 'cancel', title: '/cancel — batalkan signal', color: 'error' },
  { key: 'result', title: '/result + foto — tutup signal (TP/SL)', color: 'success' }
];

export default function TelegramStatus() {
  const [status, setStatus] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const load = useCallback(async () => {
    setError('');
    setLoading(true);
    try {
      const data = await telegramApi.status();
      setStatus(data);
    } catch (err) {
      setError(err.message || 'Gagal memuat status Telegram');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  if (loading) {
    return (
      <Box sx={{ display: 'flex', justifyContent: 'center', py: 6 }}>
        <CircularProgress />
      </Box>
    );
  }

  const st = status || {};
  const missing = st.missing || [];
  const guide = st.guide || {};

  return (
    <Grid container spacing={2}>
      <Grid size={{ xs: 12 }}>
        <MainCard
          title="Status Telegram Bot"
          secondary={
            <Button size="small" variant="outlined" startIcon={<RefreshOutlinedIcon />} onClick={load}>
              Refresh
            </Button>
          }
        >
          <Stack spacing={2}>
            {error && <Alert severity="error">{error}</Alert>}
            {st.configured ? (
              <Alert severity="success">Konfigurasi Telegram lengkap. Bot siap menerima perintah admin.</Alert>
            ) : (
              <Alert severity="warning">
                Konfigurasi bot belum lengkap. Lengkapi environment berikut lalu restart server:
                <Box component="ul" sx={{ mb: 0, mt: 1 }}>
                  {missing.map((m) => (
                    <li key={m}>
                      <code>{m}</code>
                    </li>
                  ))}
                </Box>
              </Alert>
            )}

            <Grid container spacing={2}>
              <Grid size={{ xs: 12, sm: 6, md: 3 }}>
                <StatusTile label="Mode" value={(st.mode || '-').toUpperCase()} sub="webhook / polling" />
              </Grid>
              <Grid size={{ xs: 12, sm: 6, md: 3 }}>
                <StatusTile
                  label="Bot Username"
                  value={st.bot_username ? `@${st.bot_username}` : '-'}
                  color={st.has_bot_token ? 'success.main' : 'error.main'}
                  sub={st.has_bot_token ? 'Bot token tersedia' : 'TELEGRAM_BOT_TOKEN kosong'}
                />
              </Grid>
              <Grid size={{ xs: 12, sm: 6, md: 3 }}>
                <StatusTile
                  label="Channel"
                  value={st.channel_configured ? String(st.channel_id) : 'Belum diatur'}
                  color={st.channel_configured ? 'success.main' : 'warning.main'}
                  sub={st.channel_configured ? 'Channel publishing aktif' : 'TELEGRAM_CHANNEL_ID kosong'}
                />
              </Grid>
              <Grid size={{ xs: 12, sm: 6, md: 3 }}>
                <StatusTile
                  label="Admin Telegram"
                  value={st.admin_count ?? 0}
                  color={(st.admin_count ?? 0) > 0 ? 'success.main' : 'warning.main'}
                  sub="Jumlah ID whitelist"
                />
              </Grid>
            </Grid>

            <Grid container spacing={2}>
              <Grid size={{ xs: 12, md: 6 }}>
                <StatusTile
                  label="Webhook"
                  value={st.webhook_configured ? 'Terkonfigurasi' : 'Belum ada secret'}
                  color={st.webhook_configured ? 'success.main' : 'warning.main'}
                  sub={st.webhook_url || 'TELEGRAM_WEBHOOK_URL kosong'}
                />
              </Grid>
              <Grid size={{ xs: 12, md: 6 }}>
                <StatusTile
                  label="Invite Link Expiry"
                  value={`${st.invite_expire_hours ?? 24} jam`}
                  sub="Link channel sekali pakai"
                />
              </Grid>
            </Grid>
          </Stack>
        </MainCard>
      </Grid>

      <Grid size={{ xs: 12 }}>
        <MainCard title="Panduan Perintah Admin">
          <Alert severity="info" sx={{ mb: 2 }}>
            Semua perintah admin hanya bisa dijalankan dari chat pribadi bot oleh Telegram ID yang terdaftar di{' '}
            <code>TELEGRAM_ADMIN_IDS</code> (atau user admin yang sudah menghubungkan Telegram).
          </Alert>
          <Grid container spacing={2}>
            {guideMeta.map((g) => (
              <Grid key={g.key} size={{ xs: 12, md: 6 }}>
                <Card variant="outlined" sx={{ height: '100%' }}>
                  <Box sx={{ p: 2 }}>
                    <Stack direction="row" spacing={1} alignItems="center" mb={1}>
                      <Chip size="small" label={g.color === 'primary' ? 'Flow 1' : 'Flow'} color={g.color} />
                      <Typography variant="subtitle2" fontWeight={700}>
                        {g.title}
                      </Typography>
                    </Stack>
                    <Divider sx={{ mb: 1 }} />
                    <List dense disablePadding>
                      {(guide[g.key] || []).map((step, idx) => (
                        <ListItem key={idx} disableGutters sx={{ alignItems: 'flex-start' }}>
                          <ListItemText primary={`${idx + 1}. ${step}`} primaryTypographyProps={{ variant: 'body2' }} />
                        </ListItem>
                      ))}
                    </List>
                  </Box>
                </Card>
              </Grid>
            ))}
          </Grid>
        </MainCard>
      </Grid>
    </Grid>
  );
}
