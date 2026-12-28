import { useCallback, useEffect, useState } from 'react';
import { Link as RouterLink } from 'react-router-dom';

import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import CardActionArea from '@mui/material/CardActionArea';
import Chip from '@mui/material/Chip';
import CircularProgress from '@mui/material/CircularProgress';
import Dialog from '@mui/material/Dialog';
import DialogContent from '@mui/material/DialogContent';
import DialogTitle from '@mui/material/DialogTitle';
import Divider from '@mui/material/Divider';
import Grid from '@mui/material/Grid';
import Stack from '@mui/material/Stack';
import Typography from '@mui/material/Typography';

import LockOutlinedIcon from '@mui/icons-material/LockOutlined';
import VisibilityOutlinedIcon from '@mui/icons-material/VisibilityOutlined';
import WifiTetheringOutlinedIcon from '@mui/icons-material/WifiTetheringOutlined';

import MainCard from 'ui-component/cards/MainCard';
import AuthImage from 'ui-component/AuthImage';
import { signalApi, subscribeSignalStream } from 'api/client';

function formatDate(v) {
  return v ? new Date(v).toLocaleString('id-ID') : '-';
}
function fmt(v) {
  if (v === undefined || v === null) return '-';
  if (v === '****') return '****';
  const n = Number(v);
  return Number.isNaN(n) ? String(v) : n.toLocaleString('id-ID', { maximumFractionDigits: 6 });
}

function SignalFields({ sig }) {
  return (
    <Grid container spacing={1.5}>
      {[
        ['Entry', fmt(sig.price)],
        ['Take Profit', fmt(sig.tp)],
        ['Stop Loss', fmt(sig.sl)],
        ['RR', sig.rr === '****' ? '****' : fmt(sig.rr)],
        ['Timeframe', sig.timeframe],
        ['Published', formatDate(sig.published_at || sig.created_at)]
      ].map(([label, val]) => (
        <Grid key={label} size={{ xs: 6, sm: 4, md: 2 }}>
          <Typography variant="caption" color="text.secondary" display="block">
            {label}
          </Typography>
          <Typography variant="body2" fontWeight={700}>
            {val}
          </Typography>
        </Grid>
      ))}
    </Grid>
  );
}

export default function MemberSignals() {
  const [signals, setSignals] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [streamStatus, setStreamStatus] = useState('connecting');
  const [detail, setDetail] = useState(null);
  const [detailLoading, setDetailLoading] = useState(false);
  const [detailError, setDetailError] = useState('');
  const [stats, setStats] = useState(null);

  const load = useCallback(async () => {
    setError('');
    try {
      const data = await signalApi.memberList({ limit: 50 });
      setSignals(data?.signals || []);
    } catch (err) {
      setError(err.message || 'Gagal memuat signal');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    load();
    signalApi
      .memberStats({})
      .then((res) => setStats(res?.stats || null))
      .catch(() => {});
    const stop = subscribeSignalStream(
      '/api/v1/me/signals/stream',
      (evt) => {
        const sig = evt?.data?.signal;
        if (!sig) return;
        setSignals((prev) => {
          if (sig.status === 'active') {
            const exists = prev.some((s) => s.id === sig.id);
            if (exists) {
              return prev.map((s) => (s.id === sig.id ? { ...s, ...sig, image_url: sig.image_url || s.image_url } : s));
            }
            return [sig, ...prev];
          }
          return prev.filter((s) => s.id !== sig.id);
        });
      },
      setStreamStatus
    );
    return stop;
  }, [load]);

  const openDetail = async (sig) => {
    setDetail(sig);
    setDetailError('');
    setDetailLoading(true);
    try {
      const res = await signalApi.memberDetail(sig.id);
      if (res?.signal) setDetail(res.signal);
    } catch (err) {
      setDetailError(err.message || 'Gagal memuat detail signal');
    } finally {
      setDetailLoading(false);
    }
  };

  const hasMasked = signals.some((s) => s.price === '****');

  return (
    <Stack spacing={2}>
      <MainCard
        title="Signal Live"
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
          {stats && (
            <Alert severity={stats.total_pips >= 0 ? 'success' : 'error'}>
              Pips bulan ini ({stats.month}): <strong>
                {stats.total_pips > 0 ? '+' : ''}
                {Number(stats.total_pips || 0).toLocaleString('id-ID', { maximumFractionDigits: 2 })} pips
              </strong>{' '}
              · {stats.wins}W / {stats.losses}L dari {stats.closed_signals} signal closed · Cons Profit{' '}
              <strong>{stats.current_win_streak ?? 0}x</strong> (all-time {stats.max_win_streak ?? 0}x) · Cons Lose{' '}
              <strong>{stats.current_loss_streak ?? 0}x</strong> (all-time {stats.max_loss_streak ?? 0}x)
            </Alert>
          )}
          {hasMasked && (
            <Alert severity="warning" icon={<LockOutlinedIcon />}>
              Akses Anda masih masked karena belum ada akun MT5 dengan lisensi aktif.{' '}
              <Button component={RouterLink} to="/account/billing" size="small">
                Kelola langganan
              </Button>
            </Alert>
          )}
          {error && <Alert severity="error">{error}</Alert>}
          {loading && (
            <Box sx={{ display: 'flex', justifyContent: 'center', py: 4 }}>
              <CircularProgress />
            </Box>
          )}
          {!loading && signals.length === 0 && <Typography color="text.secondary">Belum ada signal aktif.</Typography>}
        </Stack>
      </MainCard>

      <Grid container spacing={2}>
        {signals.map((sig) => (
          <Grid key={sig.id} size={{ xs: 12, md: 6 }}>
            <Card variant="outlined" sx={{ height: '100%' }}>
              <CardActionArea onClick={() => openDetail(sig)} sx={{ p: 2, height: '100%' }}>
                <Stack spacing={1.5}>
                  <Stack direction="row" justifyContent="space-between" alignItems="center">
                    <Typography variant="subtitle1" fontWeight={700}>
                      {sig.code}
                    </Typography>
                    <Stack direction="row" spacing={0.5}>
                      <Chip size="small" label="ACTIVE" color="success" />
                      {sig.full_access || sig.price !== '****' ? (
                        <Chip size="small" label="Full" color="primary" variant="outlined" />
                      ) : (
                        <Chip size="small" label="Masked" icon={<LockOutlinedIcon />} variant="outlined" />
                      )}
                    </Stack>
                  </Stack>
                  <Stack direction="row" spacing={1} alignItems="center" flexWrap="wrap">
                    <Typography variant="h4">{sig.symbol}</Typography>
                    <Chip
                      size="small"
                      label={sig.direction?.toUpperCase()}
                      color={sig.direction === 'buy' ? 'success' : 'error'}
                      variant="outlined"
                    />
                    <Chip size="small" label={sig.order_type} variant="outlined" />
                    <Chip size="small" label={`TF ${sig.timeframe}`} variant="outlined" />
                  </Stack>
                  <SignalFields sig={sig} />
                  {sig.image_url && (
                    <AuthImage src={sig.image_url} alt={`${sig.code} chart`} sx={{ maxHeight: 180 }} />
                  )}
                </Stack>
              </CardActionArea>
            </Card>
          </Grid>
        ))}
      </Grid>

      <Dialog open={Boolean(detail)} onClose={() => setDetail(null)} maxWidth="md" fullWidth>
        <DialogTitle>
          <Stack direction="row" spacing={1} alignItems="center">
            <VisibilityOutlinedIcon fontSize="small" />
            <Typography variant="h4">{detail?.code}</Typography>
            {detail?.status && <Chip size="small" label={detail.status} color="success" />}
          </Stack>
        </DialogTitle>
        <DialogContent dividers>
          {detailLoading ? (
            <Box sx={{ display: 'flex', justifyContent: 'center', py: 4 }}>
              <CircularProgress />
            </Box>
          ) : (
            <Stack spacing={2}>
              {detailError && <Alert severity="error">{detailError}</Alert>}
              {detail && (
                <>
                  <Stack direction="row" spacing={1} alignItems="center" flexWrap="wrap">
                    <Typography variant="h3">{detail.symbol}</Typography>
                    <Chip label={detail.direction?.toUpperCase()} color={detail.direction === 'buy' ? 'success' : 'error'} variant="outlined" />
                    <Chip label={detail.order_type} variant="outlined" />
                    <Chip label={`TF ${detail.timeframe}`} variant="outlined" />
                  </Stack>
                  <SignalFields sig={detail} />
                  {detail.note && (
                    <>
                      <Divider />
                      <Typography variant="body2">Note: {detail.note}</Typography>
                    </>
                  )}
                  {detail.image_url && (
                    <>
                      <Divider />
                      <AuthImage src={detail.image_url} alt={`${detail.code} chart`} />
                    </>
                  )}
                </>
              )}
            </Stack>
          )}
        </DialogContent>
      </Dialog>
    </Stack>
  );
}
