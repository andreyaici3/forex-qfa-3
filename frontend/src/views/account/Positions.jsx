import { useCallback, useEffect, useMemo, useState } from 'react';

import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import Chip from '@mui/material/Chip';
import CircularProgress from '@mui/material/CircularProgress';
import FormControl from '@mui/material/FormControl';
import Grid from '@mui/material/Grid';
import InputLabel from '@mui/material/InputLabel';
import MenuItem from '@mui/material/MenuItem';
import Select from '@mui/material/Select';
import Stack from '@mui/material/Stack';
import Table from '@mui/material/Table';
import TableBody from '@mui/material/TableBody';
import TableCell from '@mui/material/TableCell';
import TableContainer from '@mui/material/TableContainer';
import TableHead from '@mui/material/TableHead';
import TableRow from '@mui/material/TableRow';
import Typography from '@mui/material/Typography';

import RefreshOutlinedIcon from '@mui/icons-material/RefreshOutlined';
import SyncOutlinedIcon from '@mui/icons-material/SyncOutlined';

import MainCard from 'ui-component/cards/MainCard';
import { mt5Api, positionsApi, subscribeSignalStream } from 'api/client';

const statusColors = {
  pending: 'default',
  open: 'info',
  closed: 'success',
  cancelled: 'warning',
  failed: 'error'
};

function statusLabel(p) {
  if (p.status === 'pending') {
    return String(p.order_type || '').includes('LIMIT') || String(p.order_type || '').includes('STOP')
      ? 'Pending Order'
      : 'Menunggu Open';
  }
  if (p.status === 'open') return 'Open (Posisi)';
  if (p.status === 'closed') return 'Closed';
  if (p.status === 'cancelled') return 'Cancelled';
  if (p.status === 'failed') return 'Failed';
  return p.status || '-';
}

const reasonColors = {
  tp: 'success',
  sl: 'error',
  opposite: 'warning',
  full_tp: 'success',
  broker: 'default'
};

function fmt(v, digits = 2) {
  if (v === undefined || v === null || v === '') return '-';
  const n = Number(v);
  if (Number.isNaN(n)) return String(v);
  return n.toLocaleString('id-ID', { minimumFractionDigits: digits, maximumFractionDigits: digits });
}

function fmtPrice(v) {
  if (v === undefined || v === null || v === '') return '-';
  const n = Number(v);
  return Number.isNaN(n) ? String(v) : n.toLocaleString('id-ID', { maximumFractionDigits: 5 });
}

function fmtSigned(v, digits = 2) {
  if (v === undefined || v === null || v === '') return '-';
  const n = Number(v);
  if (Number.isNaN(n)) return String(v);
  return `${n > 0 ? '+' : ''}${n.toLocaleString('id-ID', { minimumFractionDigits: digits, maximumFractionDigits: digits })}`;
}

function fmtPips(v) {
  if (v === undefined || v === null) return '-';
  const n = Number(v);
  if (Number.isNaN(n)) return String(v);
  return `${n > 0 ? '+' : ''}${n.toLocaleString('id-ID', { maximumFractionDigits: 2 })}`;
}

function formatDate(v) {
  return v ? new Date(v).toLocaleString('id-ID') : '-';
}

function profitOf(p) {
  if (p.status === 'closed') return p.net_profit ?? p.profit;
  if (p.status === 'open') return p.running_profit ?? p.net_profit ?? p.profit;
  return null;
}

function StatCard({ label, value, sub, color }) {
  return (
    <Card variant="outlined" sx={{ height: '100%' }}>
      <Box sx={{ p: 2 }}>
        <Typography variant="caption" color="text.secondary" sx={{ textTransform: 'uppercase', letterSpacing: 0.5 }}>
          {label}
        </Typography>
        <Typography variant="h4" sx={{ mt: 0.5, color }}>
          {value}
        </Typography>
        {sub && (
          <Typography variant="caption" color="text.secondary" component="div" sx={{ mt: 0.5 }}>
            {sub}
          </Typography>
        )}
      </Box>
    </Card>
  );
}

export default function Positions() {
  const [accounts, setAccounts] = useState([]);
  const [accountId, setAccountId] = useState('');
  const [history, setHistory] = useState(null);
  const [loading, setLoading] = useState(true);
  const [loadingPos, setLoadingPos] = useState(false);
  const [refreshing, setRefreshing] = useState(false);
  const [streamStatus, setStreamStatus] = useState('connecting');
  const [reconcileBusy, setReconcileBusy] = useState(false);
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');

  const loadAccounts = useCallback(async () => {
    setError('');
    try {
      const data = await mt5Api.list();
      const list = Array.isArray(data) ? data : data?.accounts || [];
      setAccounts(list);
      if (list.length) setAccountId(list[0].id);
    } catch (err) {
      setError(err.message || 'Gagal memuat akun MT5');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    loadAccounts();
  }, [loadAccounts]);

  const loadHistory = useCallback(
    async (id, silent = false) => {
      if (!id) {
        setHistory(null);
        return;
      }
      if (silent) setRefreshing(true);
      else setLoadingPos(true);
      if (!silent) setError('');
      try {
        const data = await positionsApi.byAccount(id, { limit: 200 });
        setHistory(data);
        if (!silent) setError('');
      } catch (err) {
        if (!silent) setError(err.message || 'Gagal memuat riwayat posisi');
      } finally {
        setLoadingPos(false);
        setRefreshing(false);
      }
    },
    []
  );

  useEffect(() => {
    setSuccess('');
    if (!accountId) {
      setHistory(null);
      return undefined;
    }
    setLoadingPos(true);
    setStreamStatus('connecting');
    const stop = subscribeSignalStream(
      `/api/v1/me/mt5-accounts/${accountId}/positions/stream?limit=200`,
      (evt) => {
        if (evt.event === 'history') {
          setHistory(evt.data);
          setError('');
          setLoadingPos(false);
          setRefreshing(false);
        } else if (evt.event === 'stream_error') {
          setError(evt.data?.message || 'Gagal memproses riwayat posisi');
        }
      },
      setStreamStatus
    );
    return () => stop();
  }, [accountId]);

  const handleReconcile = async () => {
    if (!accountId) return;
    setReconcileBusy(true);
    setError('');
    setSuccess('');
    try {
      const data = await positionsApi.reconcile(accountId);
      setSuccess(
        `Reconcile selesai: ${data?.synced_positions ?? 0} eksekusi tersinkron, ${data?.reconciled_positions ?? 0} posisi closed dilengkapi profit, ${data?.unmatched_positions ?? 0} belum cocok dengan history deal bridge.`
      );
      await loadHistory(accountId, true);
    } catch (err) {
      setError(err.message || 'Gagal reconcile posisi ke bridge');
    } finally {
      setReconcileBusy(false);
    }
  };

  const positions = history?.positions || [];
  const summary = history?.summary || {};
  const account = history?.account;
  const growth = history?.growth || {};
  const currency = account?.currency || '';

  const closedProfitRows = useMemo(
    () => positions.filter((p) => p.status === 'closed' && (p.net_profit !== null || p.profit !== null)),
    [positions]
  );

  if (loading) {
    return (
      <Box sx={{ display: 'flex', justifyContent: 'center', py: 6 }}>
        <CircularProgress />
      </Box>
    );
  }

  const realizedProfit = Number(summary.realized_profit || 0);
  const divergent = Number(summary.signal_tp_but_loss_count || 0);
  const signalTPClosed = Number(summary.signal_tp_closed_count || 0);

  return (
    <Stack spacing={2}>
      <MainCard
        title="Riwayat Posisi & Pertumbuhan Akun"
        secondary={
          <Stack direction="row" spacing={1} alignItems="center">
            <Chip
              size="small"
              label={streamStatus === 'connected' ? 'Realtime aktif' : streamStatus === 'reconnecting' ? 'Menyambung ulang...' : 'Menyambung...'}
              color={streamStatus === 'connected' ? 'success' : 'default'}
              variant="outlined"
            />
            <Button
              size="small"
              variant="outlined"
              startIcon={refreshing ? <CircularProgress size={14} /> : <RefreshOutlinedIcon />}
              onClick={() => loadHistory(accountId, false)}
              disabled={!accountId || loadingPos || refreshing}
            >
              Refresh
            </Button>
            <Button
              size="small"
              variant="contained"
              startIcon={reconcileBusy ? <CircularProgress size={14} color="inherit" /> : <SyncOutlinedIcon />}
              onClick={handleReconcile}
              disabled={!accountId || reconcileBusy}
            >
              {reconcileBusy ? 'Reconcile...' : 'Reconcile dari Bridge'}
            </Button>
          </Stack>
        }
      >
        <Stack spacing={2}>
          {error && <Alert severity="error">{error}</Alert>}
          {success && <Alert severity="success">{success}</Alert>}
          {accounts.length === 0 ? (
            <Alert severity="info">Belum ada akun MT5. Tambahkan akun terlebih dahulu di menu Akun MT5.</Alert>
          ) : (
            <FormControl size="small" sx={{ minWidth: 280, maxWidth: 480 }}>
              <InputLabel id="pos-account">Akun MT5</InputLabel>
              <Select labelId="pos-account" label="Akun MT5" value={accountId} onChange={(e) => setAccountId(e.target.value)}>
                {accounts.map((a) => (
                  <MenuItem key={a.id} value={a.id}>
                    {a.name || a.label || a.login} — {a.login} ({a.currency || '-'})
                  </MenuItem>
                ))}
              </Select>
            </FormControl>
          )}
          <Alert severity="info">
            Riwayat ini membandingkan <strong>progres TP signal</strong> dengan <strong>hasil nyata akun</strong>. Signal bisa
            mencapai TP berapa pun, tetapi profit akun tetap bergantung pada lot, harga fill/slippage, spread, swap, dan komisi
            broker. Data diperbarui realtime selama halaman ini terbuka.
          </Alert>
          {history?.account_error && (
            <Alert severity="warning">
              Saldo/equity akun belum bisa diambil dari bridge: {history.account_error}. Ringkasan P&L di bawah tetap dihitung
              dari eksekusi yang sudah tersinkron.
            </Alert>
          )}
        </Stack>
      </MainCard>

      {accounts.length > 0 && history && (
        <>
          <Grid container spacing={2}>
            <Grid size={{ xs: 6, sm: 4, md: 3 }}>
              <StatCard
                label="Balance Akun"
                value={account ? `${fmt(account.balance)} ${currency}` : '-'}
                sub={account ? `Equity ${fmt(account.equity)} ${currency}` : 'Bridge belum mengembalikan data akun'}
              />
            </Grid>
            <Grid size={{ xs: 6, sm: 4, md: 3 }}>
              <StatCard
                label="Realized P/L (Closed)"
                value={summary.total ? `${fmtSigned(realizedProfit)} ${currency}` : '-'}
                sub={`${summary.closed || 0} posisi closed · ${summary.wins || 0} win / ${summary.losses || 0} loss`}
                color={realizedProfit >= 0 ? 'success.main' : 'error.main'}
              />
            </Grid>
            <Grid size={{ xs: 6, sm: 4, md: 3 }}>
              <StatCard
                label="Floating P/L"
                value={account ? `${fmtSigned(account.floating_profit)} ${currency}` : '-'}
                sub={`Open running ${fmtSigned(growth.open_running_profit ?? summary.open_running_profit)} ${currency}`}
                color={Number(account?.floating_profit || 0) >= 0 ? 'success.main' : 'error.main'}
              />
            </Grid>
            <Grid size={{ xs: 6, sm: 4, md: 3 }}>
              <StatCard
                label="Growth (Estimasi)"
                value={growth.account_available ? `${fmtSigned(growth.growth_percent)}%` : '-'}
                sub={
                  growth.account_available
                    ? `Saldo awal est. ${fmt(growth.estimated_initial_balance)} · Growth ${fmtSigned(growth.growth_amount)} ${currency}`
                    : 'Butuh data balance bridge'
                }
                color={Number(growth.growth_percent || 0) >= 0 ? 'success.main' : 'error.main'}
              />
            </Grid>
            <Grid size={{ xs: 6, sm: 4, md: 3 }}>
              <StatCard
                label="Win Rate"
                value={`${fmt(summary.win_rate || 0, 1)}%`}
                sub={`${summary.wins || 0} win / ${(summary.wins || 0) + (summary.losses || 0)} closed ber-profit`}
              />
            </Grid>
            <Grid size={{ xs: 6, sm: 4, md: 3 }}>
              <StatCard
                label="Eksekusi Aktif"
                value={`${summary.open || 0} / ${summary.pending || 0}`}
                sub="Open / Pending order"
                color="info.main"
              />
            </Grid>
            <Grid size={{ xs: 6, sm: 4, md: 3 }}>
              <StatCard
                label="Closed dengan Sinyal TP"
                value={signalTPClosed}
                sub="Posisi closed yang signal-nya sudah hit TP minimal sekali"
              />
            </Grid>
            <Grid size={{ xs: 6, sm: 4, md: 3 }}>
              <StatCard
                label="Sinyal TP tapi Akun Minus"
                value={divergent}
                sub="Perlu evaluasi lot/spread/swap/TP strategy"
                color={divergent > 0 ? 'error.main' : 'success.main'}
              />
            </Grid>
          </Grid>

          {divergent > 0 && (
            <Alert severity="warning">
              Ada <strong>{divergent}</strong> posisi closed yang signal-nya sudah mencapai TP, tetapi hasil akhir akun negatif.
              Cek lot, spread, slippage entry, swap/komisi, atau apakah TP strategy terlalu dekat/dipotong trailing/opposite close
              sebelum sinyal mencapai target penuh.
            </Alert>
          )}

          <MainCard
            title={`Daftar Riwayat Posisi (${positions.length})`}
            secondary={
              <Typography variant="caption" color="text.secondary">
                Signal TP = progres sinyal · Profit = hasil nyata eksekusi akun
              </Typography>
            }
          >
            {loadingPos ? (
              <Box sx={{ display: 'flex', justifyContent: 'center', py: 4 }}>
                <CircularProgress />
              </Box>
            ) : positions.length === 0 ? (
              <Typography color="text.secondary">Belum ada riwayat eksekusi untuk akun ini.</Typography>
            ) : (
              <TableContainer>
                <Table size="small" sx={{ minWidth: 1200 }}>
                  <TableHead>
                    <TableRow>
                      <TableCell>Waktu</TableCell>
                      <TableCell>Symbol</TableCell>
                      <TableCell>Arah</TableCell>
                      <TableCell>Signal TP</TableCell>
                      <TableCell>Status</TableCell>
                      <TableCell>Order</TableCell>
                      <TableCell align="right">Volume</TableCell>
                      <TableCell align="right">Entry / Limit</TableCell>
                      <TableCell align="right">TP / SL</TableCell>
                      <TableCell align="right">Close</TableCell>
                      <TableCell align="right">Profit Akun</TableCell>
                      <TableCell>Reason</TableCell>
                    </TableRow>
                  </TableHead>
                  <TableBody>
                    {positions.map((p) => {
                      const profit = profitOf(p);
                      const signalTP = p.signal_target_count > 0
                        ? `${p.signal_hit_tp_count}/${p.signal_target_count}`
                        : `${p.signal_hit_tp_count}`;
                      return (
                        <TableRow key={p.id} hover>
                          <TableCell>
                            <Typography variant="body2">{formatDate(p.created_at)}</Typography>
                            {p.closed_at && (
                              <Typography variant="caption" color="text.secondary" display="block">
                                Close {formatDate(p.closed_at)}
                              </Typography>
                            )}
                          </TableCell>
                          <TableCell>
                            <Typography variant="body2" fontWeight={600}>
                              {p.symbol}
                            </Typography>
                            <Typography variant="caption" color="text.secondary">
                              {p.broker_symbol}
                            </Typography>
                          </TableCell>
                          <TableCell>
                            <Chip
                              size="small"
                              label={String(p.direction || '-').toUpperCase()}
                              color={p.direction === 'buy' ? 'success' : 'error'}
                              variant="outlined"
                            />
                          </TableCell>
                          <TableCell>
                            <Typography variant="body2">
                              TP {signalTP} · {fmtPips(p.signal_total_pips)} pips
                            </Typography>
                            <Typography variant="caption" color="text.secondary">
                              Signal {p.signal_status}
                              {p.signal_close_reason ? ` (${p.signal_close_reason})` : ''}
                            </Typography>
                          </TableCell>
                          <TableCell>
                            <Chip
                              size="small"
                              label={statusLabel(p)}
                              color={statusColors[p.status] || 'default'}
                              title={`status eksekusi: ${p.status}`}
                            />
                            {p.last_error && (
                              <Typography variant="caption" color="error.main" display="block" sx={{ maxWidth: 180 }} noWrap title={p.last_error}>
                                {p.last_error}
                              </Typography>
                            )}
                          </TableCell>
                          <TableCell>
                            <Typography variant="body2">{p.entry_mode || '-'}</Typography>
                            <Typography variant="caption" color="text.secondary">
                              {p.order_type} · #{p.position_ticket || p.ticket || '-'}
                            </Typography>
                          </TableCell>
                          <TableCell align="right">{fmt(p.volume, 2)}</TableCell>
                          <TableCell align="right">
                            {fmtPrice(p.open_price ?? p.requested_price)}
                            {p.status === 'pending' && p.requested_price !== null && p.requested_price !== undefined && (
                              <Typography variant="caption" color="text.secondary" display="block">
                                limit
                              </Typography>
                            )}
                          </TableCell>
                          <TableCell align="right">
                            <Typography variant="body2">{fmtPrice(p.tp)}</Typography>
                            <Typography variant="caption" color="text.secondary">
                              SL {fmtPrice(p.sl)}
                            </Typography>
                          </TableCell>
                          <TableCell align="right">{fmtPrice(p.close_price)}</TableCell>
                          <TableCell align="right">
                            <Typography
                              variant="body2"
                              fontWeight={700}
                              color={profit === null || profit === undefined ? 'text.secondary' : Number(profit) >= 0 ? 'success.main' : 'error.main'}
                            >
                              {fmtSigned(profit)}
                            </Typography>
                            {p.status === 'open' && (
                              <Typography variant="caption" color="text.secondary">
                                floating
                              </Typography>
                            )}
                          </TableCell>
                          <TableCell>
                            {p.close_reason ? (
                              <Chip
                                size="small"
                                label={p.close_reason}
                                color={reasonColors[p.close_reason] || 'default'}
                                variant="outlined"
                              />
                            ) : (
                              '-'
                            )}
                          </TableCell>
                        </TableRow>
                      );
                    })}
                  </TableBody>
                </Table>
              </TableContainer>
            )}
            {closedProfitRows.length > 0 && (
              <Typography variant="caption" color="text.secondary" component="div" sx={{ mt: 1.5 }}>
                Growth dihitung dari total realized P/L posisi closed terhadap estimasi saldo awal (balance saat ini − realized
                P/L). Angka ini estimasi karena mutasi deposit/withdrawal dan posisi di luar sistem tidak tercatat.
              </Typography>
            )}
          </MainCard>
        </>
      )}
    </Stack>
  );
}
