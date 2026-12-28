import { useCallback, useEffect, useState } from 'react';

import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import Chip from '@mui/material/Chip';
import CircularProgress from '@mui/material/CircularProgress';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogTitle from '@mui/material/DialogTitle';
import Divider from '@mui/material/Divider';
import Grid from '@mui/material/Grid';
import Stack from '@mui/material/Stack';
import Typography from '@mui/material/Typography';

import CheckCircleOutlineIcon from '@mui/icons-material/CheckCircleOutline';
import RefreshOutlinedIcon from '@mui/icons-material/RefreshOutlined';

import MainCard from 'ui-component/cards/MainCard';
import { signalApi } from 'api/client';

function formatDate(v) {
  return v ? new Date(v).toLocaleString('id-ID') : '-';
}

function formatPips(v) {
  const n = Number(v || 0);
  return `${n > 0 ? '+' : ''}${n.toLocaleString('id-ID', { maximumFractionDigits: 2 })}`;
}

function directionChipProps(direction) {
  if (direction === 'buy') return { color: 'success', label: 'BUY' };
  if (direction === 'sell') return { color: 'error', label: 'SELL' };
  return { color: 'default', label: String(direction || '-').toUpperCase() };
}

function SignalCard({ signal, onDetail }) {
  const direction = directionChipProps(signal.direction);
  const targets = Array.isArray(signal.take_profit_targets) ? signal.take_profit_targets : [];
  const hitCount = Number(signal.hit_tp_count || 0);

  return (
    <Card variant="outlined" sx={{ height: '100%' }}>
      <Stack spacing={1.5} sx={{ p: 2 }}>
        <Stack direction="row" spacing={1} alignItems="center" justifyContent="space-between" flexWrap="wrap" useFlexGap>
          <Stack direction="row" spacing={1} alignItems="center">
            <Typography variant="h4">{signal.symbol}</Typography>
            <Chip size="small" color={direction.color} label={direction.label} />
            <Chip
              size="small"
              variant="outlined"
              color={signal.status === 'active' ? 'success' : 'default'}
              label={signal.status === 'active' ? 'AKTIF' : 'CLOSED'}
            />
          </Stack>
          <Typography variant="caption" color="text.secondary">
            Chat {signal.chat_id}
          </Typography>
        </Stack>

        <Divider />

        <Stack spacing={0.75}>
          <Typography variant="body2">
            <strong>Zone:</strong> {signal.zone}
          </Typography>
          {(signal.zone_low !== null || signal.zone_high !== null) && (
            <Typography variant="caption" color="text.secondary">
              Range: {signal.zone_low ?? '-'} — {signal.zone_high ?? '-'}
            </Typography>
          )}
          <Typography variant="body2">
            <strong>Take Profit:</strong> {signal.take_profit}
          </Typography>
        </Stack>

        <Stack direction="row" spacing={0.75} flexWrap="wrap" useFlexGap>
          {targets.map((target, index) => {
            const hit = index < hitCount;
            return (
              <Chip
                key={`${signal.id}-target-${index}`}
                size="small"
                label={`TP${index + 1}: ${target}`}
                color={hit ? 'success' : 'default'}
                variant={hit ? 'filled' : 'outlined'}
                icon={hit ? <CheckCircleOutlineIcon /> : undefined}
              />
            );
          })}
        </Stack>

        <Divider />

        <Stack direction="row" spacing={2} flexWrap="wrap" useFlexGap>
          <Box>
            <Typography variant="caption" color="text.secondary" display="block">
              Hit TP
            </Typography>
            <Typography variant="subtitle1" fontWeight={700}>
              {hitCount}
              {targets.length > 0 ? ` / ${targets.length}` : ''}
            </Typography>
          </Box>
          <Box>
            <Typography variant="caption" color="text.secondary" display="block">
              Total Pips
            </Typography>
            <Typography variant="subtitle1" fontWeight={700} color={Number(signal.total_pips || 0) >= 0 ? 'success.main' : 'error.main'}>
              {formatPips(signal.total_pips)} pips
            </Typography>
          </Box>
          <Box>
            <Typography variant="caption" color="text.secondary" display="block">
              Masuk
            </Typography>
            <Typography variant="body2">{formatDate(signal.created_at)}</Typography>
          </Box>
          {signal.closed_at && (
            <Box>
              <Typography variant="caption" color="text.secondary" display="block">
                Ditutup
              </Typography>
              <Typography variant="body2">{formatDate(signal.closed_at)}</Typography>
            </Box>
          )}
        </Stack>

        {signal.close_reason && (
          <Alert severity={signal.close_reason === 'full_tp' ? 'success' : 'warning'} sx={{ py: 0 }}>
            {signal.close_reason === 'full_tp'
              ? 'Ditutup karena semua target TP tercapai (full_tp).'
              : 'Ditutup karena signal berlawanan (opposite).'}
          </Alert>
        )}

        <Button size="small" variant="outlined" onClick={() => onDetail(signal)} sx={{ alignSelf: 'flex-start' }}>
          Detail Hit TP
        </Button>
      </Stack>
    </Card>
  );
}

export default function MemberSignals() {
  const [signals, setSignals] = useState([]);
  const [loading, setLoading] = useState(true);
  const [refreshing, setRefreshing] = useState(false);
  const [error, setError] = useState('');

  const [detailOpen, setDetailOpen] = useState(false);
  const [detail, setDetail] = useState(null);
  const [detailHits, setDetailHits] = useState([]);
  const [detailLoading, setDetailLoading] = useState(false);
  const [detailError, setDetailError] = useState('');

  const load = useCallback(async (silent = false) => {
    if (silent) {
      setRefreshing(true);
    } else {
      setLoading(true);
      setError('');
    }

    try {
      const data = await signalApi.memberList({ limit: 100 });
      setSignals(Array.isArray(data?.signals) ? data.signals : []);
      setError('');
    } catch (err) {
      if (!silent) {
        setError(err.message || 'Gagal memuat signal');
      }
    } finally {
      setLoading(false);
      setRefreshing(false);
    }
  }, []);

  useEffect(() => {
    load();
    const timer = window.setInterval(() => {
      if (!document.hidden) load(true);
    }, 5000);
    return () => window.clearInterval(timer);
  }, [load]);

  const openDetail = async (signal) => {
    setDetailOpen(true);
    setDetail(signal);
    setDetailHits([]);
    setDetailError('');
    setDetailLoading(true);
    try {
      const data = await signalApi.memberDetail(signal.id);
      if (data?.signal) setDetail(data.signal);
      setDetailHits(Array.isArray(data?.hits) ? data.hits : []);
    } catch (err) {
      setDetailError(err.message || 'Gagal memuat detail signal');
    } finally {
      setDetailLoading(false);
    }
  };

  const activeSignals = signals.filter((signal) => signal.status === 'active');
  const closedSignals = signals.filter((signal) => signal.status !== 'active');

  return (
    <Stack spacing={2}>
      <MainCard
        title="Signal Live"
        secondary={
          <Button
            size="small"
            variant="outlined"
            startIcon={refreshing ? <CircularProgress size={14} /> : <RefreshOutlinedIcon />}
            onClick={() => load(false)}
            disabled={loading || refreshing}
          >
            Refresh
          </Button>
        }
      >
        <Stack spacing={1.5}>
          <Alert severity="info">
            Mode testing: semua member yang login dapat melihat signal. Pembatasan khusus member dengan subscription akan
            diaktifkan nanti.
          </Alert>
          <Typography variant="caption" color="text.secondary">
            Data otomatis diperbarui setiap 5 detik.
          </Typography>
          {error && <Alert severity="error">{error}</Alert>}
          {loading && (
            <Box sx={{ display: 'flex', justifyContent: 'center', py: 4 }}>
              <CircularProgress />
            </Box>
          )}
        </Stack>
      </MainCard>

      {!loading && (
        <>
          <MainCard title={`Signal Aktif (${activeSignals.length})`}>
            {activeSignals.length === 0 ? (
              <Typography variant="body2" color="text.secondary">
                Belum ada signal aktif.
              </Typography>
            ) : (
              <Grid container spacing={2}>
                {activeSignals.map((signal) => (
                  <Grid key={signal.id} size={{ xs: 12, lg: 6 }}>
                    <SignalCard signal={signal} onDetail={openDetail} />
                  </Grid>
                ))}
              </Grid>
            )}
          </MainCard>

          <MainCard title={`Riwayat Signal (${closedSignals.length})`}>
            {closedSignals.length === 0 ? (
              <Typography variant="body2" color="text.secondary">
                Belum ada riwayat signal.
              </Typography>
            ) : (
              <Grid container spacing={2}>
                {closedSignals.map((signal) => (
                  <Grid key={signal.id} size={{ xs: 12, lg: 6 }}>
                    <SignalCard signal={signal} onDetail={openDetail} />
                  </Grid>
                ))}
              </Grid>
            )}
          </MainCard>
        </>
      )}

      <Dialog open={detailOpen} onClose={() => setDetailOpen(false)} maxWidth="sm" fullWidth>
        <DialogTitle>
          Detail Signal — {detail?.symbol} ({String(detail?.direction || '').toUpperCase()})
        </DialogTitle>
        <DialogContent dividers>
          <Stack spacing={2}>
            {detailError && <Alert severity="error">{detailError}</Alert>}
            {detail && (
              <>
                <Stack spacing={0.5}>
                  <Typography variant="body2">
                    <strong>Zone:</strong> {detail.zone}
                  </Typography>
                  <Typography variant="body2">
                    <strong>Take Profit:</strong> {detail.take_profit}
                  </Typography>
                  <Typography variant="body2">
                    <strong>Hit TP:</strong> {detail.hit_tp_count || 0} · <strong>Total Pips:</strong>{' '}
                    {formatPips(detail.total_pips)}
                  </Typography>
                </Stack>
                <Divider />
                <Typography variant="subtitle2">Riwayat Hit TP</Typography>
                {detailLoading ? (
                  <Box sx={{ display: 'flex', justifyContent: 'center', py: 2 }}>
                    <CircularProgress size={22} />
                  </Box>
                ) : detailHits.length === 0 ? (
                  <Typography variant="body2" color="text.secondary">
                    Belum ada hit TP untuk signal ini.
                  </Typography>
                ) : (
                  <Stack spacing={1}>
                    {detailHits.map((hit) => (
                      <Card key={hit.id} variant="outlined" sx={{ p: 1.5 }}>
                        <Stack direction="row" justifyContent="space-between" alignItems="center" spacing={1}>
                          <Chip size="small" color="success" label={`TP ${hit.tp_number}`} />
                          <Typography variant="body2" sx={{ flex: 1 }}>
                            {hit.hit_tp}
                          </Typography>
                          <Typography variant="subtitle2" fontWeight={700}>
                            {formatPips(hit.pips)} pips
                          </Typography>
                        </Stack>
                        <Typography variant="caption" color="text.secondary">
                          {formatDate(hit.created_at)}
                        </Typography>
                      </Card>
                    ))}
                  </Stack>
                )}
              </>
            )}
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setDetailOpen(false)}>Tutup</Button>
        </DialogActions>
      </Dialog>
    </Stack>
  );
}
