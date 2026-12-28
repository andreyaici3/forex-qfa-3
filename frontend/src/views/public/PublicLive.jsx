import { useCallback, useEffect, useState } from 'react';

import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import Chip from '@mui/material/Chip';
import CircularProgress from '@mui/material/CircularProgress';
import Grid from '@mui/material/Grid';
import Stack from '@mui/material/Stack';
import Typography from '@mui/material/Typography';

import LockOutlinedIcon from '@mui/icons-material/LockOutlined';
import WifiTetheringOutlinedIcon from '@mui/icons-material/WifiTetheringOutlined';
import { Link as RouterLink } from 'react-router-dom';

import MainCard from 'ui-component/cards/MainCard';
import { publicApi, subscribeSignalStream } from 'api/client';

function formatDate(v) {
  return v ? new Date(v).toLocaleString('id-ID') : '-';
}

export default function PublicLive() {
  const [signals, setSignals] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [streamStatus, setStreamStatus] = useState('connecting');

  const load = useCallback(async () => {
    setError('');
    try {
      const payload = await publicApi.live({ limit: 50 });
      setSignals(payload?.data?.signals || []);
    } catch (err) {
      setError(err.message || 'Gagal memuat live signal');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    load();
    const stop = subscribeSignalStream(
      '/api/public/signals/stream',
      (evt) => {
        const sig = evt?.data?.signal;
        if (!sig) return;
        setSignals((prev) => {
          if (sig.status === 'active') {
            const exists = prev.some((s) => s.id === sig.id);
            if (exists) return prev.map((s) => (s.id === sig.id ? { ...s, ...sig } : s));
            return [sig, ...prev];
          }
          return prev.filter((s) => s.id !== sig.id);
        });
      },
      setStreamStatus
    );
    return stop;
  }, [load]);

  return (
    <Stack spacing={2}>
      <MainCard
        title="Live Signal"
        secondary={
          <Chip
            size="small"
            icon={<WifiTetheringOutlinedIcon />}
            label={streamStatus === 'connected' ? 'Realtime aktif' : streamStatus === 'reconnecting' ? 'Menyambung ulang...' : 'Menyambung...'}
            color={streamStatus === 'connected' ? 'success' : 'default'}
            variant="outlined"
          />
        }
      >
        <Stack spacing={1.5}>
          <Alert severity="info" icon={<LockOutlinedIcon />}>
            Harga Entry/TP/SL/RR di-mask untuk publik. Login dengan akun yang memiliki lisensi MT5 aktif untuk melihat signal penuh.
          </Alert>
          {error && <Alert severity="error">{error}</Alert>}
          {loading && (
            <Box sx={{ display: 'flex', justifyContent: 'center', py: 4 }}>
              <CircularProgress />
            </Box>
          )}
          {!loading && signals.length === 0 && <Typography color="text.secondary">Belum ada signal aktif saat ini.</Typography>}
        </Stack>
      </MainCard>

      <Grid container spacing={2}>
        {signals.map((sig) => (
          <Grid key={sig.id} size={{ xs: 12, md: 6, lg: 4 }}>
            <Card variant="outlined" sx={{ height: '100%' }}>
              <Box sx={{ p: 2 }}>
                <Stack spacing={1.5}>
                  <Stack direction="row" justifyContent="space-between" alignItems="center">
                    <Typography variant="subtitle1" fontWeight={700}>
                      {sig.code}
                    </Typography>
                    <Chip size="small" label="ACTIVE" color="success" />
                  </Stack>
                  <Stack direction="row" spacing={1} alignItems="center">
                    <Typography variant="h3">{sig.symbol}</Typography>
                    <Chip
                      size="small"
                      label={sig.direction?.toUpperCase()}
                      color={sig.direction === 'buy' ? 'success' : 'error'}
                      variant="outlined"
                    />
                    <Chip size="small" label={sig.order_type} variant="outlined" />
                    <Chip size="small" label={`TF ${sig.timeframe}`} variant="outlined" />
                  </Stack>
                  <Grid container spacing={1}>
                    {[
                      ['Entry', sig.price],
                      ['TP', sig.tp],
                      ['SL', sig.sl],
                      ['RR', sig.rr]
                    ].map(([label, val]) => (
                      <Grid key={label} size={{ xs: 3 }}>
                        <Typography variant="caption" color="text.secondary">
                          {label}
                        </Typography>
                        <Typography variant="body2" fontWeight={700}>
                          {val}
                        </Typography>
                      </Grid>
                    ))}
                  </Grid>
                  <Typography variant="caption" color="text.secondary">
                    Published {formatDate(sig.published_at || sig.created_at)}
                  </Typography>
                </Stack>
              </Box>
            </Card>
          </Grid>
        ))}
      </Grid>

      <Box sx={{ textAlign: 'center' }}>
        <Button component={RouterLink} to="/pages/register" variant="contained">
          Daftar untuk akses penuh
        </Button>
      </Box>
    </Stack>
  );
}
