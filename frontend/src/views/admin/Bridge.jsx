import { useCallback, useEffect, useState } from 'react';

import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import Chip from '@mui/material/Chip';
import CircularProgress from '@mui/material/CircularProgress';
import Dialog from '@mui/material/Dialog';
import DialogContent from '@mui/material/DialogContent';
import DialogTitle from '@mui/material/DialogTitle';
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

import AccountTreeOutlinedIcon from '@mui/icons-material/AccountTreeOutlined';
import RefreshOutlinedIcon from '@mui/icons-material/RefreshOutlined';
import ReplayOutlinedIcon from '@mui/icons-material/ReplayOutlined';
import SyncOutlinedIcon from '@mui/icons-material/SyncOutlined';

import MainCard from 'ui-component/cards/MainCard';
import PositionLogsDialog from 'ui-component/PositionLogsDialog';
import { adminPositionsApi, bridgeApi, mt5Api } from 'api/client';

const cmdStatusColor = { queued: 'warning', sent: 'info', done: 'success', failed: 'error' };
const posStatusColor = { pending: 'default', open: 'info', tp: 'success', sl: 'error', cancelled: 'warning', failed: 'error' };

function fmt(v) {
  if (v === undefined || v === null) return '-';
  const n = Number(v);
  return Number.isNaN(n) ? String(v) : n.toLocaleString('id-ID', { maximumFractionDigits: 6 });
}
function formatDate(v) {
  return v ? new Date(v).toLocaleString('id-ID') : '-';
}

function prettyJsonText(v) {
  if (v === undefined || v === null || v === '') return '';
  if (typeof v === 'string') {
    try {
      return JSON.stringify(JSON.parse(v), null, 2);
    } catch {
      return v;
    }
  }
  return JSON.stringify(v, null, 2);
}

function payloadSummary(p) {
  if (!p) return '-';
  const parts = [];
  if (p.symbol) parts.push(p.symbol);
  if (p.broker_symbol) parts.push(`-> ${p.broker_symbol}`);
  if (p.order_type) parts.push(`${p.direction || ''} ${p.order_type}`.trim());
  if (p.volume !== undefined) parts.push(`lot ${p.volume}`);
  if (p.price !== undefined) parts.push(`entry ${p.price}`);
  return parts.join(' · ') || '-';
}

export default function AdminBridge() {
  const [commands, setCommands] = useState([]);
  const [positions, setPositions] = useState([]);
  const [accounts, setAccounts] = useState([]);
  const [statusFilter, setStatusFilter] = useState('all');
  const [accountFilter, setAccountFilter] = useState('');
  const [syncAccount, setSyncAccount] = useState('');
  const [loading, setLoading] = useState(true);
  const [loadingPos, setLoadingPos] = useState(true);
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');
  const [busy, setBusy] = useState('');
  const [detail, setDetail] = useState(null);
  const [logOpen, setLogOpen] = useState(false);
  const [logPos, setLogPos] = useState(null);
  const [logs, setLogs] = useState([]);
  const [logLoading, setLogLoading] = useState(false);
  const [logError, setLogError] = useState('');

  const loadCommands = useCallback(async () => {
    setError('');
    try {
      const params = { limit: 200 };
      if (statusFilter !== 'all') params.status = statusFilter;
      if (accountFilter) params.account_id = accountFilter;
      const data = await bridgeApi.adminCommands(params);
      setCommands(data?.commands || []);
    } catch (err) {
      setError(err.message || 'Gagal memuat bridge commands');
    } finally {
      setLoading(false);
    }
  }, [statusFilter, accountFilter]);

  const loadPositions = useCallback(async (accountId) => {
    setLoadingPos(true);
    try {
      const data = await adminPositionsApi.list(accountId ? { account_id: accountId } : {});
      setPositions(data?.positions || []);
    } catch (err) {
      setError(err.message || 'Gagal memuat posisi');
    } finally {
      setLoadingPos(false);
    }
  }, []);

  const loadAccounts = useCallback(async () => {
    try {
      const data = await mt5Api.adminList();
      const list = data?.accounts || [];
      setAccounts(list);
      if (list.length && !syncAccount) setSyncAccount(list[0].id);
    } catch {
      // optional
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  useEffect(() => {
    loadAccounts();
  }, [loadAccounts]);

  useEffect(() => {
    loadCommands();
  }, [loadCommands]);

  useEffect(() => {
    loadPositions(accountFilter);
  }, [accountFilter, loadPositions]);

  const reloadAll = async () => {
    await Promise.all([loadCommands(), loadPositions(accountFilter)]);
  };

  const retry = async (cmd) => {
    if (!window.confirm(`Retry bridge command ${cmd.action.toUpperCase()} untuk ${cmd.signal_code}?`)) return;
    setBusy(cmd.id);
    setError('');
    setSuccess('');
    try {
      await bridgeApi.adminRetry(cmd.id);
      setSuccess(`Command ${cmd.action} untuk ${cmd.signal_code} di-queue ulang.`);
      await reloadAll();
    } catch (err) {
      setError(err.message || 'Gagal retry command');
    } finally {
      setBusy('');
    }
  };

  const handleSync = async () => {
    if (!syncAccount) return;
    setBusy('sync');
    setError('');
    setSuccess('');
    try {
      const data = await bridgeApi.adminSync(syncAccount);
      setSuccess(`Sync bridge selesai: ${data?.synced_positions ?? 0} posisi diperbarui.`);
      await loadPositions(accountFilter);
      await loadCommands();
    } catch (err) {
      setError(err.message || 'Gagal sync bridge');
    } finally {
      setBusy('');
    }
  };

  const handleReconcile = async () => {
    if (!syncAccount) return;
    setBusy('reconcile');
    setError('');
    setSuccess('');
    try {
      const data = await bridgeApi.adminReconcile(syncAccount);
      const unmatched = data?.unmatched_positions ? `, ${data.unmatched_positions} belum cocok dengan history deal` : '';
      setSuccess(
        `Reconcile selesai: ${data?.synced_positions ?? 0} posisi tersinkron, ${data?.reconciled_positions ?? 0} posisi dilengkapi close/profit${unmatched}.`
      );
      await loadPositions(accountFilter);
      await loadCommands();
    } catch (err) {
      setError(err.message || 'Gagal reconcile bridge');
    } finally {
      setBusy('');
    }
  };

  const reconcilePosition = async (pos) => {
    const key = `pos:${pos.id}`;
    setBusy(key);
    setError('');
    setSuccess('');
    try {
      const data = await adminPositionsApi.reconcilePosition(pos.id);
      const unmatched = data?.unmatched_positions ? ' Belum cocok dengan history deal bridge.' : '';
      setSuccess(
        `Sync posisi ${pos.signal_code}: ${data?.synced_positions ?? 0} tersinkron, ${data?.reconciled_positions ?? 0} dilengkapi close/profit.${unmatched}`
      );
      await loadPositions(accountFilter);
      await loadCommands();
    } catch (err) {
      setError(err.message || 'Gagal sync posisi');
    } finally {
      setBusy('');
    }
  };

  const openLogs = async (pos) => {
    setLogPos(pos);
    setLogOpen(true);
    setLogs([]);
    setLogError('');
    setLogLoading(true);
    try {
      const data = await adminPositionsApi.logs(pos.id);
      setLogs(data?.logs || []);
    } catch (err) {
      setLogError(err.message || 'Gagal memuat log bridge posisi');
    } finally {
      setLogLoading(false);
    }
  };

  const queued = commands.filter((c) => c.status === 'queued').length;
  const failed = commands.filter((c) => c.status === 'failed').length;
  const done = commands.filter((c) => c.status === 'done').length;

  return (
    <Grid container spacing={2}>
      <Grid size={{ xs: 12 }}>
        <MainCard
          title="Bridge MT5 — Outbox & Eksekusi"
          secondary={
            <Button size="small" variant="outlined" startIcon={<RefreshOutlinedIcon />} onClick={reloadAll}>
              Refresh
            </Button>
          }
        >
          <Stack spacing={2}>
            {error && <Alert severity="error">{error}</Alert>}
            {success && <Alert severity="success">{success}</Alert>}
            <Stack direction="row" spacing={1} flexWrap="wrap" useFlexGap>
              <Chip label={`Total command: ${commands.length}`} variant="outlined" size="small" />
              <Chip label={`Queued: ${queued}`} color="warning" variant="outlined" size="small" />
              <Chip label={`Done: ${done}`} color="success" variant="outlined" size="small" />
              <Chip label={`Failed: ${failed}`} color="error" variant="outlined" size="small" />
            </Stack>
            <Stack direction={{ xs: 'column', md: 'row' }} spacing={2}>
              <FormControl size="small" sx={{ minWidth: 160 }}>
                <InputLabel id="bridge-status-filter">Status Command</InputLabel>
                <Select labelId="bridge-status-filter" label="Status Command" value={statusFilter} onChange={(e) => setStatusFilter(e.target.value)}>
                  <MenuItem value="all">Semua status</MenuItem>
                  <MenuItem value="queued">Queued</MenuItem>
                  <MenuItem value="sent">Sent</MenuItem>
                  <MenuItem value="done">Done</MenuItem>
                  <MenuItem value="failed">Failed</MenuItem>
                </Select>
              </FormControl>
              <FormControl size="small" sx={{ minWidth: 240 }}>
                <InputLabel id="bridge-account-filter">Filter Akun</InputLabel>
                <Select labelId="bridge-account-filter" label="Filter Akun" value={accountFilter} onChange={(e) => setAccountFilter(e.target.value)}>
                  <MenuItem value="">Semua akun</MenuItem>
                  {accounts.map((a) => (
                    <MenuItem key={a.id} value={a.id}>
                      {a.label} · {a.user_email || a.login}
                    </MenuItem>
                  ))}
                </Select>
              </FormControl>
              <FormControl size="small" sx={{ minWidth: 240 }}>
                <InputLabel id="bridge-sync-account">Akun untuk Sync</InputLabel>
                <Select labelId="bridge-sync-account" label="Akun untuk Sync" value={syncAccount} onChange={(e) => setSyncAccount(e.target.value)}>
                  {accounts.map((a) => (
                    <MenuItem key={a.id} value={a.id}>
                      {a.label} · {a.login}
                    </MenuItem>
                  ))}
                </Select>
              </FormControl>
              <Button
                variant="outlined"
                startIcon={<SyncOutlinedIcon />}
                disabled={!syncAccount || busy === 'sync'}
                onClick={handleSync}
              >
                {busy === 'sync' ? 'Sync...' : 'Sync Bridge'}
              </Button>
              <Button
                variant="contained"
                color="warning"
                startIcon={<ReplayOutlinedIcon />}
                disabled={!syncAccount || busy === 'reconcile'}
                onClick={handleReconcile}
              >
                {busy === 'reconcile' ? 'Reconcile...' : 'Reconcile'}
              </Button>
            </Stack>
          </Stack>
        </MainCard>
      </Grid>

      <Grid size={{ xs: 12 }}>
        <MainCard title="Daftar Bridge Commands (Outbox)">
          {loading ? (
            <Box sx={{ display: 'flex', justifyContent: 'center', py: 4 }}>
              <CircularProgress />
            </Box>
          ) : commands.length === 0 ? (
            <Typography color="text.secondary">Belum ada command bridge.</Typography>
          ) : (
            <TableContainer>
              <Table size="small">
                <TableHead>
                  <TableRow>
                    <TableCell>Waktu</TableCell>
                    <TableCell>Signal</TableCell>
                    <TableCell>Akun / User</TableCell>
                    <TableCell>Action</TableCell>
                    <TableCell>Status</TableCell>
                    <TableCell align="right">Attempts</TableCell>
                    <TableCell>Payload</TableCell>
                    <TableCell>Error</TableCell>
                    <TableCell align="right">Aksi</TableCell>
                  </TableRow>
                </TableHead>
                <TableBody>
                  {commands.map((c) => (
                    <TableRow key={c.id} hover>
                      <TableCell>{formatDate(c.created_at)}</TableCell>
                      <TableCell>
                        <Typography variant="body2" fontWeight={600}>
                          {c.signal_code}
                        </Typography>
                        <Typography variant="caption" color="text.secondary">
                          {c.symbol} · rev {c.revision}
                        </Typography>
                      </TableCell>
                      <TableCell>
                        <Typography variant="body2">{c.account_label || '-'}</Typography>
                        <Typography variant="caption" color="text.secondary">
                          {c.user_email || '-'}
                        </Typography>
                      </TableCell>
                      <TableCell>
                        <Chip size="small" label={c.action} variant="outlined" />
                      </TableCell>
                      <TableCell>
                        <Chip size="small" label={c.status} color={cmdStatusColor[c.status] || 'default'} />
                      </TableCell>
                      <TableCell align="right">{c.attempts}</TableCell>
                      <TableCell>
                        <Typography variant="caption">{payloadSummary(c.payload)}</Typography>
                      </TableCell>
                      <TableCell sx={{ maxWidth: 240 }}>
                        <Typography variant="caption" color="error" sx={{ wordBreak: 'break-word' }}>
                          {c.last_error || '-'}
                        </Typography>
                      </TableCell>
                      <TableCell align="right">
                        <Stack direction="row" spacing={0.5} justifyContent="flex-end">
                          <Button size="small" onClick={() => setDetail(c)}>
                            Detail
                          </Button>
                          {c.status === 'failed' && (
                            <Button
                              size="small"
                              color="warning"
                              startIcon={<ReplayOutlinedIcon />}
                              disabled={busy === c.id}
                              onClick={() => retry(c)}
                            >
                              Retry
                            </Button>
                          )}
                        </Stack>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </TableContainer>
          )}
        </MainCard>
      </Grid>

      <Grid size={{ xs: 12 }}>
        <MainCard
          title="Posisi Signal Semua Akun"
          secondary={
            <Button size="small" variant="outlined" startIcon={<RefreshOutlinedIcon />} onClick={() => loadPositions(accountFilter)}>
              Refresh
            </Button>
          }
        >
          {loadingPos ? (
            <Box sx={{ display: 'flex', justifyContent: 'center', py: 4 }}>
              <CircularProgress />
            </Box>
          ) : positions.length === 0 ? (
            <Typography color="text.secondary">Belum ada posisi signal.</Typography>
          ) : (
            <TableContainer>
              <Table size="small">
                <TableHead>
                  <TableRow>
                    <TableCell>Waktu</TableCell>
                    <TableCell>Signal</TableCell>
                    <TableCell>Akun</TableCell>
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
                    <TableCell align="right">Profit</TableCell>
                    <TableCell>Error</TableCell>
                    <TableCell align="right">Aksi</TableCell>
                  </TableRow>
                </TableHead>
                <TableBody>
                  {positions.map((p) => (
                    <TableRow key={p.id} hover>
                      <TableCell>{formatDate(p.created_at)}</TableCell>
                      <TableCell>{p.signal_code}</TableCell>
                      <TableCell>{p.account_label || '-'}</TableCell>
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
                        <Chip size="small" label={p.status} color={posStatusColor[p.status] || 'default'} />
                      </TableCell>
                      <TableCell>{p.ticket ?? '-'}</TableCell>
                      <TableCell align="right">{fmt(p.volume)}</TableCell>
                      <TableCell align="right">{fmt(p.requested_price)}</TableCell>
                      <TableCell align="right">{fmt(p.requested_tp)}</TableCell>
                      <TableCell align="right">{fmt(p.requested_sl)}</TableCell>
                      <TableCell align="right">{fmt(p.open_price)}</TableCell>
                      <TableCell align="right">{fmt(p.close_price)}</TableCell>
                      <TableCell align="right">{fmt(p.profit)}</TableCell>
                      <TableCell sx={{ maxWidth: 200 }}>
                        <Typography variant="caption" color="error" sx={{ wordBreak: 'break-word' }}>
                          {p.last_error || '-'}
                        </Typography>
                      </TableCell>
                      <TableCell align="right">
                        <Stack direction="row" spacing={0.5} justifyContent="flex-end">
                          <Button
                            size="small"
                            variant="outlined"
                            color="warning"
                            startIcon={<SyncOutlinedIcon />}
                            disabled={busy === `pos:${p.id}`}
                            onClick={() => reconcilePosition(p)}
                          >
                            {busy === `pos:${p.id}` ? 'Sync...' : 'Sync'}
                          </Button>
                          <Button size="small" variant="outlined" onClick={() => openLogs(p)}>
                            Log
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
      </Grid>

      <Dialog open={Boolean(detail)} onClose={() => setDetail(null)} maxWidth="lg" fullWidth>
        <DialogTitle>
          <Stack direction="row" spacing={1} alignItems="center">
            <AccountTreeOutlinedIcon fontSize="small" />
            <Typography variant="h4">
              {detail?.action} — {detail?.signal_code}
            </Typography>
          </Stack>
        </DialogTitle>
        <DialogContent dividers>
          {detail && (
            <Stack spacing={1.5}>
              <Grid container spacing={2}>
                {[
                  ['ID', detail.id],
                  ['Signal', `${detail.signal_code} (${detail.symbol})`],
                  ['Akun', `${detail.account_label} — ${detail.user_email}`],
                  ['Status', detail.status],
                  ['HTTP Status', detail.http_status ?? '-'],
                  ['Attempts', detail.attempts],
                  ['Revision', detail.revision],
                  ['Created', formatDate(detail.created_at)],
                  ['Sent', formatDate(detail.sent_at)],
                  ['Updated', formatDate(detail.updated_at)]
                ].map(([label, value]) => (
                  <Grid key={label} size={{ xs: 12, sm: 6 }}>
                    <Typography variant="caption" color="text.secondary" display="block">
                      {label}
                    </Typography>
                    <Typography variant="body2" fontWeight={600} sx={{ wordBreak: 'break-word' }}>
                      {value}
                    </Typography>
                  </Grid>
                ))}
              </Grid>
              {detail.last_error && <Alert severity="error">{detail.last_error}</Alert>}

              <Typography variant="subtitle2">Request Body ke MT5 Bridge</Typography>
              <Box
                component="pre"
                sx={{ p: 1.5, bgcolor: 'action.hover', borderRadius: 1, overflow: 'auto', fontSize: 12, maxHeight: 220, m: 0, whiteSpace: 'pre-wrap', wordBreak: 'break-word' }}
              >
                {prettyJsonText(detail.request_body) || '-'}
              </Box>

              <Typography variant="subtitle2">
                Response Body MT5 Bridge{detail.http_status ? ` (HTTP ${detail.http_status})` : ''}
              </Typography>
              {detail.response_body ? (
                <Box
                  component="pre"
                  sx={{
                    p: 1.5,
                    bgcolor: detail.status === 'failed' ? 'error.lighter' : 'action.hover',
                    borderRadius: 1,
                    overflow: 'auto',
                    fontSize: 12,
                    maxHeight: 320,
                    m: 0,
                    whiteSpace: 'pre-wrap',
                    wordBreak: 'break-word'
                  }}
                >
                  {prettyJsonText(detail.response_body)}
                </Box>
              ) : (
                <Alert severity="info" sx={{ py: 0 }}>Belum ada response dari bridge untuk command ini.</Alert>
              )}

              <Typography variant="subtitle2">Payload Outbox</Typography>
              <Box component="pre" sx={{ p: 1.5, bgcolor: 'action.hover', borderRadius: 1, overflow: 'auto', fontSize: 12, maxHeight: 220, m: 0 }}>
                {JSON.stringify(detail.payload || {}, null, 2)}
              </Box>
            </Stack>
          )}
        </DialogContent>
      </Dialog>

      <PositionLogsDialog
        open={logOpen}
        onClose={() => setLogOpen(false)}
        title={logPos ? `${logPos.signal_code} — ${logPos.symbol} (${logPos.account_label || ''})` : ''}
        logs={logs}
        loading={logLoading}
        error={logError}
      />
    </Grid>
  );
}
