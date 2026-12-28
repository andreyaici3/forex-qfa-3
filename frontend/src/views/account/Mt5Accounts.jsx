import { useCallback, useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';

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
import Grid from '@mui/material/Grid';
import InputLabel from '@mui/material/InputLabel';
import MenuItem from '@mui/material/MenuItem';
import Select from '@mui/material/Select';
import Stack from '@mui/material/Stack';
import Switch from '@mui/material/Switch';
import Table from '@mui/material/Table';
import TableBody from '@mui/material/TableBody';
import TableCell from '@mui/material/TableCell';
import TableContainer from '@mui/material/TableContainer';
import TableHead from '@mui/material/TableHead';
import TableRow from '@mui/material/TableRow';
import TextField from '@mui/material/TextField';
import Typography from '@mui/material/Typography';

import AddIcon from '@mui/icons-material/Add';
import AccountBalanceWalletOutlinedIcon from '@mui/icons-material/AccountBalanceWalletOutlined';
import CheckCircleOutlineIcon from '@mui/icons-material/CheckCircleOutline';
import CalendarMonthOutlinedIcon from '@mui/icons-material/CalendarMonthOutlined';
import DeleteOutlineIcon from '@mui/icons-material/DeleteOutline';
import EditOutlinedIcon from '@mui/icons-material/EditOutlined';
import KeyOutlinedIcon from '@mui/icons-material/KeyOutlined';
import LinkOutlinedIcon from '@mui/icons-material/LinkOutlined';
import TuneOutlinedIcon from '@mui/icons-material/TuneOutlined';

import MainCard from 'ui-component/cards/MainCard';
import { bridgeApi, mt5Api } from 'api/client';

const emptyAccountForm = {
  name: '',
  broker: '',
  login: '',
  server: '',
  password: '',
  account_type: 'demo',
  currency: 'USD'
};

const currencyOptions = [
  { value: 'USD', label: 'USD' },
  { value: 'IDR', label: 'IDR' },
  { value: 'USC', label: 'USC' }
];

const emptyStrategyForm = () => ({
  symbol: '',
  broker_symbol: '',
  direction: 'both',
  lot: '0.10',
  entry_mode: 'market',
  entry_price_ref: 'zone_low',
  max_slippage_points: '',
  enabled: true,
  exit_mode: 'tp_sl',
  tp_mode: '',
  tp_value: '',
  sl_mode: '',
  sl_value: '',
  trail_mode: 'distance',
  trail_unit: 'points',
  trail_distance: '',
  trail_step: '0',
  trail_activation: '0',
  trail_floor: '0',
  trail_be_target: '',
  trail_be_offset: '0',
  opposite_close: false
});

const directionLabels = {
  long: 'Long',
  short: 'Short',
  both: 'Both'
};

function directionLabel(value) {
  return directionLabels[value] || 'Both';
}

function isExpired(acc) {
  return Boolean(acc.expires_at) && new Date(acc.expires_at).getTime() < Date.now();
}

function statusChip(acc) {
  if (!acc?.expires_at) return { label: 'Nonaktif', color: 'default' };
  if (isExpired(acc)) return { label: 'Expired', color: 'warning' };
  return { label: 'Aktif', color: 'success' };
}

function formatDate(v) {
  return v ? new Date(v).toLocaleString('id-ID') : '-';
}

function initials(name) {
  return (name || 'MT')
    .trim()
    .split(/\s+/)
    .slice(0, 2)
    .map((s) => s[0])
    .join('')
    .toUpperCase();
}

function optionalNumberString(value, fallback = '') {
  return value !== undefined && value !== null ? String(value) : fallback;
}

function strategyToForm(strategy) {
  return {
    symbol: strategy.symbol || '',
    broker_symbol: strategy.broker_symbol || '',
    direction: strategy.direction || 'both',
    lot: optionalNumberString(strategy.lot, '0.10'),
    entry_mode: strategy.entry_mode || 'market',
    entry_price_ref: strategy.entry_price_ref || (strategy.entry_mode === 'pending' ? 'zone_low' : ''),
    max_slippage_points: optionalNumberString(strategy.max_slippage_points),
    enabled: Boolean(strategy.enabled),
    exit_mode: strategy.exit_mode || 'tp_sl',
    tp_mode: strategy.tp_mode || '',
    tp_value: optionalNumberString(strategy.tp_value),
    sl_mode: strategy.sl_mode || '',
    sl_value: optionalNumberString(strategy.sl_value),
    trail_mode: strategy.trail_mode || 'distance',
    trail_unit: strategy.trail_unit || 'points',
    trail_distance: optionalNumberString(strategy.trail_distance),
    trail_step: optionalNumberString(strategy.trail_step, '0'),
    trail_activation: optionalNumberString(strategy.trail_activation, '0'),
    trail_floor: optionalNumberString(strategy.trail_floor, '0'),
    trail_be_target: optionalNumberString(strategy.trail_be_target),
    trail_be_offset: optionalNumberString(strategy.trail_be_offset, '0'),
    opposite_close: Boolean(strategy.opposite_close)
  };
}

const entryPriceRefLabels = {
  zone_low: 'Harga Terbaik (auto: Buy Low / Sell High)',
  zone_high: 'Harga Sisi Berlawanan (Buy High / Sell Low)',
  zone_mid: 'Tengah Zona (Mid)'
};

function entryPriceRefLabel(value) {
  return entryPriceRefLabels[value] || value || '-';
}

function strategyEntryLabel(strategy) {
  if (strategy.entry_mode === 'pending') {
    return `Pending @ ${entryPriceRefLabel(strategy.entry_price_ref)}`;
  }
  const parts = ['Market'];
  if (strategy.max_slippage_points !== undefined && strategy.max_slippage_points !== null) {
    parts.push(`max slip ${strategy.max_slippage_points} pts`);
  }
  return parts.join(' · ');
}

function symbolExitLabel(sym) {
  if (sym.exit_mode === 'trailing') {
    const parts = [`Trailing ${sym.trail_mode || 'distance'} (${sym.trail_unit || 'points'})`];
    if (sym.trail_mode === 'distance' && sym.trail_distance !== undefined && sym.trail_distance !== null) {
      parts.push(`distance ${sym.trail_distance}`);
    }
    if ((sym.trail_mode === 'distance' || sym.trail_mode === 'step') && sym.trail_step !== undefined && sym.trail_step !== null) {
      parts.push(`step ${sym.trail_step}`);
    }
    if ((sym.trail_mode === 'distance' || sym.trail_mode === 'step') && sym.trail_activation !== undefined && sym.trail_activation !== null) {
      parts.push(`activation ${sym.trail_activation}`);
    }
    if ((sym.trail_mode === 'distance' || sym.trail_mode === 'step') && sym.trail_floor !== undefined && sym.trail_floor !== null) {
      parts.push(`floor ${sym.trail_floor}`);
    }
    if (sym.trail_mode === 'bep') {
      parts.push(`BE target ${sym.trail_be_target ?? 0}`);
      parts.push(`BE offset ${sym.trail_be_offset ?? 0}`);
    }
    return parts.join(' · ');
  }

  const parts = [];
  if (sym.tp_mode) parts.push(`TP ${sym.tp_mode} ${sym.tp_value}`);
  if (sym.sl_mode) parts.push(`SL ${sym.sl_mode} ${sym.sl_value}`);
  return parts.join(' · ');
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
  const navigate = useNavigate();
  const [accounts, setAccounts] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [busyId, setBusyId] = useState('');

  const [dialogOpen, setDialogOpen] = useState(false);
  const [editing, setEditing] = useState(null);
  const [form, setForm] = useState(emptyAccountForm);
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
  const [stratForm, setStratForm] = useState(emptyStrategyForm);
  const [stratFormError, setStratFormError] = useState('');
  const [stratSaving, setStratSaving] = useState(false);

  const [checking, setChecking] = useState('');
  const [checkOpen, setCheckOpen] = useState(false);
  const [checkType, setCheckType] = useState('');
  const [checkAccount, setCheckAccount] = useState(null);
  const [checkData, setCheckData] = useState(null);
  const [checkError, setCheckError] = useState('');

  const load = useCallback(async () => {
    setError('');
    try {
      const data = await mt5Api.list();
      setAccounts(Array.isArray(data) ? data : data?.accounts || []);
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
    setForm({ ...emptyAccountForm });
    setFormError('');
    setDialogOpen(true);
  };

  const openEdit = (acc) => {
    setEditing(acc);
    setForm({
      name: acc.name || '',
      broker: acc.broker || '',
      login: acc.login || '',
      server: acc.server || '',
      password: '',
      account_type: acc.account_type || 'demo',
      currency: acc.currency || 'USD'
    });
    setFormError('');
    setDialogOpen(true);
  };

  const setField = (name, value) => setForm((prev) => ({ ...prev, [name]: value }));

  const handleSubmit = async (event) => {
    event.preventDefault();
    setFormError('');

    const name = form.name.trim();
    const broker = form.broker.trim();
    const login = form.login.trim();
    const server = form.server.trim();

    if (!name) {
      setFormError('Nama akun wajib diisi');
      return;
    }
    if (!broker) {
      setFormError('Broker wajib diisi');
      return;
    }
    if (!editing) {
      if (!login) {
        setFormError('Login MT5 wajib diisi');
        return;
      }
      if (!server) {
        setFormError('Server MT5 wajib diisi');
        return;
      }
      if (!form.password) {
        setFormError('Password MT5 wajib diisi');
        return;
      }
    }
    if (!currencyOptions.some((option) => option.value === form.currency)) {
      setFormError('Jenis mata uang tidak valid');
      return;
    }

    const payload = editing
      ? { name, broker, currency: form.currency }
      : { name, broker, login, server, password: form.password, account_type: form.account_type, currency: form.currency };

    if (editing && form.password !== '') {
      payload.password = form.password;
    }

    setSaving(true);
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

  const handleDelete = async (acc) => {
    if (!window.confirm(`Hapus akun MT5 "${acc.name}"?`)) return;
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
      setStrategies(Array.isArray(data) ? data : data?.strategies || []);
    } catch (err) {
      setStratError(err.message || 'Gagal memuat strategy');
    } finally {
      setStratLoading(false);
    }
  }, []);

  const openStrategies = (acc) => {
    setStratAccount(acc);
    setStrategies([]);
    setStratError('');
    setStratOpen(true);
    loadStrategies(acc.id);
  };

  const openAddStrategy = () => {
    setStratEditing(null);
    setStratForm(emptyStrategyForm());
    setStratFormError('');
    setStratFormOpen(true);
  };

  const openEditStrategy = (strategy) => {
    setStratEditing(strategy);
    setStratForm(strategyToForm(strategy));
    setStratFormError('');
    setStratFormOpen(true);
  };

  const setStratField = (name, value) => {
    setStratForm((prev) => {
      const next = { ...prev, [name]: value };
      if (name === 'tp_mode' && value === '') next.tp_value = '';
      if (name === 'sl_mode' && value === '') next.sl_value = '';
      return next;
    });
  };

  const handleSubmitStrategy = async (event) => {
    event.preventDefault();
    if (!stratAccount) return;
    setStratFormError('');

    const symbol = stratForm.symbol.trim();
    const brokerSymbol = stratForm.broker_symbol.trim();
    const lot = Number(stratForm.lot);

    if (!symbol) {
      setStratFormError('Symbol signal wajib diisi');
      return;
    }
    if (!brokerSymbol) {
      setStratFormError('Broker symbol wajib diisi');
      return;
    }
    if (!Number.isFinite(lot) || lot <= 0) {
      setStratFormError('Lot harus lebih besar dari 0');
      return;
    }

    const exitMode = stratForm.exit_mode || 'tp_sl';
    const entryMode = stratForm.entry_mode || 'market';
    if (!['market', 'pending'].includes(entryMode)) {
      setStratFormError('Mode entry tidak valid');
      return;
    }
    const payload = {
      symbol,
      broker_symbol: brokerSymbol,
      enabled: Boolean(stratForm.enabled),
      direction: stratForm.direction || 'both',
      lot,
      entry_mode: entryMode,
      exit_mode: exitMode,
      opposite_close: Boolean(stratForm.opposite_close)
    };

    if (entryMode === 'pending') {
      if (!stratForm.entry_price_ref) {
        setStratFormError('Pilih harga zona untuk pending order');
        return;
      }
      if (!['zone_low', 'zone_high', 'zone_mid'].includes(stratForm.entry_price_ref)) {
        setStratFormError('Harga zona pending order tidak valid');
        return;
      }
      payload.entry_price_ref = stratForm.entry_price_ref;
    } else if (String(stratForm.max_slippage_points ?? '').trim() !== '') {
      const slip = Number(stratForm.max_slippage_points);
      if (!Number.isInteger(slip) || slip < 0 || slip > 10000) {
        setStratFormError('Max slippage harus bilangan bulat 0-10000 points');
        return;
      }
      payload.max_slippage_points = slip;
    }

    if (exitMode === 'trailing') {
      const trailMode = stratForm.trail_mode || 'distance';
      const trailUnit = stratForm.trail_unit || 'points';
      if (!['distance', 'step', 'bep'].includes(trailMode)) {
        setStratFormError('Jenis trailing tidak valid');
        return;
      }
      if (!['points', 'pips'].includes(trailUnit)) {
        setStratFormError('Satuan trailing tidak valid');
        return;
      }

      payload.trail_mode = trailMode;
      payload.trail_unit = trailUnit;

      if (trailMode === 'distance') {
        const distance = Number(stratForm.trail_distance);
        const step = Number(stratForm.trail_step || 0);
        const activation = Number(stratForm.trail_activation || 0);
        const floor = Number(stratForm.trail_floor || 0);
        if (!Number.isFinite(distance) || distance <= 0) {
          setStratFormError('Trail distance harus lebih besar dari 0');
          return;
        }
        if (!Number.isFinite(step) || step < 0 || !Number.isFinite(activation) || activation < 0 || !Number.isFinite(floor) || floor < 0) {
          setStratFormError('Trail step/activation/floor tidak boleh negatif');
          return;
        }
        payload.trail_distance = distance;
        payload.trail_step = step;
        payload.trail_activation = activation;
        payload.trail_floor = floor;
      } else if (trailMode === 'step') {
        const step = Number(stratForm.trail_step);
        const activation = Number(stratForm.trail_activation || 0);
        const floor = Number(stratForm.trail_floor || 0);
        if (!Number.isFinite(step) || step <= 0) {
          setStratFormError('Trail step harus lebih besar dari 0');
          return;
        }
        if (!Number.isFinite(activation) || activation < 0 || !Number.isFinite(floor) || floor < 0) {
          setStratFormError('Trail activation/floor tidak boleh negatif');
          return;
        }
        payload.trail_step = step;
        payload.trail_activation = activation;
        payload.trail_floor = floor;
      } else {
        const beTarget = Number(stratForm.trail_be_target);
        const beOffset = Number(stratForm.trail_be_offset || 0);
        if (!Number.isFinite(beTarget) || beTarget <= 0) {
          setStratFormError('BE target harus lebih besar dari 0');
          return;
        }
        if (!Number.isFinite(beOffset) || beOffset < 0) {
          setStratFormError('BE offset tidak boleh negatif');
          return;
        }
        payload.trail_be_target = beTarget;
        payload.trail_be_offset = beOffset;
      }
    }

    if (stratForm.tp_mode) {
      const tpValue = Number(stratForm.tp_value);
      if (!Number.isFinite(tpValue) || tpValue <= 0) {
        setStratFormError('TP value harus lebih besar dari 0');
        return;
      }
      if (stratForm.tp_mode === 'index_tp' && (!Number.isInteger(tpValue) || tpValue < 1)) {
        setStratFormError('TP index harus bilangan bulat minimal 1');
        return;
      }
      payload.tp_mode = stratForm.tp_mode;
      payload.tp_value = tpValue;
    }

    if (stratForm.sl_mode) {
      const slValue = Number(stratForm.sl_value);
      if (!Number.isFinite(slValue) || slValue <= 0) {
        setStratFormError('SL value harus lebih besar dari 0');
        return;
      }
      payload.sl_mode = stratForm.sl_mode;
      payload.sl_value = slValue;
    }

    setStratSaving(true);
    try {
      if (stratEditing) {
        await mt5Api.strategyUpdate(stratEditing.id, payload);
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

  const handleDeleteStrategy = async (strategy) => {
    if (!stratAccount) return;
    if (!window.confirm(`Hapus strategy symbol "${strategy.symbol}"?`)) return;
    setStratBusyId(strategy.id);
    setStratError('');
    try {
      await mt5Api.strategyDelete(strategy.id);
      await loadStrategies(stratAccount.id);
    } catch (err) {
      setStratError(err.message || 'Gagal menghapus strategy');
    } finally {
      setStratBusyId('');
    }
  };

  const totalAccounts = accounts.length;
  const activeAccounts = accounts.filter((a) => a.is_active).length;
  const expiredAccounts = accounts.filter((a) => a.expires_at && !a.is_active).length;
  const inactiveAccounts = accounts.filter((a) => !a.expires_at).length;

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

        {!loading && (
          <Grid container spacing={2}>
            <Grid size={{ xs: 6, md: 3 }}>
              <SummaryTile label="Total Akun" value={totalAccounts} />
            </Grid>
            <Grid size={{ xs: 6, md: 3 }}>
              <SummaryTile label="Aktif" value={activeAccounts} color="success.main" />
            </Grid>
            <Grid size={{ xs: 6, md: 3 }}>
              <SummaryTile label="Expired" value={expiredAccounts} color="warning.main" />
            </Grid>
            <Grid size={{ xs: 6, md: 3 }}>
              <SummaryTile label="Nonaktif" value={inactiveAccounts} color="text.secondary" />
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
                Tambahkan akun MT5 terlebih dahulu, lalu atur mapping symbol dan lot melalui menu Strategy.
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
                            {initials(acc.name)}
                          </Avatar>
                          <Box sx={{ minWidth: 0, flex: 1 }}>
                            <Typography variant="h5" noWrap>
                              {acc.name}
                            </Typography>
                            <Typography variant="caption" color="text.secondary" noWrap>
                              {acc.broker} · {acc.login}
                            </Typography>
                          </Box>
                          <Chip label={chip.label} size="small" color={chip.color} variant="outlined" sx={{ fontWeight: 600 }} />
                        </Stack>

                        <Divider />

                        <Stack spacing={1}>
                          <InfoRow icon={<AccountBalanceWalletOutlinedIcon />} label="Broker">
                            <Typography variant="body2" noWrap>
                              {acc.broker} · {acc.server}
                            </Typography>
                          </InfoRow>
                          <InfoRow icon={<KeyOutlinedIcon />} label="Login">
                            <Typography variant="body2" noWrap>
                              {acc.login}
                            </Typography>
                          </InfoRow>
                          <InfoRow icon={<KeyOutlinedIcon />} label="Password">
                            <Chip size="small" variant="outlined" label="Tersimpan (terenkripsi)" color="success" />
                          </InfoRow>
                          <InfoRow icon={<AccountBalanceWalletOutlinedIcon />} label="Mata Uang">
                            <Chip size="small" variant="outlined" label={acc.currency || 'USD'} color="primary" />
                          </InfoRow>
                          <InfoRow icon={<LinkOutlinedIcon />} label="Bridge">
                            <Typography variant="body2" color={bridgeText ? 'text.primary' : 'text.secondary'} noWrap>
                              {bridgeText || 'Belum diatur admin'}
                            </Typography>
                          </InfoRow>
                          <InfoRow icon={<CalendarMonthOutlinedIcon />} label="Kadaluarsa">
                            <Typography variant="body2" color="text.secondary">
                              {acc.expires_at ? formatDate(acc.expires_at) : 'Nonaktif (belum ada lisensi)'}
                            </Typography>
                          </InfoRow>
                        </Stack>
                      </Stack>
                    </Box>

                    <Divider />
                    <Stack spacing={1} sx={{ p: 1.5, bgcolor: 'action.hover', mt: 'auto' }}>
                      <Stack direction="row" spacing={1} useFlexGap flexWrap="wrap" alignItems="center">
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
                          variant="contained"
                          color="success"
                          startIcon={<CalendarMonthOutlinedIcon />}
                          onClick={() => navigate('/account/billing', { state: { accountId: acc.id } })}
                          sx={{ textTransform: 'none' }}
                        >
                          Perpanjang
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
                      <Divider flexItem />
                      <Stack direction="row" spacing={1} useFlexGap flexWrap="wrap">
                        <Button
                          size="small"
                          variant="text"
                          startIcon={<CheckCircleOutlineIcon />}
                          onClick={() => openCheck(acc, 'health')}
                          disabled={checking === `${acc.id}:health`}
                          sx={{ textTransform: 'none' }}
                        >
                          {checking === `${acc.id}:health` ? 'Mengecek...' : 'Check Health'}
                        </Button>
                        <Button
                          size="small"
                          variant="text"
                          startIcon={<AccountBalanceWalletOutlinedIcon />}
                          onClick={() => openCheck(acc, 'account')}
                          disabled={checking === `${acc.id}:account`}
                          sx={{ textTransform: 'none' }}
                        >
                          {checking === `${acc.id}:account` ? 'Mengecek...' : 'Check Akun'}
                        </Button>
                      </Stack>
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
              {formError && <Alert severity="error">{formError}</Alert>}
              <TextField
                label="Nama Akun"
                value={form.name}
                onChange={(e) => setField('name', e.target.value)}
                required
                slotProps={{ htmlInput: { name: 'name', maxLength: 100 } }}
              />
              <TextField
                label="Broker"
                value={form.broker}
                onChange={(e) => setField('broker', e.target.value)}
                required
                slotProps={{ htmlInput: { name: 'broker', maxLength: 100 } }}
              />
              <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                <TextField
                  label="Login MT5"
                  value={form.login}
                  onChange={(e) => setField('login', e.target.value)}
                  required={!editing}
                  disabled={Boolean(editing)}
                  fullWidth
                  helperText={editing ? 'Login tidak dapat diubah setelah dibuat.' : ''}
                  slotProps={{ htmlInput: { name: 'login', maxLength: 50 } }}
                />
                <TextField
                  label="Server MT5"
                  value={form.server}
                  onChange={(e) => setField('server', e.target.value)}
                  required={!editing}
                  disabled={Boolean(editing)}
                  fullWidth
                  helperText={editing ? 'Server tidak dapat diubah setelah dibuat.' : ''}
                  slotProps={{ htmlInput: { name: 'server', maxLength: 150 } }}
                />
              </Stack>
              <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                <FormControl fullWidth disabled={Boolean(editing)}>
                  <InputLabel id="account-type-label">Tipe Akun</InputLabel>
                  <Select
                    labelId="account-type-label"
                    label="Tipe Akun"
                    value={form.account_type}
                    onChange={(e) => setField('account_type', e.target.value)}
                  >
                    <MenuItem value="demo">Demo</MenuItem>
                    <MenuItem value="live">Live</MenuItem>
                  </Select>
                </FormControl>
                <FormControl fullWidth>
                  <InputLabel id="account-currency-label">Jenis Mata Uang</InputLabel>
                  <Select
                    labelId="account-currency-label"
                    label="Jenis Mata Uang"
                    value={form.currency}
                    onChange={(e) => setField('currency', e.target.value)}
                  >
                    {currencyOptions.map((option) => (
                      <MenuItem key={option.value} value={option.value}>
                        {option.label}
                      </MenuItem>
                    ))}
                  </Select>
                </FormControl>
              </Stack>
              <TextField
                label={editing ? 'Password MT5 (kosongkan untuk mempertahankan)' : 'Password MT5 Login'}
                type="password"
                value={form.password}
                onChange={(e) => setField('password', e.target.value)}
                required={!editing}
                helperText="Terenkripsi di database; tidak akan ditampilkan kembali."
                slotProps={{ htmlInput: { name: 'password' } }}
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

      <Dialog open={stratOpen} onClose={() => setStratOpen(false)} maxWidth="lg" fullWidth>
        <DialogTitle>
          <Stack direction="row" spacing={1} alignItems="center" justifyContent="space-between">
            <Box>
              <Typography variant="h4">Strategy — {stratAccount?.name}</Typography>
              <Typography variant="body2" color="text.secondary">
                Atur strategy per symbol: arah, lot, mode exit TP/SL atau Trailing, dan opposite close.
              </Typography>
            </Box>
            <Button variant="contained" size="small" startIcon={<AddIcon />} onClick={openAddStrategy}>
              Tambah Symbol Strategy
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
                <Typography variant="subtitle1">Belum ada strategy symbol</Typography>
                <Typography variant="body2" color="text.secondary">
                  Tambahkan konfigurasi strategy untuk satu symbol di akun ini.
                </Typography>
              </Stack>
            ) : (
              <TableContainer component={Card} variant="outlined">
                <Table size="small">
                  <TableHead>
                    <TableRow sx={{ '& th': { bgcolor: 'action.hover', fontWeight: 600 } }}>
                      <TableCell>Symbol</TableCell>
                      <TableCell>Parameter</TableCell>
                      <TableCell>Exit</TableCell>
                      <TableCell>Opposite Close</TableCell>
                      <TableCell>Status</TableCell>
                      <TableCell align="right">Aksi</TableCell>
                    </TableRow>
                  </TableHead>
                  <TableBody>
                    {strategies.map((strategy) => (
                      <TableRow key={strategy.id} hover>
                        <TableCell>
                          <Chip
                            size="small"
                            variant="outlined"
                            color="primary"
                            label={`${strategy.symbol} → ${strategy.broker_symbol}`}
                          />
                        </TableCell>
                        <TableCell>
                          <Typography variant="body2">
                            {directionLabel(strategy.direction)} · lot {strategy.lot}
                          </Typography>
                          <Typography variant="caption" color="text.secondary" display="block">
                            {strategyEntryLabel(strategy)}
                          </Typography>
                        </TableCell>
                        <TableCell>
                          <Typography variant="caption" color="text.secondary">
                            {symbolExitLabel(strategy) || '-'}
                          </Typography>
                        </TableCell>
                        <TableCell>
                          <Chip
                            size="small"
                            variant="outlined"
                            color={strategy.opposite_close ? 'warning' : 'default'}
                            label={strategy.opposite_close ? 'ON' : 'OFF'}
                          />
                        </TableCell>
                        <TableCell>
                          <Chip
                            label={strategy.enabled ? 'Aktif' : 'Nonaktif'}
                            size="small"
                            color={strategy.enabled ? 'success' : 'default'}
                          />
                        </TableCell>
                        <TableCell align="right" sx={{ whiteSpace: 'nowrap' }}>
                          <Button size="small" startIcon={<EditOutlinedIcon />} onClick={() => openEditStrategy(strategy)}>
                            Edit
                          </Button>
                          <Button
                            size="small"
                            color="error"
                            startIcon={<DeleteOutlineIcon />}
                            onClick={() => handleDeleteStrategy(strategy)}
                            disabled={stratBusyId === strategy.id}
                          >
                            Hapus
                          </Button>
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

      <Dialog open={stratFormOpen} onClose={() => setStratFormOpen(false)} maxWidth="md" fullWidth>
        <form onSubmit={handleSubmitStrategy}>
          <DialogTitle>{stratEditing ? 'Edit Strategy Symbol' : 'Tambah Strategy Symbol'}</DialogTitle>
          <DialogContent>
            <Stack spacing={2} sx={{ mt: 1 }}>
              {stratFormError && <Alert severity="error">{stratFormError}</Alert>}
              <Grid container spacing={2}>
                <Grid size={{ xs: 12, sm: 6 }}>
                  <TextField
                    fullWidth
                    label="Symbol Signal (mis. XAUUSD)"
                    value={stratForm.symbol}
                    onChange={(e) => setStratField('symbol', e.target.value)}
                    required
                    slotProps={{ htmlInput: { maxLength: 20 } }}
                  />
                </Grid>
                <Grid size={{ xs: 12, sm: 6 }}>
                  <TextField
                    fullWidth
                    label="Broker Symbol (mis. XAUUSDm)"
                    value={stratForm.broker_symbol}
                    onChange={(e) => setStratField('broker_symbol', e.target.value)}
                    required
                    slotProps={{ htmlInput: { maxLength: 50 } }}
                  />
                </Grid>
                <Grid size={{ xs: 6, sm: 4 }}>
                  <FormControl fullWidth>
                    <InputLabel id="strategy-direction-label">Arah</InputLabel>
                    <Select
                      labelId="strategy-direction-label"
                      label="Arah"
                      value={stratForm.direction}
                      onChange={(e) => setStratField('direction', e.target.value)}
                    >
                      <MenuItem value="long">Long / Buy</MenuItem>
                      <MenuItem value="short">Short / Sell</MenuItem>
                      <MenuItem value="both">Both</MenuItem>
                    </Select>
                  </FormControl>
                </Grid>
                <Grid size={{ xs: 6, sm: 4 }}>
                  <TextField
                    fullWidth
                    label="Lot"
                    type="number"
                    value={stratForm.lot}
                    onChange={(e) => setStratField('lot', e.target.value)}
                    required
                    slotProps={{ htmlInput: { min: '0.01', step: '0.01' } }}
                  />
                </Grid>
                <Grid size={{ xs: 12, sm: 4 }} sx={{ display: 'flex', alignItems: 'center' }}>
                  <FormControlLabel
                    control={
                      <Switch
                        checked={stratForm.enabled}
                        onChange={(e) => setStratField('enabled', e.target.checked)}
                        name="strategy_enabled"
                      />
                    }
                    label="Strategy aktif"
                  />
                </Grid>
                <Grid size={{ xs: 12, sm: 4 }}>
                  <FormControl fullWidth>
                    <InputLabel id="strategy-entry-mode-label">Mode Entry</InputLabel>
                    <Select
                      labelId="strategy-entry-mode-label"
                      label="Mode Entry"
                      value={stratForm.entry_mode}
                      onChange={(e) => {
                        const mode = e.target.value;
                        setStratForm((prev) => ({
                          ...prev,
                          entry_mode: mode,
                          entry_price_ref:
                            mode === 'pending' && !['zone_low', 'zone_high', 'zone_mid'].includes(prev.entry_price_ref)
                              ? 'zone_low'
                              : prev.entry_price_ref
                        }));
                      }}
                    >
                      <MenuItem value="market">Market Order</MenuItem>
                      <MenuItem value="pending">Pending Order (Limit)</MenuItem>
                    </Select>
                  </FormControl>
                </Grid>
                {stratForm.entry_mode === 'pending' ? (
                  <Grid size={{ xs: 12, sm: 4 }}>
                    <FormControl fullWidth>
                      <InputLabel id="strategy-entry-price-ref-label">Harga Pending</InputLabel>
                      <Select
                        labelId="strategy-entry-price-ref-label"
                        label="Harga Pending"
                        value={stratForm.entry_price_ref}
                        onChange={(e) => setStratField('entry_price_ref', e.target.value)}
                      >
                        <MenuItem value="zone_low">Harga Terbaik (Buy = Low, Sell = High)</MenuItem>
                        <MenuItem value="zone_high">Harga Sisi Berlawanan (Buy = High, Sell = Low)</MenuItem>
                        <MenuItem value="zone_mid">Tengah Zona (Mid)</MenuItem>
                      </Select>
                    </FormControl>
                  </Grid>
                ) : (
                  <Grid size={{ xs: 12, sm: 4 }}>
                    <TextField
                      fullWidth
                      label="Max Slippage (points, opsional)"
                      type="number"
                      value={stratForm.max_slippage_points}
                      onChange={(e) => setStratField('max_slippage_points', e.target.value)}
                      helperText="Kosongkan = pakai default bridge/akun"
                      slotProps={{ htmlInput: { min: '0', max: '10000', step: '1' } }}
                    />
                  </Grid>
                )}
                <Grid size={{ xs: 12 }}>
                  <Alert severity="info">
                    {stratForm.entry_mode === 'pending'
                      ? 'Pending order = limit order di harga zona. Harga Terbaik otomatis memilih Low untuk BUY_LIMIT dan High untuk SELL_LIMIT. Fill terjadi di harga diminta atau lebih baik; risiko utama adalah order tidak tereksekusi jika harga tidak menyentuh zona. Slippage market tidak berlaku.'
                      : 'Market order = eksekusi di harga pasar. Slippage dibatasi Max Slippage (deviation points); jika harga bergeser lebih dari batas order bisa ditolak/gagal, jika masih dalam batas TP/SL dihitung dari harga fill aktual sehingga bisa menggeser risk/reward.'}
                  </Alert>
                </Grid>
                <Grid size={{ xs: 12, sm: 4 }}>
                  <FormControl fullWidth>
                    <InputLabel id="strategy-exit-mode-label">Mode Exit</InputLabel>
                    <Select
                      labelId="strategy-exit-mode-label"
                      label="Mode Exit"
                      value={stratForm.exit_mode}
                      onChange={(e) => setStratField('exit_mode', e.target.value)}
                    >
                      <MenuItem value="tp_sl">TP / SL</MenuItem>
                      <MenuItem value="trailing">Trailing</MenuItem>
                    </Select>
                  </FormControl>
                </Grid>

                {stratForm.exit_mode === 'trailing' ? (
                  <>
                    <Grid size={{ xs: 6, sm: 4 }}>
                      <FormControl fullWidth>
                        <InputLabel id="strategy-trail-mode-label">Jenis Trailing</InputLabel>
                        <Select
                          labelId="strategy-trail-mode-label"
                          label="Jenis Trailing"
                          value={stratForm.trail_mode}
                          onChange={(e) => setStratField('trail_mode', e.target.value)}
                        >
                          <MenuItem value="distance">Distance</MenuItem>
                          <MenuItem value="step">Step</MenuItem>
                          <MenuItem value="bep">BEP (Break-Even)</MenuItem>
                        </Select>
                      </FormControl>
                    </Grid>
                    <Grid size={{ xs: 6, sm: 4 }}>
                      <FormControl fullWidth>
                        <InputLabel id="strategy-trail-unit-label">Satuan</InputLabel>
                        <Select
                          labelId="strategy-trail-unit-label"
                          label="Satuan"
                          value={stratForm.trail_unit}
                          onChange={(e) => setStratField('trail_unit', e.target.value)}
                        >
                          <MenuItem value="points">Points</MenuItem>
                          <MenuItem value="pips">Pips</MenuItem>
                        </Select>
                      </FormControl>
                    </Grid>

                    {(stratForm.trail_mode === 'distance' || stratForm.trail_mode === 'step') && (
                      <>
                        {stratForm.trail_mode === 'distance' && (
                          <Grid size={{ xs: 6, sm: 4 }}>
                            <TextField
                              fullWidth
                              label="Trail Distance"
                              type="number"
                              value={stratForm.trail_distance}
                              onChange={(e) => setStratField('trail_distance', e.target.value)}
                              required
                              slotProps={{ htmlInput: { min: '0.01', step: '0.01' } }}
                            />
                          </Grid>
                        )}
                        <Grid size={{ xs: 6, sm: 4 }}>
                          <TextField
                            fullWidth
                            label="Trail Step"
                            type="number"
                            value={stratForm.trail_step}
                            onChange={(e) => setStratField('trail_step', e.target.value)}
                            required={stratForm.trail_mode === 'step'}
                            slotProps={{ htmlInput: { min: '0', step: '0.01' } }}
                          />
                        </Grid>
                        <Grid size={{ xs: 6, sm: 4 }}>
                          <TextField
                            fullWidth
                            label="Trail Activation"
                            type="number"
                            value={stratForm.trail_activation}
                            onChange={(e) => setStratField('trail_activation', e.target.value)}
                            slotProps={{ htmlInput: { min: '0', step: '0.01' } }}
                          />
                        </Grid>
                        <Grid size={{ xs: 6, sm: 4 }}>
                          <TextField
                            fullWidth
                            label="Trail Floor"
                            type="number"
                            value={stratForm.trail_floor}
                            onChange={(e) => setStratField('trail_floor', e.target.value)}
                            slotProps={{ htmlInput: { min: '0', step: '0.01' } }}
                          />
                        </Grid>
                      </>
                    )}

                    {stratForm.trail_mode === 'bep' && (
                      <>
                        <Grid size={{ xs: 6, sm: 4 }}>
                          <TextField
                            fullWidth
                            label="BE Target"
                            type="number"
                            value={stratForm.trail_be_target}
                            onChange={(e) => setStratField('trail_be_target', e.target.value)}
                            required
                            slotProps={{ htmlInput: { min: '0.01', step: '0.01' } }}
                          />
                        </Grid>
                        <Grid size={{ xs: 6, sm: 4 }}>
                          <TextField
                            fullWidth
                            label="BE Offset"
                            type="number"
                            value={stratForm.trail_be_offset}
                            onChange={(e) => setStratField('trail_be_offset', e.target.value)}
                            slotProps={{ htmlInput: { min: '0', step: '0.01' } }}
                          />
                        </Grid>
                      </>
                    )}
                  </>
                ) : null}
                <>
                    <Grid size={{ xs: 12 }}>
                      <Alert severity={stratForm.exit_mode === 'trailing' ? 'warning' : 'info'}>
                        {stratForm.exit_mode === 'trailing'
                          ? 'TP/SL di bawah ini opsional sebagai SL/TP awal. Trail mode step membutuhkan SL awal; BEP membiarkan SL awal sampai target BE.'
                          : 'TP/SL opsional. Kosongkan jika ingin tanpa TP atau tanpa SL.'}
                      </Alert>
                    </Grid>
                    <Grid size={{ xs: 6, sm: 4 }}>
                      <FormControl fullWidth>
                        <InputLabel id="strategy-tp-mode-label">TP Mode</InputLabel>
                        <Select
                          labelId="strategy-tp-mode-label"
                          label="TP Mode"
                          value={stratForm.tp_mode}
                          onChange={(e) => setStratField('tp_mode', e.target.value)}
                        >
                          <MenuItem value="">Tanpa TP</MenuItem>
                          <MenuItem value="pips">Pips</MenuItem>
                          <MenuItem value="percentage">Percentage</MenuItem>
                          <MenuItem value="index_tp">Index TP</MenuItem>
                        </Select>
                      </FormControl>
                    </Grid>
                    <Grid size={{ xs: 6, sm: 4 }}>
                      <TextField
                        fullWidth
                        label="TP Value"
                        type="number"
                        value={stratForm.tp_value}
                        onChange={(e) => setStratField('tp_value', e.target.value)}
                        disabled={!stratForm.tp_mode}
                        required={Boolean(stratForm.tp_mode)}
                        slotProps={{ htmlInput: { min: '0', step: '0.01' } }}
                      />
                    </Grid>
                    <Grid size={{ xs: 6, sm: 4 }}>
                      <FormControl fullWidth>
                        <InputLabel id="strategy-sl-mode-label">SL Mode</InputLabel>
                        <Select
                          labelId="strategy-sl-mode-label"
                          label="SL Mode"
                          value={stratForm.sl_mode}
                          onChange={(e) => setStratField('sl_mode', e.target.value)}
                        >
                          <MenuItem value="">Tanpa SL</MenuItem>
                          <MenuItem value="pips">Pips</MenuItem>
                          <MenuItem value="percentage">Percentage</MenuItem>
                        </Select>
                      </FormControl>
                    </Grid>
                    <Grid size={{ xs: 6, sm: 4 }}>
                      <TextField
                        fullWidth
                        label="SL Value"
                        type="number"
                        value={stratForm.sl_value}
                        onChange={(e) => setStratField('sl_value', e.target.value)}
                        disabled={!stratForm.sl_mode}
                        required={Boolean(stratForm.sl_mode)}
                        slotProps={{ htmlInput: { min: '0', step: '0.01' } }}
                      />
                    </Grid>
                </>
              </Grid>
              <FormControlLabel
                control={
                  <Switch
                    checked={Boolean(stratForm.opposite_close)}
                    onChange={(e) => setStratField('opposite_close', e.target.checked)}
                    name="opposite_close"
                  />
                }
                label="Opposite Close — tutup paksa posisi sebelumnya saat muncul signal berlawanan"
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
          {checkType === 'health' ? 'Check Health Bridge' : 'Check Akun MT5'} — {checkAccount?.name}
        </DialogTitle>
        <DialogContent dividers>
          <Stack spacing={2}>
            {checkAccount && (
              <Typography variant="caption" color="text.secondary">
                {checkAccount.bridge_host
                  ? `${checkAccount.bridge_scheme || 'http'}://${checkAccount.bridge_host}:${checkAccount.bridge_port}${checkAccount.bridge_path || ''}`
                  : 'Bridge belum diatur admin'}
                {checkData?.checked_at ? ` · dicek ${formatDate(checkData.checked_at)}` : ''}
              </Typography>
            )}
            {checkError && <Alert severity="error">{checkError}</Alert>}
            {checkData && checkType === 'health' && (
              <>
                <Alert severity={checkData.healthy ? 'success' : 'error'}>
                  {checkData.healthy
                    ? `Bridge healthy di ${checkData.host}:${checkData.port} · latency ${checkData.latency_ms} ms`
                    : `Bridge tidak sehat: ${checkData.message || 'tidak ada respon'}${checkData.latency_ms !== undefined ? ` (${checkData.latency_ms} ms)` : ''}`}
                </Alert>
                <Stack direction="row" spacing={1} flexWrap="wrap" useFlexGap>
                  <Chip size="small" label={`Host ${checkData.host || '-'}`} variant="outlined" />
                  <Chip size="small" label={`Port ${checkData.port || '-'}`} variant="outlined" />
                  <Chip size="small" label={`Latency ${checkData.latency_ms ?? 0} ms`} variant="outlined" />
                  {checkData.mt5_connected !== undefined && (
                    <Chip size="small" label={`MT5 ${checkData.mt5_connected ? 'connected' : 'disconnected'}`} variant="outlined" />
                  )}
                </Stack>
              </>
            )}
            {checkData && checkType === 'account' && (
              <>
                <Alert severity="success">Akun MT5 berhasil dibaca dari bridge.</Alert>
                {checkData.account ? (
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
            <Button variant="contained" disabled={Boolean(checking)} onClick={() => openCheck(checkAccount, checkType)}>
              {checking ? 'Mengecek...' : 'Cek Ulang'}
            </Button>
          )}
        </DialogActions>
      </Dialog>
</MainCard>
  );
}
