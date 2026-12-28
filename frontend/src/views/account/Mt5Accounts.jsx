import { useCallback, useEffect, useState } from 'react';

import Alert from '@mui/material/Alert';
import Avatar from '@mui/material/Avatar';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import Chip from '@mui/material/Chip';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogTitle from '@mui/material/DialogTitle';
import Divider from '@mui/material/Divider';
import FormControl from '@mui/material/FormControl';
import FormControlLabel from '@mui/material/FormControlLabel';
import InputLabel from '@mui/material/InputLabel';
import MenuItem from '@mui/material/MenuItem';
import Select from '@mui/material/Select';
import Grid from '@mui/material/Grid';
import Stack from '@mui/material/Stack';
import Switch from '@mui/material/Switch';
import Table from '@mui/material/Table';
import TableBody from '@mui/material/TableBody';
import TableCell from '@mui/material/TableCell';
import TableContainer from '@mui/material/TableContainer';
import TableHead from '@mui/material/TableHead';
import TableRow from '@mui/material/TableRow';
import TextField from '@mui/material/TextField';
import Tooltip from '@mui/material/Tooltip';
import Typography from '@mui/material/Typography';

import AddIcon from '@mui/icons-material/Add';
import CheckCircleOutlineIcon from '@mui/icons-material/CheckCircleOutline';
import AccountBalanceWalletOutlinedIcon from '@mui/icons-material/AccountBalanceWalletOutlined';
import CalendarMonthOutlinedIcon from '@mui/icons-material/CalendarMonthOutlined';
import DeleteOutlineIcon from '@mui/icons-material/DeleteOutline';
import EditOutlinedIcon from '@mui/icons-material/EditOutlined';
import KeyOutlinedIcon from '@mui/icons-material/KeyOutlined';
import LinkOutlinedIcon from '@mui/icons-material/LinkOutlined';
import PowerSettingsNewOutlinedIcon from '@mui/icons-material/PowerSettingsNewOutlined';
import TuneOutlinedIcon from '@mui/icons-material/TuneOutlined';

import MainCard from 'ui-component/cards/MainCard';
import { bridgeApi, mt5Api } from 'api/client';

const emptyForm = {
  label: '',
  broker: '',
  login: '',
  server: '',
  mt5_password: '',
  enabled: true
};

const emptyStrategy = {
  symbol: '',
  broker_symbol: '',
  direction: 'both',
  volume: '0.10',
  enabled: true
};

const directionLabels = {
  buy_only: 'Buy Only',
  sell_only: 'Sell Only',
  both: 'Both'
};

function directionLabel(value) {
  return directionLabels[value] || 'Both';
}

function statusChip(acc) {
  if (!acc.enabled) return { label: 'Nonaktif', color: 'default' };
  if (acc.is_active) return { label: 'Aktif', color: 'success' };
  return { label: 'Expired', color: 'warning' };
}

function formatDate(v) {
  return v ? new Date(v).toLocaleString('id-ID') : '-';
}

function accountPayload(acc, overrides = {}) {
  return {
    label: acc.label,
    broker: acc.broker,
    login: acc.login,
    server: acc.server,
    enabled: acc.enabled,
    ...overrides
  };
}

function initials(label) {
  return (label || 'MT')
    .trim()
    .split(/\s+/)
    .slice(0, 2)
    .map((s) => s[0])
    .join('')
    .toUpperCase();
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

function InfoRow({ icon, label, children }) {
  return (
    <Stack direction="row" spacing={1} alignItems="center">
      <Box sx={{ color: 'text.secondary', display: 'flex', '& svg': { fontSize: 18 } }}>{icon}</Box>
      <Typography variant="caption" color="text.secondary" sx={{ minWidth: 76 }}>
        {label}
      </Typography>
      <Box sx={{ minWidth: 0, flex: 1 }}>{children}</Box>
    </Stack>
  );
}

export default function Mt5Accounts() {
  const [accounts, setAccounts] = useState([]);
  const [summary, setSummary] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [busyId, setBusyId] = useState('');

  const [dialogOpen, setDialogOpen] = useState(false);
  const [editing, setEditing] = useState(null);
  const [form, setForm] = useState(emptyForm);
  const [formError, setFormError] = useState('');
  const [saving, setSaving] = useState(false);

  // Strategy dialog state
  const [stratOpen, setStratOpen] = useState(false);
  const [stratAccount, setStratAccount] = useState(null);
  const [strategies, setStrategies] = useState([]);
  const [stratLoading, setStratLoading] = useState(false);
  const [stratError, setStratError] = useState('');
  const [stratBusyId, setStratBusyId] = useState('');
  const [stratFormOpen, setStratFormOpen] = useState(false);
  const [stratEditing, setStratEditing] = useState(null);
  const [stratForm, setStratForm] = useState(emptyStrategy);
  const [stratFormError, setStratFormError] = useState('');
  const [stratSaving, setStratSaving] = useState(false);

  // Check health / check akun bridge
  const [checking, setChecking] = useState('');
  const [checkOpen, setCheckOpen] = useState(false);
  const [checkType, setCheckType] = useState('');
  const [checkAccount, setCheckAccount] = useState(null);
  const [checkData, setCheckData] = useState(null);
  const [checkError, setCheckError] = useState('');

  const load = useCallback(async () => {
    setError('');
    try {
      const [list, sum] = await Promise.all([mt5Api.list(), mt5Api.licenseSummary()]);
      setAccounts(list?.accounts || []);
      setSummary(sum);
    } catch (err) {
      setError(err.message || 'Gagal memuat akun MT5');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  const openCreate = () => {
    setEditing(null);
    setForm(emptyForm);
    setFormError('');
    setDialogOpen(true);
  };

  const openEdit = (acc) => {
    setEditing(acc);
    setForm({
      label: acc.label || '',
      broker: acc.broker || '',
      login: acc.login || '',
      server: acc.server || '',
      mt5_password: '',
      enabled: Boolean(acc.enabled)
    });
    setFormError('');
    setDialogOpen(true);
  };

  const setField = (name, value) => setForm((prev) => ({ ...prev, [name]: value }));

  const handleSubmit = async (event) => {
    event.preventDefault();
    setFormError('');
    setSaving(true);
    const payload = {
      label: form.label.trim(),
      broker: form.broker.trim(),
      login: form.login.trim(),
      server: form.server.trim(),
      enabled: Boolean(form.enabled)
    };
    if (form.mt5_password !== '') {
      payload.mt5_password = form.mt5_password;
    }
    try {
      if (editing) {
        await mt5Api.update(editing.id, payload);
      } else {
        await mt5Api.create(payload);
      }
      setDialogOpen(false);
      await load();
    } catch (err) {
      setFormError(err.message || 'Gagal menyimpan akun MT5');
    } finally {
      setSaving(false);
    }
  };

  const handleToggle = async (acc) => {
    setBusyId(acc.id);
    setError('');
    try {
      await mt5Api.update(acc.id, accountPayload(acc, { enabled: !acc.enabled }));
      await load();
    } catch (err) {
      setError(err.message || 'Gagal mengubah status akun');
    } finally {
      setBusyId('');
    }
  };

  const handleDelete = async (acc) => {
    if (!window.confirm(`Hapus akun MT5 "${acc.label}"?`)) return;
    setBusyId(acc.id);
    setError('');
    try {
      await mt5Api.remove(acc.id);
      await load();
    } catch (err) {
      setError(err.message || 'Gagal menghapus akun');
    } finally {
      setBusyId('');
    }
  };

  const openCheck = async (acc, type) => {
    setChecking(`${acc.id}:${type}`);
    setCheckAccount(acc);
    setCheckType(type);
    setCheckData(null);
    setCheckError('');
    setCheckOpen(true);
    try {
      const data = type === 'health' ? await bridgeApi.memberHealth(acc.id) : await bridgeApi.memberAccount(acc.id);
      setCheckData(data);
    } catch (err) {
      setCheckError(err.message || (type === 'health' ? 'Gagal check health bridge' : 'Gagal check akun MT5'));
    } finally {
      setChecking('');
    }
  };

  const loadStrategies = useCallback(async (accountId) => {
    setStratLoading(true);
    setStratError('');
    try {
      const data = await mt5Api.strategyList(accountId);
      setStrategies(data?.strategies || []);
    } catch (err) {
      setStratError(err.message || 'Gagal memuat strategy');
    } finally {
      setStratLoading(false);
    }
  }, []);

  const openStrategies = (acc) => {
    setStratAccount(acc);
    setStrategies([]);
    setStratOpen(true);
    loadStrategies(acc.id);
  };

  const openAddStrategy = () => {
    setStratEditing(null);
    setStratForm(emptyStrategy);
    setStratFormError('');
    setStratFormOpen(true);
  };

  const openEditStrategy = (st) => {
    setStratEditing(st);
    setStratForm({
      symbol: st.symbol || '',
      broker_symbol: st.broker_symbol || '',
      direction: st.direction || 'both',
      volume: String(st.volume ?? ''),
      enabled: Boolean(st.enabled)
    });
    setStratFormError('');
    setStratFormOpen(true);
  };

  const setStratField = (name, value) => setStratForm((prev) => ({ ...prev, [name]: value }));

  const handleSubmitStrategy = async (event) => {
    event.preventDefault();
    if (!stratAccount) return;
    setStratFormError('');
    setStratSaving(true);
    const payload = {
      symbol: stratForm.symbol.trim(),
      broker_symbol: stratForm.broker_symbol.trim(),
      direction: stratForm.direction,
      volume: Number(stratForm.volume),
      enabled: Boolean(stratForm.enabled)
    };
    try {
      if (stratEditing) {
        await mt5Api.strategyUpdate(stratAccount.id, stratEditing.id, payload);
      } else {
        await mt5Api.strategyCreate(stratAccount.id, payload);
      }
      setStratFormOpen(false);
      await loadStrategies(stratAccount.id);
    } catch (err) {
      setStratFormError(err.message || 'Gagal menyimpan strategy');
    } finally {
      setStratSaving(false);
    }
  };

  const handleDeleteStrategy = async (st) => {
    if (!stratAccount) return;
    if (!window.confirm(`Hapus strategy ${st.symbol}?`)) return;
    setStratBusyId(st.id);
    setStratError('');
    try {
      await mt5Api.strategyDelete(stratAccount.id, st.id);
      await loadStrategies(stratAccount.id);
    } catch (err) {
      setStratError(err.message || 'Gagal menghapus strategy');
    } finally {
      setStratBusyId('');
    }
  };

  return (
    <MainCard
      title="Akun MT5"
      secondary={
        <Button variant="contained" size="small" startIcon={<AddIcon />} onClick={openCreate}>
          Tambah Akun MT5
        </Button>
      }
    >
      <Stack spacing={2.5}>
        {error && <Alert severity="error">{error}</Alert>}

        {summary && (
          <Alert
            severity={summary.is_subscriber_active ? 'success' : 'info'}
            icon={false}
            sx={{ '& .MuiAlert-message': { width: '100%' } }}
          >
            <Stack direction={{ xs: 'column', sm: 'row' }} spacing={1} justifyContent="space-between" alignItems={{ sm: 'center' }}>
              <Typography variant="subtitle2">
                {(summary.is_subscriber_active ? 'Langganan aktif — ' : 'Langganan belum aktif — ') +
                  `${summary.total_accounts ?? 0} akun MT5 terdaftar`}
              </Typography>
              <Chip
                size="small"
                label={summary.is_subscriber_active ? 'Aktif' : 'Belum aktif'}
                color={summary.is_subscriber_active ? 'success' : 'default'}
              />
            </Stack>
          </Alert>
        )}

        {summary && (
          <Grid container spacing={2}>
            <Grid size={{ xs: 6, md: 3 }}>
              <SummaryTile label="Total Akun" value={summary.total_accounts ?? 0} />
            </Grid>
            <Grid size={{ xs: 6, md: 3 }}>
              <SummaryTile label="Aktif" value={summary.active_accounts ?? 0} color="success.main" />
            </Grid>
            <Grid size={{ xs: 6, md: 3 }}>
              <SummaryTile label="Expired" value={summary.expired_accounts ?? 0} color="warning.main" />
            </Grid>
            <Grid size={{ xs: 6, md: 3 }}>
              <SummaryTile label="Nonaktif" value={summary.disabled_accounts ?? 0} color="text.secondary" />
            </Grid>
          </Grid>
        )}

        {loading ? (
          <Typography color="text.secondary">Memuat...</Typography>
        ) : accounts.length === 0 ? (
          <Card variant="outlined" sx={{ borderStyle: 'dashed' }}>
            <Stack spacing={1.5} alignItems="center" sx={{ py: 6, px: 2, textAlign: 'center' }}>
              <AccountBalanceWalletOutlinedIcon color="disabled" sx={{ fontSize: 44 }} />
              <Typography variant="h5">Belum ada akun MT5</Typography>
              <Typography variant="body2" color="text.secondary" sx={{ maxWidth: 420 }}>
                Tambahkan akun MT5 terlebih dahulu, lalu atur mapping symbol dan lot/volume lewat menu Strategy.
              </Typography>
              <Button variant="contained" startIcon={<AddIcon />} onClick={openCreate}>
                Tambah Akun MT5
              </Button>
            </Stack>
          </Card>
        ) : (
          <Grid container spacing={2}>
            {accounts.map((acc) => {
              const chip = statusChip(acc);
              const bridgeText = acc.bridge_host
                ? `${acc.bridge_scheme || 'http'}://${acc.bridge_host}${acc.bridge_port ? `:${acc.bridge_port}` : ''}${acc.bridge_path || ''}`
                : null;
              return (
                <Grid key={acc.id} size={{ xs: 12, md: 6, xl: 4 }}>
                  <Card
                    variant="outlined"
                    sx={{
                      height: '100%',
                      display: 'flex',
                      flexDirection: 'column',
                      transition: 'box-shadow .2s, border-color .2s',
                      '&:hover': { boxShadow: 3, borderColor: 'primary.main' }
                    }}
                  >
                    <Box sx={{ p: 2 }}>
                      <Stack spacing={1.5}>
                        <Stack direction="row" spacing={1.5} alignItems="center">
                          <Avatar
                            sx={{
                              bgcolor: acc.is_active ? 'success.light' : 'grey.200',
                              color: acc.is_active ? 'success.dark' : 'text.secondary',
                              fontWeight: 700,
                              width: 44,
                              height: 44
                            }}
                          >
                            {initials(acc.label)}
                          </Avatar>
                          <Box sx={{ minWidth: 0, flex: 1 }}>
                            <Typography variant="h5" noWrap>
                              {acc.label}
                            </Typography>
                            <Typography variant="caption" color="text.secondary" noWrap>
                              {acc.broker} · {acc.login}
                            </Typography>
                          </Box>
                          <Chip label={chip.label} size="small" color={chip.color} />
                        </Stack>

                        <Divider />

                        <Stack spacing={1}>
                          <InfoRow icon={<AccountBalanceWalletOutlinedIcon />} label="Broker">
                            <Typography variant="body2" noWrap>
                              {acc.broker} · {acc.server}
                            </Typography>
                          </InfoRow>
                          <InfoRow icon={<KeyOutlinedIcon />} label="Password">
                            <Chip
                              size="small"
                              variant="outlined"
                              label={acc.has_mt5_password ? 'Tersimpan' : 'Belum diisi'}
                              color={acc.has_mt5_password ? 'success' : 'default'}
                            />
                          </InfoRow>
                          <InfoRow icon={<LinkOutlinedIcon />} label="Bridge">
                            <Typography variant="body2" color={bridgeText ? 'text.primary' : 'text.secondary'} noWrap>
                              {bridgeText || 'Belum diatur admin'}
                            </Typography>
                          </InfoRow>
                          <InfoRow icon={<CalendarMonthOutlinedIcon />} label="Lisensi">
                            <Typography variant="body2" color="text.secondary">
                              {formatDate(acc.license_expires_at)}
                            </Typography>
                          </InfoRow>
                        </Stack>
                      </Stack>
                    </Box>

                    <Divider />
                    <Stack
                      direction="row"
                      spacing={1}
                      useFlexGap
                      flexWrap="wrap"
                      sx={{ p: 1.5, bgcolor: 'action.hover', mt: 'auto' }}
                    >
                      <Button
                        size="small"
                        variant="contained"
                        startIcon={<TuneOutlinedIcon />}
                        onClick={() => openStrategies(acc)}
                        sx={{ textTransform: 'none' }}
                      >
                        Strategy
                      </Button>
                      <Button
                        size="small"
                        variant="outlined"
                        startIcon={<CheckCircleOutlineIcon />}
                        onClick={() => openCheck(acc, 'health')}
                        disabled={checking === `${acc.id}:health`}
                        sx={{ textTransform: 'none' }}
                      >
                        {checking === `${acc.id}:health` ? 'Mengecek...' : 'Check Health'}
                      </Button>
                      <Button
                        size="small"
                        variant="outlined"
                        startIcon={<AccountBalanceWalletOutlinedIcon />}
                        onClick={() => openCheck(acc, 'account')}
                        disabled={checking === `${acc.id}:account`}
                        sx={{ textTransform: 'none' }}
                      >
                        {checking === `${acc.id}:account` ? 'Mengecek...' : 'Check Akun'}
                      </Button>
                      <Button
                        size="small"
                        variant="outlined"
                        startIcon={<EditOutlinedIcon />}
                        onClick={() => openEdit(acc)}
                        sx={{ textTransform: 'none' }}
                      >
                        Edit
                      </Button>
                      <Tooltip title={acc.enabled ? 'Nonaktifkan akun' : 'Aktifkan akun'}>
                        <span>
                          <Button
                            size="small"
                            variant="outlined"
                            color={acc.enabled ? 'secondary' : 'success'}
                            startIcon={<PowerSettingsNewOutlinedIcon />}
                            onClick={() => handleToggle(acc)}
                            disabled={busyId === acc.id}
                            sx={{ textTransform: 'none' }}
                          >
                            {acc.enabled ? 'Nonaktifkan' : 'Aktifkan'}
                          </Button>
                        </span>
                      </Tooltip>
                      <Button
                        size="small"
                        variant="outlined"
                        color="error"
                        startIcon={<DeleteOutlineIcon />}
                        onClick={() => handleDelete(acc)}
                        disabled={busyId === acc.id}
                        sx={{ textTransform: 'none', ml: 'auto' }}
                      >
                        Hapus
                      </Button>
                    </Stack>
                  </Card>
                </Grid>
              );
            })}
          </Grid>
        )}
      </Stack>

      <Dialog open={dialogOpen} onClose={() => setDialogOpen(false)} maxWidth="sm" fullWidth>
        <form onSubmit={handleSubmit}>
          <DialogTitle>{editing ? 'Edit Akun MT5' : 'Tambah Akun MT5'}</DialogTitle>
          <DialogContent>
            <Stack spacing={2} sx={{ mt: 1 }}>
              <Alert severity="info">Konfigurasi bridge (host, port, path, API key) diatur oleh admin.</Alert>
              {formError && <Alert severity="error">{formError}</Alert>}
              <TextField
                label="Label"
                value={form.label}
                onChange={(e) => setField('label', e.target.value)}
                required
                slotProps={{ htmlInput: { name: 'label' } }}
              />
              <TextField
                label="Broker"
                value={form.broker}
                onChange={(e) => setField('broker', e.target.value)}
                required
                slotProps={{ htmlInput: { name: 'broker' } }}
              />
              <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                <TextField
                  label="Login MT5"
                  value={form.login}
                  onChange={(e) => setField('login', e.target.value)}
                  required
                  fullWidth
                  slotProps={{ htmlInput: { name: 'login' } }}
                />
                <TextField
                  label="Server MT5"
                  value={form.server}
                  onChange={(e) => setField('server', e.target.value)}
                  required
                  fullWidth
                  slotProps={{ htmlInput: { name: 'server' } }}
                />
              </Stack>
              <TextField
                label={editing ? 'Password MT5 (kosongkan untuk mempertahankan)' : 'Password MT5 Login'}
                type="password"
                value={form.mt5_password}
                onChange={(e) => setField('mt5_password', e.target.value)}
                required={!editing}
                helperText="Terenkripsi di database; tidak akan ditampilkan kembali."
                slotProps={{ htmlInput: { name: 'mt5_password' } }}
              />
              <FormControlLabel
                control={<Switch checked={form.enabled} onChange={(e) => setField('enabled', e.target.checked)} name="enabled" />}
                label="Akun aktif"
              />
            </Stack>
          </DialogContent>
          <DialogActions>
            <Button onClick={() => setDialogOpen(false)}>Batal</Button>
            <Button type="submit" variant="contained" disabled={saving}>
              {saving ? 'Menyimpan...' : 'Simpan'}
            </Button>
          </DialogActions>
        </form>
      </Dialog>

      <Dialog open={stratOpen} onClose={() => setStratOpen(false)} maxWidth="md" fullWidth>
        <DialogTitle>
          <Stack direction="row" spacing={1} alignItems="center" justifyContent="space-between">
            <Box>
              <Typography variant="h4">Strategy — {stratAccount?.label}</Typography>
              <Typography variant="body2" color="text.secondary">
                Mapping symbol signal ke symbol broker beserta lot/volume.
              </Typography>
            </Box>
            <Button variant="contained" size="small" startIcon={<AddIcon />} onClick={openAddStrategy}>
              Tambah Strategy
            </Button>
          </Stack>
        </DialogTitle>
        <DialogContent dividers>
          <Stack spacing={2}>
            {stratError && <Alert severity="error">{stratError}</Alert>}
            {stratLoading ? (
              <Typography color="text.secondary">Memuat...</Typography>
            ) : strategies.length === 0 ? (
              <Stack spacing={1} alignItems="center" sx={{ py: 4, textAlign: 'center' }}>
                <TuneOutlinedIcon color="disabled" sx={{ fontSize: 38 }} />
                <Typography variant="subtitle1">Belum ada strategy</Typography>
                <Typography variant="body2" color="text.secondary">
                  Tambahkan mapping symbol untuk akun ini agar signal dapat dieksekusi.
                </Typography>
              </Stack>
            ) : (
              <TableContainer component={Card} variant="outlined">
                <Table size="small">
                  <TableHead>
                    <TableRow sx={{ '& th': { bgcolor: 'action.hover', fontWeight: 600 } }}>
                      <TableCell>Symbol Signal</TableCell>
                      <TableCell>Broker Symbol</TableCell>
                      <TableCell>Arah</TableCell>
                      <TableCell align="right">Lot / Volume</TableCell>
                      <TableCell>Status</TableCell>
                      <TableCell align="right">Aksi</TableCell>
                    </TableRow>
                  </TableHead>
                  <TableBody>
                    {strategies.map((st) => (
                      <TableRow key={st.id} hover>
                        <TableCell>
                          <Chip label={st.symbol} size="small" variant="outlined" color="primary" />
                        </TableCell>
                        <TableCell>
                          <Typography variant="body2">{st.broker_symbol}</Typography>
                        </TableCell>
                        <TableCell>
                          <Chip
                            label={directionLabel(st.direction)}
                            size="small"
                            variant="outlined"
                            color={st.direction === 'both' ? 'default' : st.direction === 'buy_only' ? 'success' : 'error'}
                          />
                        </TableCell>
                        <TableCell align="right">
                          <Typography variant="body2" fontWeight={600}>
                            {st.volume}
                          </Typography>
                        </TableCell>
                        <TableCell>
                          <Chip label={st.enabled ? 'Aktif' : 'Nonaktif'} size="small" color={st.enabled ? 'success' : 'default'} />
                        </TableCell>
                        <TableCell align="right">
                          <Stack direction="row" spacing={0.5} justifyContent="flex-end">
                            <Button size="small" startIcon={<EditOutlinedIcon />} onClick={() => openEditStrategy(st)}>
                              Edit
                            </Button>
                            <Button
                              size="small"
                              color="error"
                              startIcon={<DeleteOutlineIcon />}
                              onClick={() => handleDeleteStrategy(st)}
                              disabled={stratBusyId === st.id}
                            >
                              Hapus
                            </Button>
                          </Stack>
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </TableContainer>
            )}
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setStratOpen(false)}>Tutup</Button>
        </DialogActions>
      </Dialog>

      <Dialog open={stratFormOpen} onClose={() => setStratFormOpen(false)} maxWidth="sm" fullWidth>
        <form onSubmit={handleSubmitStrategy}>
          <DialogTitle>{stratEditing ? 'Edit Strategy' : 'Tambah Strategy'}</DialogTitle>
          <DialogContent>
            <Stack spacing={2} sx={{ mt: 1 }}>
              {stratFormError && <Alert severity="error">{stratFormError}</Alert>}
              <TextField
                label="Symbol Signal (mis. XAUUSD)"
                value={stratForm.symbol}
                onChange={(e) => setStratField('symbol', e.target.value)}
                required
                slotProps={{ htmlInput: { name: 'symbol' } }}
              />
              <TextField
                label="Broker Symbol (mis. XAUUSDm)"
                value={stratForm.broker_symbol}
                onChange={(e) => setStratField('broker_symbol', e.target.value)}
                required
                slotProps={{ htmlInput: { name: 'broker_symbol' } }}
              />
              <FormControl fullWidth>
                <InputLabel id="strategy-direction-label">Arah (Direction)</InputLabel>
                <Select
                  labelId="strategy-direction-label"
                  label="Arah (Direction)"
                  value={stratForm.direction}
                  onChange={(e) => setStratField('direction', e.target.value)}
                  name="direction"
                  inputProps={{ name: 'direction' }}
                >
                  <MenuItem value="buy_only">Buy Only</MenuItem>
                  <MenuItem value="sell_only">Sell Only</MenuItem>
                  <MenuItem value="both">Both</MenuItem>
                </Select>
              </FormControl>
              <TextField
                label="Lot / Volume"
                type="number"
                value={stratForm.volume}
                onChange={(e) => setStratField('volume', e.target.value)}
                required
                slotProps={{ htmlInput: { name: 'volume', min: '0', step: '0.01' } }}
              />
              <FormControlLabel
                control={
                  <Switch checked={stratForm.enabled} onChange={(e) => setStratField('enabled', e.target.checked)} name="strategy_enabled" />
                }
                label="Strategy aktif"
              />
            </Stack>
          </DialogContent>
          <DialogActions>
            <Button onClick={() => setStratFormOpen(false)}>Batal</Button>
            <Button type="submit" variant="contained" disabled={stratSaving}>
              {stratSaving ? 'Menyimpan...' : 'Simpan'}
            </Button>
          </DialogActions>
        </form>
      </Dialog>

      <Dialog open={checkOpen} onClose={() => setCheckOpen(false)} maxWidth="sm" fullWidth>
        <DialogTitle>
          {checkType === 'health' ? 'Check Health Bridge' : 'Check Akun MT5'} — {checkAccount?.label}
        </DialogTitle>
        <DialogContent dividers>
          <Stack spacing={2}>
            {checkAccount && (
              <Typography variant="caption" color="text.secondary">
                {checkAccount.bridge_host ? `${checkAccount.bridge_host}:${checkAccount.bridge_port}` : 'Bridge belum diatur'}
                {checkData?.checked_at ? ` · dicek ${formatDate(checkData.checked_at)}` : ''}
              </Typography>
            )}
            {checking && (
              <Stack direction="row" spacing={1} alignItems="center">
                <Typography variant="body2" color="text.secondary">
                  Menghubungi bridge...
                </Typography>
              </Stack>
            )}
            {checkError && <Alert severity="error">{checkError}</Alert>}
            {checkData && checkType === 'health' && (
              <>
                {checkData.healthy ? (
                  <Alert severity="success">
                    Bridge healthy di {checkData.host}:{checkData.port} · latency {checkData.latency_ms} ms
                  </Alert>
                ) : (
                  <Alert severity="error">
                    Bridge tidak sehat: {checkData.message || 'tidak ada respon'}
                    {checkData.latency_ms !== undefined ? ` (${checkData.latency_ms} ms)` : ''}
                  </Alert>
                )}
                <Stack direction="row" spacing={1} flexWrap="wrap" useFlexGap>
                  <Chip size="small" label={`Host ${checkData.host || '-'}`} variant="outlined" />
                  <Chip size="small" label={`Port ${checkData.port || '-'}`} variant="outlined" />
                  <Chip size="small" label={`Latency ${checkData.latency_ms ?? 0} ms`} variant="outlined" />
                </Stack>
              </>
            )}
            {checkData && checkType === 'account' && (
              <>
                <Alert severity="success">Akun MT5 berhasil dibaca dari bridge.</Alert>
                {checkData.account && Object.keys(checkData.account).length > 0 ? (
                  <TableContainer component={Card} variant="outlined">
                    <Table size="small">
                      <TableBody>
                        {Object.entries(checkData.account).map(([key, value]) => (
                          <TableRow key={key}>
                            <TableCell sx={{ width: '45%', color: 'text.secondary', textTransform: 'capitalize' }}>
                              {key.replace(/_/g, ' ')}
                            </TableCell>
                            <TableCell sx={{ fontWeight: 600, wordBreak: 'break-word' }}>
                              {value === null || value === undefined
                                ? '-'
                                : typeof value === 'object'
                                  ? JSON.stringify(value)
                                  : typeof value === 'boolean'
                                    ? value
                                      ? 'Ya'
                                      : 'Tidak'
                                    : typeof value === 'number'
                                      ? value.toLocaleString('id-ID', { maximumFractionDigits: 6 })
                                      : String(value)}
                            </TableCell>
                          </TableRow>
                        ))}
                      </TableBody>
                    </Table>
                  </TableContainer>
                ) : (
                  <Typography variant="body2" color="text.secondary">
                    Bridge tidak mengembalikan data akun.
                  </Typography>
                )}
              </>
            )}
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setCheckOpen(false)}>Tutup</Button>
          {checkAccount && (
            <Button
              variant="contained"
              disabled={Boolean(checking)}
              onClick={() => openCheck(checkAccount, checkType)}
            >
              {checking ? 'Mengecek...' : 'Cek Ulang'}
            </Button>
          )}
        </DialogActions>
      </Dialog>
    </MainCard>
  );
}
