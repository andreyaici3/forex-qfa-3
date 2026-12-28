import { useCallback, useEffect, useState } from 'react';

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

import SyncOutlinedIcon from '@mui/icons-material/SyncOutlined';

import MainCard from 'ui-component/cards/MainCard';
import PositionLogsDialog from 'ui-component/PositionLogsDialog';
import { bridgeApi, mt5Api, positionsApi } from 'api/client';

const statusColors = {
  pending: 'default',
  open: 'info',
  tp: 'success',
  sl: 'error',
  cancelled: 'warning',
  failed: 'error'
};

function fmt(v) {
  if (v === undefined || v === null) return '-';
  const n = Number(v);
  return Number.isNaN(n) ? String(v) : n.toLocaleString('id-ID', { maximumFractionDigits: 6 });
}

function formatDate(v) {
  return v ? new Date(v).toLocaleString('id-ID') : '-';
}

function fmtPips(v) {
  if (v === undefined || v === null) return '-';
  const n = Number(v);
  if (Number.isNaN(n)) return String(v);
  return `${n > 0 ? '+' : ''}${n.toLocaleString('id-ID', { maximumFractionDigits: 2 })}`;
}

export default function Positions() {
  const [accounts, setAccounts] = useState([]);
  const [accountId, setAccountId] = useState('');
  const [positions, setPositions] = useState([]);
  const [bridgeStatus, setBridgeStatus] = useState(null);
  const [bridgeLoading, setBridgeLoading] = useState(false);
  const [loading, setLoading] = useState(true);
  const [loadingPos, setLoadingPos] = useState(false);
  const [error, setError] = useState('');
  const [logOpen, setLogOpen] = useState(false);
  const [logPos, setLogPos] = useState(null);
  const [logs, setLogs] = useState([]);
  const [logLoading, setLogLoading] = useState(false);
  const [logError, setLogError] = useState('');
  const [reconcileBusy, setReconcileBusy] = useState(false);
  const [reconcilingPos, setReconcilingPos] = useState('');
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

  const loadPositions = useCallback(async () => {
    if (!accountId) {
      setPositions([]);
      return;
    }
    setLoadingPos(true);
    setError('');
    try {
      const data = await positionsApi.byAccount(accountId);
      setPositions(data?.positions || []);
    } catch (err) {
      setError(err.message || 'Gagal memuat riwayat posisi');
    } finally {
      setLoadingPos(false);
    }
  }, [accountId]);

  const loadBridgeStatus = useCallback(async () => {
    if (!accountId) {
      setBridgeStatus(null);
      return;
    }
    setBridgeLoading(true);
    try {
      const data = await bridgeApi.memberStatus(accountId);
      setBridgeStatus(data);
    } catch {
      setBridgeStatus(null);
    } finally {
      setBridgeLoading(false);
    }
  }, [accountId]);

  useEffect(() => {
    loadPositions();
    loadBridgeStatus();
  }, [loadPositions, loadBridgeStatus]);

  const handleReconcile = async () => {
    if (!accountId) return;
    setReconcileBusy(true);
    setError('');
    setSuccess('');
    try {
      const data = await positionsApi.reconcile(accountId);
      const unmatched = data?.unmatched_positions ? `, ${data.unmatched_positions} belum cocok dengan history deal bridge` : '';
      setSuccess(
        `Reconcile selesai: ${data?.synced_positions ?? 0} posisi tersinkron, ${data?.reconciled_positions ?? 0} posisi dilengkapi close/profit${unmatched}.`
      );
      await loadPositions();
      await loadBridgeStatus();
    } catch (err) {
      setError(err.message || 'Gagal reconcile bridge');
    } finally {
      setReconcileBusy(false);
    }
  };

  const syncPosition = async (pos) => {
    setReconcilingPos(pos.id);
    setError('');
    setSuccess('');
    try {
      const data = await positionsApi.reconcilePosition(accountId, pos.id);
      const unmatched = data?.unmatched_positions ? ' Belum cocok dengan history deal bridge.' : '';
      setSuccess(
        `Sync posisi ${pos.signal_code}: ${data?.synced_positions ?? 0} tersinkron, ${data?.reconciled_positions ?? 0} dilengkapi close/profit.${unmatched}`
      );
      await loadPositions();
      await loadBridgeStatus();
    } catch (err) {
      setError(err.message || 'Gagal sync posisi');
    } finally {
      setReconcilingPos('');
    }
  };

  const openLogs = async (pos) => {
    setLogPos(pos);
    setLogOpen(true);
    setLogs([]);
    setLogError('');
    setLogLoading(true);
    try {
      const data = await positionsApi.logs(accountId, pos.id);
      setLogs(data?.logs || []);
    } catch (err) {
      setLogError(err.message || 'Gagal memuat log bridge posisi');
    } finally {
      setLogLoading(false);
    }
  };

  const summary = positions.reduce(
    (acc, p) => {
      acc.total += 1;
      if (p.status === 'open') acc.open += 1;
      if (p.status === 'pending') acc.pending += 1;
      if (p.status === 'tp') acc.tp += 1;
      if (p.status === 'sl') acc.sl += 1;
      if (p.profit !== null && p.profit !== undefined) acc.profit += Number(p.profit);
      if (p.pips !== null && p.pips !== undefined) acc.pips += Number(p.pips);
      return acc;
    },
    { total: 0, open: 0, pending: 0, tp: 0, sl: 0, profit: 0, pips: 0 }
  );

  if (loading) {
    return (
      <Box sx={{ display: 'flex', justifyContent: 'center', py: 6 }}>
        <CircularProgress />
      </Box>
    );
  }

  return (
    <Stack spacing={2}>
      <MainCard title="Riwayat Posisi per Akun MT5">
        <Stack spacing={2}>
          {error && <Alert severity="error">{error}</Alert>}
          {success && <Alert severity="success">{success}</Alert>}
          {accounts.length === 0 ? (
            <Alert severity="info">Belum ada akun MT5. Tambahkan akun terlebih dahulu di menu Akun MT5.</Alert>
          ) : (
            <FormControl size="small" sx={{ minWidth: 280, maxWidth: 420 }}>
              <InputLabel id="pos-account">Akun MT5</InputLabel>
              <Select labelId="pos-account" label="Akun MT5" value={accountId} onChange={(e) => setAccountId(e.target.value)}>
                {accounts.map((a) => (
                  <MenuItem key={a.id} value={a.id}>
                    {a.name || a.label || a.login} — {a.login} ({a.broker || a.server || '-'})
                  </MenuItem>
                ))}
              </Select>
            </FormControl>
          )}
        </Stack>
      </MainCard>

      {accounts.length > 0 && (
        <MainCard
          title="Status Bridge Akun"
          secondary={
            <Button size="small" variant="outlined" onClick={loadBridgeStatus} disabled={bridgeLoading}>
              {bridgeLoading ? 'Mengecek...' : 'Refresh Status'}
            </Button>
          }
        >
          <Stack spacing={1.5}>
            {!bridgeStatus ? (
              <Alert severity="info">Status bridge belum tersedia untuk akun ini.</Alert>
            ) : (
              <>
                {!bridgeStatus.bridge_configured ? (
                  <Alert severity="warning">Bridge belum diatur admin untuk akun ini. Hubungi admin untuk konfigurasi host, port, dan API key.</Alert>
                ) : bridgeStatus.bridge_online === true ? (
                  <Alert severity="success">Bridge terhubung dan merespons health check.</Alert>
                ) : bridgeStatus.bridge_online === false ? (
                  <Alert severity="error">
                    Bridge tidak dapat dihubungi{bridgeStatus.health_error ? `: ${bridgeStatus.health_error}` : '.'}
                  </Alert>
                ) : (
                  <Alert severity="info">Status koneksi bridge belum dicek.</Alert>
                )}
                <Stack direction="row" spacing={1} flexWrap="wrap" useFlexGap>
                  <Chip
                    size="small"
                    label={bridgeStatus.bridge_configured ? `Bridge ${bridgeStatus.bridge_host}:${bridgeStatus.bridge_port}` : 'Bridge belum diatur'}
                    color={bridgeStatus.bridge_configured ? 'primary' : 'default'}
                    variant="outlined"
                  />
                  <Chip size="small" label={`MT5 Port ${bridgeStatus.mt5_port || '-'}`} variant="outlined" />
                  <Chip
                    size="small"
                    label={bridgeStatus.is_active ? 'Lisensi aktif' : 'Lisensi tidak aktif'}
                    color={bridgeStatus.is_active ? 'success' : 'warning'}
                  />
                  {bridgeStatus.stats && (
                    <>
                      <Chip size="small" label={`Pending ${bridgeStatus.stats.pending_positions || 0}`} variant="outlined" />
                      <Chip size="small" label={`Open ${bridgeStatus.stats.open_positions || 0}`} color="info" variant="outlined" />
                      <Chip size="small" label={`TP ${bridgeStatus.stats.closed_win_positions || 0}`} color="success" variant="outlined" />
                      <Chip size="small" label={`SL ${bridgeStatus.stats.closed_lose_positions || 0}`} color="error" variant="outlined" />
                      <Chip size="small" label={`Failed ${bridgeStatus.stats.failed_positions || 0}`} color="error" variant="outlined" />
                      <Chip size="small" label={`Queued cmd ${bridgeStatus.stats.queued_commands || 0}`} variant="outlined" />
                    </>
                  )}
                </Stack>
              </>
            )}
          </Stack>
        </MainCard>
      )}

      {accounts.length > 0 && (
        <>
          <Grid container spacing={2}>
            {[
              ['Total Posisi', summary.total, undefined],
              ['Open', summary.open, 'info.main'],
              ['Pending', summary.pending, undefined],
              ['TP', summary.tp, 'success.main'],
              ['SL', summary.sl, 'error.main'],
              ['Total Profit', fmt(summary.profit), summary.profit >= 0 ? 'success.main' : 'error.main'],
              ['Total Pips', fmtPips(summary.pips), summary.pips >= 0 ? 'success.main' : 'error.main']
            ].map(([label, value, color]) => (
              <Grid key={label} size={{ xs: 6, sm: 4, md: 2 }}>
                <Card variant="outlined" sx={{ height: '100%' }}>
                  <Box sx={{ p: 2 }}>
                    <Typography variant="caption" color="text.secondary" sx={{ textTransform: 'uppercase', letterSpacing: 0.5 }}>
                      {label}
                    </Typography>
                    <Typography variant="h4" sx={{ mt: 0.5, color }}>
                      {value}
                    </Typography>
                  </Box>
                </Card>
              </Grid>
            ))}
          </Grid>

          <MainCard
            title="Daftar Posisi"
            secondary={
              <Stack direction="row" spacing={1} alignItems="center" flexWrap="wrap" useFlexGap>
                <Typography variant="caption" color="text.secondary">
                  Profit posisi open diambil live dari bridge saat halaman dimuat
                </Typography>
                <Button
                  size="small"
                  variant="contained"
                  startIcon={<SyncOutlinedIcon />}
                  disabled={!accountId || reconcileBusy}
                  onClick={handleReconcile}
                >
                  {reconcileBusy ? 'Reconcile...' : 'Reconcile'}
                </Button>
              </Stack>
            }
          >
            {loadingPos ? (
              <Box sx={{ display: 'flex', justifyContent: 'center', py: 4 }}>
                <CircularProgress />
              </Box>
            ) : positions.length === 0 ? (
              <Typography color="text.secondary">Belum ada riwayat posisi untuk akun ini.</Typography>
            ) : (
              <TableContainer>
                <Table size="small">
                  <TableHead>
                    <TableRow>
                      <TableCell>Signal</TableCell>
                      <TableCell>Symbol</TableCell>
                      <TableCell>Arah</TableCell>
                      <TableCell>Status</TableCell>
                      <TableCell>Ticket</TableCell>
                      <TableCell align="right">Volume</TableCell>
                      <TableCell align="right">Entry</TableCell>
                      <TableCell align="right">TP</TableCell>
                      <TableCell align="right">SL</TableCell>
                      <TableCell align="right">Open</TableCell>
                      <TableCell align="right">Close</TableCell>
                      <TableCell align="right">Pips</TableCell>
                      <TableCell align="right">Profit</TableCell>
                      <TableCell>Waktu</TableCell>
                      <TableCell align="right">Aksi</TableCell>
                    </TableRow>
                  </TableHead>
                  <TableBody>
                    {positions.map((p) => (
                      <TableRow key={p.id} hover>
                        <TableCell>{p.signal_code}</TableCell>
                        <TableCell>{p.symbol}</TableCell>
                        <TableCell>
                          <Chip
                            size="small"
                            label={p.direction?.toUpperCase()}
                            color={p.direction === 'buy' ? 'success' : 'error'}
                            variant="outlined"
                          />
                        </TableCell>
                        <TableCell>
                          <Chip size="small" label={p.status} color={statusColors[p.status] || 'default'} />
                        </TableCell>
                        <TableCell>{p.ticket ?? '-'}</TableCell>
                        <TableCell align="right">{fmt(p.volume)}</TableCell>
                        <TableCell align="right">{fmt(p.requested_price)}</TableCell>
                        <TableCell align="right">{fmt(p.requested_tp)}</TableCell>
                        <TableCell align="right">{fmt(p.requested_sl)}</TableCell>
                        <TableCell align="right">{fmt(p.open_price)}</TableCell>
                        <TableCell align="right">{fmt(p.close_price)}</TableCell>
                        <TableCell align="right">{fmtPips(p.pips)}</TableCell>
                        <TableCell align="right">{fmt(p.profit)}</TableCell>
                        <TableCell>{formatDate(p.created_at)}</TableCell>
                        <TableCell align="right">
                          <Stack direction="row" spacing={0.5} justifyContent="flex-end">
                            <Button
                              size="small"
                              variant="outlined"
                              color="warning"
                              startIcon={<SyncOutlinedIcon />}
                              disabled={reconcilingPos === p.id}
                              onClick={() => syncPosition(p)}
                            >
                              {reconcilingPos === p.id ? 'Sync...' : 'Sync'}
                            </Button>
                            <Button size="small" variant="outlined" onClick={() => openLogs(p)}>
                              Log Bridge
                            </Button>
                          </Stack>
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </TableContainer>
            )}
          </MainCard>
        </>
      )}

      <PositionLogsDialog
        open={logOpen}
        onClose={() => setLogOpen(false)}
        title={logPos ? `${logPos.signal_code} — ${logPos.symbol} (${logPos.account_label || ''})` : ''}
        logs={logs}
        loading={logLoading}
        error={logError}
        simple
      />
    </Stack>
  );
}
