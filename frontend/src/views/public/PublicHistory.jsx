import { useCallback, useEffect, useState } from 'react';

import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import Chip from '@mui/material/Chip';
import CircularProgress from '@mui/material/CircularProgress';
import Divider from '@mui/material/Divider';
import Grid from '@mui/material/Grid';
import Stack from '@mui/material/Stack';
import Typography from '@mui/material/Typography';

import CheckCircleOutlineIcon from '@mui/icons-material/CheckCircleOutline';
import CancelOutlinedIcon from '@mui/icons-material/CancelOutlined';
import HistoryOutlinedIcon from '@mui/icons-material/HistoryOutlined';

import MainCard from 'ui-component/cards/MainCard';
import { publicApi } from 'api/client';

function formatDate(v) {
  return v ? new Date(v).toLocaleString('id-ID') : '-';
}
function fmt(v) {
  if (v === undefined || v === null) return '-';
  const n = Number(v);
  return Number.isNaN(n) ? String(v) : n.toLocaleString('id-ID', { maximumFractionDigits: 6 });
}
function fmtPips(v) {
  if (v === undefined || v === null) return '-';
  const n = Number(v);
  if (Number.isNaN(n)) return String(v);
  return `${n > 0 ? '+' : ''}${n.toLocaleString('id-ID', { maximumFractionDigits: 2 })}`;
}

export default function PublicHistory() {
  const [signals, setSignals] = useState([]);
  const [cursor, setCursor] = useState('');
  const [loading, setLoading] = useState(true);
  const [loadingMore, setLoadingMore] = useState(false);
  const [error, setError] = useState('');
  const [stats, setStats] = useState(null);

  const fetchPage = useCallback(async (nextCursor, append = false) => {
    if (append) setLoadingMore(true);
    else setLoading(true);
    setError('');
    try {
      const payload = await publicApi.history({ limit: 20, cursor: nextCursor || undefined });
      const list = payload?.data?.signals || [];
      setSignals((prev) => (append ? [...prev, ...list] : list));
      setCursor(payload?.meta?.next_cursor || '');
    } catch (err) {
      setError(err.message || 'Gagal memuat riwayat signal');
    } finally {
      setLoading(false);
      setLoadingMore(false);
    }
  }, []);

  useEffect(() => {
    fetchPage('', false);
  }, [fetchPage]);

  useEffect(() => {
    publicApi
      .stats({})
      .then((res) => setStats(res?.stats || null))
      .catch(() => {});
  }, []);

  return (
    <Stack spacing={2}>
      <MainCard title="Riwayat Signal Selesai">
        <Alert severity="info" icon={<HistoryOutlinedIcon />} sx={{ mb: 2 }}>
          Riwayat signal yang sudah ditutup (TP/SL) ditampilkan lengkap dengan level harga, gambar acuan, dan gambar hasil.
        </Alert>
        {stats && (
          <Alert severity={stats.total_pips >= 0 ? 'success' : 'error'} sx={{ mb: 2 }}>
            Pips bulan ini ({stats.month}): <strong>{fmtPips(stats.total_pips)} pips</strong> · {stats.wins}W / {stats.losses}L dari{' '}
            {stats.closed_signals} signal closed · Cons Profit <strong>{stats.current_win_streak ?? 0}x</strong> (all-time{' '}
            {stats.max_win_streak ?? 0}x) · Cons Lose <strong>{stats.current_loss_streak ?? 0}x</strong> (all-time{' '}
            {stats.max_loss_streak ?? 0}x)
          </Alert>
        )}
        {error && <Alert severity="error">{error}</Alert>}
        {loading && (
          <Box sx={{ display: 'flex', justifyContent: 'center', py: 4 }}>
            <CircularProgress />
          </Box>
        )}
        {!loading && signals.length === 0 && !error && <Typography color="text.secondary">Belum ada riwayat signal selesai.</Typography>}
      </MainCard>

      {signals.map((sig) => {
        const win = sig.result_status === 'win';
        const imageUrl = sig.image_url || '';
        const resultImageUrl = sig.result_image_url || '';
        return (
          <Card key={sig.id} variant="outlined">
            <Box sx={{ p: 2 }}>
              <Stack spacing={2}>
                <Stack direction={{ xs: 'column', sm: 'row' }} spacing={1} justifyContent="space-between" alignItems={{ sm: 'center' }}>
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
                    <Typography variant="caption" color="text.secondary">
                      {sig.code}
                    </Typography>
                  </Stack>
                  <Chip
                    icon={win ? <CheckCircleOutlineIcon /> : <CancelOutlinedIcon />}
                    label={`${(sig.outcome || '').toUpperCase()} — ${win ? 'WIN' : 'LOSE'}`}
                    color={win ? 'success' : 'error'}
                  />
                </Stack>
                <Grid container spacing={1.5}>
                  {[
                    ['Entry', fmt(sig.price)],
                    ['TP', fmt(sig.tp)],
                    ['SL', fmt(sig.sl)],
                    ['RR', fmt(sig.rr)],
                    ['Exit', sig.exit_price !== undefined && sig.exit_price !== null ? fmt(sig.exit_price) : '-'],
                    ['Pips', fmtPips(sig.pips)],
                    ['Published', formatDate(sig.published_at)],
                    ['Closed', formatDate(sig.closed_at)]
                  ].map(([label, val]) => (
                    <Grid key={label} size={{ xs: 6, sm: 4, md: 2 }}>
                      <Typography variant="caption" color="text.secondary" display="block">
                        {label}
                      </Typography>
                      <Typography variant="body2" fontWeight={600}>
                        {val}
                      </Typography>
                    </Grid>
                  ))}
                </Grid>
                {sig.note && (
                  <Typography variant="body2" color="text.secondary">
                    Note: {sig.note}
                  </Typography>
                )}
                {(imageUrl || resultImageUrl) && (
                  <>
                    <Divider />
                    <Grid container spacing={2}>
                      {imageUrl && (
                        <Grid size={{ xs: 12, md: 6 }}>
                          <Typography variant="caption" color="text.secondary" display="block" mb={0.5}>
                            Gambar Acuan
                          </Typography>
                          <Box
                            component="img"
                            src={imageUrl}
                            alt="gambar acuan"
                            sx={{ width: '100%', maxHeight: 320, objectFit: 'contain', bgcolor: 'action.hover', borderRadius: 1 }}
                          />
                        </Grid>
                      )}
                      {resultImageUrl && (
                        <Grid size={{ xs: 12, md: 6 }}>
                          <Typography variant="caption" color="text.secondary" display="block" mb={0.5}>
                            Gambar Hasil
                          </Typography>
                          <Box
                            component="img"
                            src={resultImageUrl}
                            alt="gambar hasil"
                            sx={{ width: '100%', maxHeight: 320, objectFit: 'contain', bgcolor: 'action.hover', borderRadius: 1 }}
                          />
                        </Grid>
                      )}
                    </Grid>
                  </>
                )}
              </Stack>
            </Box>
          </Card>
        );
      })}

      {cursor && (
        <Box sx={{ textAlign: 'center' }}>
          <Button variant="outlined" disabled={loadingMore} onClick={() => fetchPage(cursor, true)}>
            {loadingMore ? 'Memuat...' : 'Muat lebih banyak'}
          </Button>
        </Box>
      )}
    </Stack>
  );
}
