import { useCallback, useEffect, useMemo, useState } from 'react';
import { useNavigate } from 'react-router-dom';

import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import CardActionArea from '@mui/material/CardActionArea';
import Chip from '@mui/material/Chip';
import CircularProgress from '@mui/material/CircularProgress';
import FormControl from '@mui/material/FormControl';
import Grid from '@mui/material/Grid';
import InputLabel from '@mui/material/InputLabel';
import MenuItem from '@mui/material/MenuItem';
import Select from '@mui/material/Select';
import Stack from '@mui/material/Stack';
import TextField from '@mui/material/TextField';
import Typography from '@mui/material/Typography';

import CancelOutlinedIcon from '@mui/icons-material/CancelOutlined';
import RefreshOutlinedIcon from '@mui/icons-material/RefreshOutlined';
import SearchIcon from '@mui/icons-material/Search';

import MainCard from 'ui-component/cards/MainCard';
import { signalApi } from 'api/client';

const statusColors = {
  draft: 'default',
  active: 'success',
  closed: 'info',
  cancelled: 'error',
  expired: 'warning'
};

export function signalStatusChip(status) {
  return <Chip size="small" label={status || '-'} color={statusColors[status] || 'default'} sx={{ textTransform: 'uppercase' }} />;
}

export function outcomeChip(signal) {
  if (!signal?.result_status) return null;
  const pipsText =
    signal.pips !== undefined && signal.pips !== null ? ` · ${formatPips(signal.pips)} pips` : '';
  return (
    <Chip
      size="small"
      label={`${(signal.outcome || '').toUpperCase()} / ${signal.result_status}${pipsText}`}
      color={signal.result_status === 'win' ? 'success' : 'error'}
      variant="outlined"
    />
  );
}

export function formatDate(v) {
  return v ? new Date(v).toLocaleString('id-ID') : '-';
}

export function formatPips(v) {
  if (v === undefined || v === null) return '-';
  const n = Number(v);
  if (Number.isNaN(n)) return String(v);
  return `${n > 0 ? '+' : ''}${n.toLocaleString('id-ID', { maximumFractionDigits: 2 })}`;
}

export function formatPrice(v) {
  if (v === '****' || v === undefined || v === null) return v ?? '-';
  const n = Number(v);
  if (Number.isNaN(n)) return String(v);
  return n.toLocaleString('id-ID', { maximumFractionDigits: 6 });
}

function SummaryTile({ label, value, color }) {
  return (
    <Card variant="outlined" sx={{ height: '100%' }}>
      <Box sx={{ p: 2 }}>
        <Typography variant="caption" color="text.secondary" sx={{ textTransform: 'uppercase', letterSpacing: 0.6 }}>
          {label}
        </Typography>
        <Typography variant="h3" sx={{ mt: 0.5, color }}>
          {value}
        </Typography>
      </Box>
    </Card>
  );
}

export default function AdminSignals() {
  const navigate = useNavigate();
  const [signals, setSignals] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [status, setStatus] = useState('all');
  const [symbol, setSymbol] = useState('');
  const [appliedSymbol, setAppliedSymbol] = useState('');
  const [limit, setLimit] = useState('100');
  const [busyId, setBusyId] = useState('');
  const [stats, setStats] = useState(null);

  const load = useCallback(async () => {
    setError('');
    setLoading(true);
    try {
      const params = { limit };
      if (status !== 'all') params.status = status;
      if (appliedSymbol.trim()) params.symbol = appliedSymbol.trim().toUpperCase();
      const data = await signalApi.adminList(params);
      setSignals(data?.signals || []);
      signalApi
        .adminStats({})
        .then((res) => setStats(res?.stats || null))
        .catch(() => {});
    } catch (err) {
      setError(err.message || 'Gagal memuat signal');
    } finally {
      setLoading(false);
    }
  }, [status, appliedSymbol, limit]);

  useEffect(() => {
    load();
  }, [load]);

  const counts = useMemo(() => {
    const c = { draft: 0, active: 0, closed: 0, cancelled: 0, expired: 0 };
    signals.forEach((s) => {
      if (c[s.status] !== undefined) c[s.status] += 1;
    });
    return c;
  }, [signals]);

  const handleCancel = async (event, sig) => {
    event.stopPropagation();
    if (!window.confirm(`Cancel signal ${sig.code}?`)) return;
    setBusyId(sig.id);
    setError('');
    try {
      await signalApi.adminCancel(sig.id);
      await load();
    } catch (err) {
      setError(err.message || 'Gagal cancel signal');
    } finally {
      setBusyId('');
    }
  };

  return (
    <Grid container spacing={2}>
      <Grid size={{ xs: 12 }}>
        <MainCard title="Signal Admin">
          <Stack spacing={2}>
            <Grid container spacing={2}>
              <Grid size={{ xs: 6, sm: 3 }}>
                <SummaryTile label="Draft" value={counts.draft} />
              </Grid>
              <Grid size={{ xs: 6, sm: 3 }}>
                <SummaryTile label="Active" value={counts.active} color="success.main" />
              </Grid>
              <Grid size={{ xs: 6, sm: 3 }}>
                <SummaryTile label="Closed" value={counts.closed} color="info.main" />
              </Grid>
              <Grid size={{ xs: 6, sm: 3 }}>
                <SummaryTile label="Cancelled" value={counts.cancelled} color="error.main" />
              </Grid>
            </Grid>

            {stats && (
              <Alert severity={stats.total_pips >= 0 ? 'success' : 'error'}>
                Pips bulan ini ({stats.month}): <strong>{formatPips(stats.total_pips)} pips</strong> · {stats.wins}W / {stats.losses}L dari{' '}
                {stats.closed_signals} signal closed
              </Alert>
            )}

            <Stack direction={{ xs: 'column', md: 'row' }} spacing={2}>
              <FormControl size="small" sx={{ minWidth: 170 }}>
                <InputLabel id="signal-status-filter">Status</InputLabel>
                <Select labelId="signal-status-filter" label="Status" value={status} onChange={(e) => setStatus(e.target.value)}>
                  <MenuItem value="all">Semua status</MenuItem>
                  <MenuItem value="draft">Draft</MenuItem>
                  <MenuItem value="active">Active</MenuItem>
                  <MenuItem value="closed">Closed</MenuItem>
                  <MenuItem value="cancelled">Cancelled</MenuItem>
                  <MenuItem value="expired">Expired</MenuItem>
                </Select>
              </FormControl>
              <TextField
                size="small"
                label="Symbol"
                placeholder="XAUUSD"
                value={symbol}
                onChange={(e) => setSymbol(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === 'Enter') setAppliedSymbol(symbol);
                }}
                InputProps={{ startAdornment: <SearchIcon fontSize="small" sx={{ mr: 1, color: 'text.secondary' }} /> }}
                sx={{ minWidth: 200 }}
              />
              <FormControl size="small" sx={{ minWidth: 110 }}>
                <InputLabel id="signal-limit">Limit</InputLabel>
                <Select labelId="signal-limit" label="Limit" value={limit} onChange={(e) => setLimit(e.target.value)}>
                  <MenuItem value="50">50</MenuItem>
                  <MenuItem value="100">100</MenuItem>
                  <MenuItem value="200">200</MenuItem>
                  <MenuItem value="500">500</MenuItem>
                </Select>
              </FormControl>
              <Button variant="contained" onClick={() => setAppliedSymbol(symbol)}>
                Cari
              </Button>
              <Button variant="outlined" startIcon={<RefreshOutlinedIcon />} onClick={load}>
                Muat ulang
              </Button>
            </Stack>

            {error && <Alert severity="error">{error}</Alert>}
          </Stack>
        </MainCard>
      </Grid>

      <Grid size={{ xs: 12 }}>
        {loading ? (
          <Box sx={{ display: 'flex', justifyContent: 'center', py: 6 }}>
            <CircularProgress />
          </Box>
        ) : signals.length === 0 ? (
          <MainCard>
            <Typography color="text.secondary">Tidak ada signal untuk filter ini.</Typography>
          </MainCard>
        ) : (
          <Grid container spacing={2}>
            {signals.map((sig) => (
              <Grid key={sig.id} size={{ xs: 12, md: 6, xl: 4 }}>
                <Card variant="outlined" sx={{ height: '100%' }}>
                  <CardActionArea onClick={() => navigate(`/admin/signals/${sig.id}`)} sx={{ p: 2, height: '100%' }}>
                    <Stack spacing={1.5}>
                      <Stack direction="row" justifyContent="space-between" alignItems="center" spacing={1}>
                        <Typography variant="subtitle1" fontWeight={700}>
                          {sig.code}
                        </Typography>
                        <Stack direction="row" spacing={0.5}>
                          {signalStatusChip(sig.status)}
                          {outcomeChip(sig)}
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
                      <Grid container spacing={1}>
                        {[
                          ['Entry', sig.price],
                          ['TP', sig.tp],
                          ['SL', sig.sl],
                          ['RR', sig.rr],
                          ...(sig.result_status
                            ? [
                                ['Exit', sig.exit_price !== undefined && sig.exit_price !== null ? formatPrice(sig.exit_price) : '-'],
                                ['Pips', sig.pips !== undefined && sig.pips !== null ? formatPips(sig.pips) : '-']
                              ]
                            : [])
                        ].map(([label, val]) => (
                          <Grid key={label} size={{ xs: 6, sm: 3 }}>
                            <Typography variant="caption" color="text.secondary">
                              {label}
                            </Typography>
                            <Typography variant="body2" fontWeight={600}>
                              {label === 'RR' ? Number(val).toFixed(2) : formatPrice(val)}
                            </Typography>
                          </Grid>
                        ))}
                      </Grid>
                      <Stack direction="row" justifyContent="space-between" alignItems="center">
                        <Typography variant="caption" color="text.secondary">
                          v{sig.version} · {formatDate(sig.published_at || sig.created_at)}
                        </Typography>
                        {(sig.status === 'draft' || sig.status === 'active') && (
                          <Button
                            size="small"
                            color="error"
                            startIcon={<CancelOutlinedIcon />}
                            disabled={busyId === sig.id}
                            onClick={(e) => handleCancel(e, sig)}
                          >
                            Cancel
                          </Button>
                        )}
                      </Stack>
                    </Stack>
                  </CardActionArea>
                </Card>
              </Grid>
            ))}
          </Grid>
        )}
      </Grid>
    </Grid>
  );
}
