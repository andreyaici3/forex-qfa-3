import { useCallback, useEffect, useState } from 'react';

import Alert from '@mui/material/Alert';
import Avatar from '@mui/material/Avatar';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import FormControl from '@mui/material/FormControl';
import FormControlLabel from '@mui/material/FormControlLabel';
import InputLabel from '@mui/material/InputLabel';
import MenuItem from '@mui/material/MenuItem';
import Select from '@mui/material/Select';
import Switch from '@mui/material/Switch';
import Chip from '@mui/material/Chip';
import CircularProgress from '@mui/material/CircularProgress';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogTitle from '@mui/material/DialogTitle';
import Divider from '@mui/material/Divider';
import Grid from '@mui/material/Grid';
import Table from '@mui/material/Table';
import TableBody from '@mui/material/TableBody';
import TableCell from '@mui/material/TableCell';
import TableContainer from '@mui/material/TableContainer';
import TableRow from '@mui/material/TableRow';
import InputAdornment from '@mui/material/InputAdornment';
import Stack from '@mui/material/Stack';
import TextField from '@mui/material/TextField';
import Typography from '@mui/material/Typography';

import AccountBalanceWalletOutlinedIcon from '@mui/icons-material/AccountBalanceWalletOutlined';
import CalendarMonthOutlinedIcon from '@mui/icons-material/CalendarMonthOutlined';
import ClearIcon from '@mui/icons-material/Clear';
import CloudUploadOutlinedIcon from '@mui/icons-material/CloudUploadOutlined';
import DownloadOutlinedIcon from '@mui/icons-material/DownloadOutlined';
import EmailOutlinedIcon from '@mui/icons-material/EmailOutlined';
import KeyOutlinedIcon from '@mui/icons-material/KeyOutlined';
import RouterOutlinedIcon from '@mui/icons-material/RouterOutlined';
import SearchIcon from '@mui/icons-material/Search';
import SettingsEthernetOutlinedIcon from '@mui/icons-material/SettingsEthernetOutlined';

import AccountVpsInstallDialog from './AccountVpsInstallDialog';
import OrchestratorPanel from './OrchestratorPanel';
import MainCard from 'ui-component/cards/MainCard';
import { bridgeApi, mt5Api } from 'api/client';

function formatDate(v) {
  return v ? new Date(v).toLocaleString('id-ID') : '-';
}

function isExpired(acc) {
  return Boolean(acc?.expires_at) && new Date(acc.expires_at).getTime() < Date.now();
}

function statusChip(acc) {
  if (!acc?.expires_at) return { label: 'Nonaktif', color: 'default' };
  if (isExpired(acc)) return { label: 'Expired', color: 'warning' };
  return { label: 'Aktif', color: 'success' };
}

function dateInputValue(date) {
  const y = date.getFullYear();
  const m = String(date.getMonth() + 1).padStart(2, '0');
  const d = String(date.getDate()).padStart(2, '0');
  return `${y}-${m}-${d}`;
}

function defaultCustomLicenseDate() {
  const d = new Date();
  d.setDate(d.getDate() + 30);
  return dateInputValue(d);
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

function emptyBridgeForm() {
  return {
    scheme: 'http',
    host: '',
    port: '',
    path: '',
    terminal_path: '',
    mt5_port: '',
    default_magic: '20260101',
    default_deviation_points: '20',
    default_comment: 'mt5bridge',
    notify_enabled: true,
    notify_telegram_token: '',
    notify_telegram_chat_id: '',
    notify_webhook_url: '',
    notify_webhook_secret: ''
  };
}

function bridgePayload(form) {
  const payload = {
    scheme: form.scheme || 'http',
    host: (form.host || '').trim(),
    port: Number(form.port) || 0,
    mt5_port: Number(form.mt5_port) || 0,
    default_magic: Number(form.default_magic) || 20260101,
    default_deviation_points: Number(form.default_deviation_points) || 0,
    default_comment: (form.default_comment || '').trim() || 'mt5bridge',
    notify_enabled: Boolean(form.notify_enabled)
  };
  payload.path = (form.path || '').trim();
  payload.terminal_path = (form.terminal_path || '').trim();
  payload.notify_telegram_chat_id = (form.notify_telegram_chat_id || '').trim();
  payload.notify_webhook_url = (form.notify_webhook_url || '').trim();
  if ((form.notify_telegram_token || '').trim()) payload.notify_telegram_token = form.notify_telegram_token.trim();
  if ((form.notify_webhook_secret || '').trim()) payload.notify_webhook_secret = form.notify_webhook_secret.trim();
  return payload;
}

export default function AdminMt5Accounts() {
  const [accounts, setAccounts] = useState([]);
  const [bridges, setBridges] = useState({});
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');
  const [busy, setBusy] = useState('');
  const [secretKey, setSecretKey] = useState('');
  const [query, setQuery] = useState('');
  const [checkOpen, setCheckOpen] = useState(false);
  const [checkType, setCheckType] = useState('');
  const [checkAccount, setCheckAccount] = useState(null);
  const [checkLoading, setCheckLoading] = useState(false);
  const [checkData, setCheckData] = useState(null);
  const [checkError, setCheckError] = useState('');
  const [licenseOpen, setLicenseOpen] = useState(false);
  const [licenseAccount, setLicenseAccount] = useState(null);
  const [licenseMode, setLicenseMode] = useState('months');
  const [licenseMonths, setLicenseMonths] = useState('1');
  const [licenseDays, setLicenseDays] = useState('7');
  const [licenseDate, setLicenseDate] = useState('');
  const [licenseError, setLicenseError] = useState('');
  const [licenseSaving, setLicenseSaving] = useState(false);
  const [dialogAccount, setDialogAccount] = useState(null);
  const [form, setForm] = useState(emptyBridgeForm());
  const [formError, setFormError] = useState('');
  const [saving, setSaving] = useState(false);
  const [installAccount, setInstallAccount] = useState(null);

  const load = useCallback(async () => {
    setError('');
    try {
      const [accData, bridgeData] = await Promise.all([mt5Api.adminList(), bridgeApi.adminList()]);
      const list = accData?.accounts || [];
      const map = {};
      (bridgeData?.bridges || []).forEach((b) => {
        map[b.account_id] = b;
      });
      setAccounts(list);
      setBridges(map);
    } catch (err) {
      setError(err.message || 'Gagal memuat data admin');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  const setField = (name, value) => setForm((prev) => ({ ...prev, [name]: value }));

  const openBridge = (account) => {
    setDialogAccount(account);
    const existing = bridges[account.id];
    setForm(
      existing
        ? {
            scheme: existing.scheme || 'http',
            host: existing.host || '',
            port: String(existing.port || ''),
            path: existing.path || '',
            terminal_path: existing.terminal_path || '',
            mt5_port: existing.mt5_port ? String(existing.mt5_port) : String(existing.port || ''),
            default_magic: String(existing.default_magic ?? 20260101),
            default_deviation_points: String(existing.default_deviation_points ?? 20),
            default_comment: existing.default_comment || 'mt5bridge',
            notify_enabled: existing.notify_enabled ?? true,
            notify_telegram_token: '',
            notify_telegram_chat_id: existing.notify_telegram_chat_id || '',
            notify_webhook_url: existing.notify_webhook_url || '',
            notify_webhook_secret: ''
          }
        : emptyBridgeForm()
    );
    setFormError('');
  };

  const saveBridge = async (event) => {
    event.preventDefault();
    if (!dialogAccount) return;
    const payload = bridgePayload(form);
    if (!payload.host || !payload.port) {
      setFormError('Host dan port wajib diisi.');
      return;
    }
    setSaving(true);
    setFormError('');
    try {
      const existing = bridges[dialogAccount.id];
      if (existing) {
        await bridgeApi.update(dialogAccount.id, payload);
        setSuccess(`Bridge akun "${dialogAccount.name}" berhasil diperbarui.`);
      } else {
        const data = await bridgeApi.create(dialogAccount.id, payload);
        const key = data?.api_key || '';
        if (key) setSecretKey(key);
        setSuccess(`Bridge akun "${dialogAccount.name}" berhasil dibuat.`);
      }
      setDialogAccount(null);
      await load();
    } catch (err) {
      setFormError(err.message || 'Gagal menyimpan bridge');
    } finally {
      setSaving(false);
    }
  };

  const downloadEnv = async (account) => {
    setBusy(`env:${account.id}`);
    setError('');
    try {
      const blob = await bridgeApi.envBlob(account.id);
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `bridge-${account.id}.env`;
      document.body.appendChild(a);
      a.click();
      a.remove();
      URL.revokeObjectURL(url);
    } catch (err) {
      setError(err.message || 'Gagal download .env');
    } finally {
      setBusy('');
    }
  };

  const openLicense = (acc) => {
    setLicenseAccount(acc);
    setLicenseMode('months');
    setLicenseMonths('1');
    setLicenseDays('7');
    setLicenseDate(defaultCustomLicenseDate());
    setLicenseError('');
    setLicenseOpen(true);
  };

  const handleGrantLicense = async (event) => {
    event.preventDefault();
    if (!licenseAccount) return;
    let payload;
    if (licenseMode === 'months') {
      const months = Number(licenseMonths);
      if (!Number.isInteger(months) || months < 1 || months > 120) {
        setLicenseError('Jumlah bulan harus bilangan bulat 1-120.');
        return;
      }
      payload = { months };
    } else if (licenseMode === 'days') {
      const days = Number(licenseDays);
      if (!Number.isInteger(days) || days < 1 || days > 3650) {
        setLicenseError('Jumlah hari harus bilangan bulat 1-3650.');
        return;
      }
      payload = { days };
    } else {
      if (!licenseDate) {
        setLicenseError('Pilih tanggal akhir lisensi.');
        return;
      }
      const end = new Date(`${licenseDate}T23:59:59`);
      if (Number.isNaN(end.getTime()) || end.getTime() <= Date.now()) {
        setLicenseError('Tanggal akhir lisensi harus di masa depan.');
        return;
      }
      payload = { expires_at: end.toISOString() };
    }
    setLicenseError('');
    setLicenseSaving(true);
    try {
      await mt5Api.adminGrantLicense(licenseAccount.id, payload);
      setSuccess(`Lisensi akun "${licenseAccount.name}" berhasil diperbarui.`);
      setLicenseOpen(false);
      await load();
    } catch (err) {
      setLicenseError(err.message || 'Gagal memberikan lisensi');
    } finally {
      setLicenseSaving(false);
    }
  };

  const handleRevokeLicense = async () => {
    if (!licenseAccount) return;
    if (!window.confirm(`Cabut lisensi akun "${licenseAccount.name}"? Akun akan menjadi nonaktif.`)) return;
    setLicenseError('');
    setLicenseSaving(true);
    try {
      await mt5Api.adminRevokeLicense(licenseAccount.id);
      setSuccess(`Lisensi akun "${licenseAccount.name}" dicabut.`);
      setLicenseOpen(false);
      await load();
    } catch (err) {
      setLicenseError(err.message || 'Gagal mencabut lisensi');
    } finally {
      setLicenseSaving(false);
    }
  };

  const rotateKey = async (account) => {
    if (!window.confirm(`Rotate API key bridge "${account.name}"? Key lama langsung tidak berlaku.`)) return;
    setBusy(`rotate:${account.id}`);
    setError('');
    try {
      const data = await bridgeApi.rotateKey(account.id);
      if (data?.api_key) setSecretKey(data.api_key);
      setSuccess(`API key bridge "${account.name}" berhasil di-rotate.`);
    } catch (err) {
      setError(err.message || 'Gagal rotate API key');
    } finally {
      setBusy('');
    }
  };

  const deleteBridge = async (account) => {
    if (!window.confirm(`Hapus bridge akun "${account.name}"?`)) return;
    setBusy(`delete:${account.id}`);
    setError('');
    try {
      await bridgeApi.remove(account.id);
      setSuccess(`Bridge akun "${account.name}" dihapus.`);
      await load();
    } catch (err) {
      setError(err.message || 'Gagal menghapus bridge');
    } finally {
      setBusy('');
    }
  };

  const openCheck = async (account, type) => {
    setCheckAccount(account);
    setCheckType(type);
    setCheckData(null);
    setCheckError('');
    setCheckOpen(true);
    setCheckLoading(true);
    setBusy(`${type}:${account.id}`);
    try {
      const data = type === 'health' ? await bridgeApi.status(account.id) : await bridgeApi.balance(account.id);
      setCheckData(data);
    } catch (err) {
      setCheckError(err.message || (type === 'health' ? 'Bridge tidak bisa dihubungi' : 'Gagal mengambil info akun bridge'));
    } finally {
      setCheckLoading(false);
      setBusy('');
    }
  };

  const formatValue = (value) => {
    if (value === null || value === undefined) return '-';
    if (typeof value === 'boolean') return value ? 'Ya' : 'Tidak';
    if (typeof value === 'number') return value.toLocaleString('id-ID', { maximumFractionDigits: 6 });
    if (typeof value === 'object') return JSON.stringify(value);
    return String(value);
  };

  const healthWarnings = [];
  if (checkData) {
    const rawWarnings = Array.isArray(checkData.warnings) ? checkData.warnings : [];
    rawWarnings.forEach((warning) => healthWarnings.push(String(warning)));
    if (checkData.algo_trading_enabled === false) {
      const alreadyMentionsAlgo = rawWarnings.some((warning) => /algo/i.test(String(warning)));
      if (!alreadyMentionsAlgo) {
        healthWarnings.push('Algo Trading masih mati — aktifkan "Allow Algo Trading" di MT5.');
      }
    }
    if (!checkData.mt5_connected) {
      healthWarnings.push('MT5 belum terhubung ke bridge.');
    }
  }
  const healthCoreRows = checkData
    ? [
        ['Status', checkData.status],
        ['MT5 Connected', checkData.mt5_connected],
        ['Account Available', checkData.account_available],
        ['Algo Trading Enabled', checkData.algo_trading_enabled],
        ['Uptime (detik)', checkData.uptime_s],
        ['Last Error', checkData.last_error || checkData.error]
      ].filter(([, v]) => v !== undefined)
    : [];
  const healthIdentityRows = checkData?.identity
    ? [
        ['App', checkData.identity.app],
        ['Host', checkData.identity.host],
        ['Port', checkData.identity.port],
        ['Mode', checkData.identity.mode]
      ].filter(([, v]) => v !== undefined)
    : [];
  const healthSupervisorRows = checkData?.supervisor
    ? [
        ['State', checkData.supervisor.state],
        ['Connected', checkData.supervisor.connected],
        ['Account Available', checkData.supervisor.account_available],
        ['Disconnects', checkData.supervisor.disconnects],
        ['Reconnect Attempts', checkData.supervisor.reconnect_attempts],
        ['Probe Interval (detik)', checkData.supervisor.probe_interval_s]
      ].filter(([, v]) => v !== undefined)
    : [];
  const healthAccountRows = checkData?.account
    ? [
        ['Login', checkData.account.login],
        ['Server', checkData.account.server],
        ['Currency', checkData.account.currency],
        ['Balance', checkData.account.balance],
        ['Equity', checkData.account.equity],
        ['Profit', checkData.account.profit],
        ['Margin Free', checkData.account.margin_free],
        ['Leverage', checkData.account.leverage]
      ].filter(([, v]) => v !== undefined)
    : [];

  const accountRows = checkData
    ? Object.entries(checkData).filter(([key]) => !['raw', 'raw_response'].includes(key))
    : [];

  const keyword = query.trim().toLowerCase();
  const filteredAccounts = keyword
    ? accounts.filter((acc) =>
        [acc.user_email, acc.user_id, acc.login, acc.name, acc.label, acc.broker, acc.server]
          .filter(Boolean)
          .some((v) => String(v).toLowerCase().includes(keyword))
      )
    : accounts;
  const activeCount = accounts.filter((a) => a.is_active).length;
  const expiredCount = accounts.filter((a) => a.expires_at && !a.is_active).length;
  const inactiveCount = accounts.filter((a) => !a.expires_at).length;

  return (
    <Grid container spacing={2}>
      <Grid size={{ xs: 12 }}>
        <OrchestratorPanel accounts={accounts} />
      </Grid>
      <Grid size={{ xs: 12 }}>
        <MainCard
          title="Admin — Akun MT5"
          secondary={
            <Button size="small" variant="outlined" onClick={load} disabled={loading}>
              Refresh
            </Button>
          }
        >
          <Stack spacing={2.5}>
            {error && (
              <Alert severity="error" onClose={() => setError('')}>
                {error}
              </Alert>
            )}
            {success && (
              <Alert severity="success" onClose={() => setSuccess('')}>
                {success}
              </Alert>
            )}
            {secretKey && (
              <Alert severity="warning" onClose={() => setSecretKey('')}>
                <strong>Bridge API key (hanya tampil sekali):</strong>
                <Box component="code" sx={{ display: 'block', mt: 0.5, wordBreak: 'break-all' }}>
                  {secretKey}
                </Box>
              </Alert>
            )}

            {!loading && accounts.length > 0 && (
              <Stack spacing={2}>
                <Stack direction="row" spacing={1} flexWrap="wrap" useFlexGap>
                  <Chip label={`Total: ${accounts.length}`} variant="outlined" size="small" />
                  <Chip label={`Aktif: ${activeCount}`} color="success" size="small" variant="outlined" />
                  <Chip label={`Expired: ${expiredCount}`} color="warning" size="small" variant="outlined" />
                  <Chip label={`Nonaktif: ${inactiveCount}`} size="small" variant="outlined" />
                </Stack>
                <TextField
                  size="small"
                  fullWidth
                  placeholder="Cari akun user (email) atau login MT5..."
                  value={query}
                  onChange={(e) => setQuery(e.target.value)}
                  slotProps={{
                    htmlInput: { name: 'search', 'aria-label': 'Cari akun user atau login MT5' },
                    input: {
                      startAdornment: (
                        <InputAdornment position="start">
                          <SearchIcon fontSize="small" />
                        </InputAdornment>
                      ),
                      endAdornment: query ? (
                        <InputAdornment position="end">
                          <IconButton size="small" aria-label="Hapus pencarian" onClick={() => setQuery('')}>
                            <ClearIcon fontSize="small" />
                          </IconButton>
                        </InputAdornment>
                      ) : null
                    }
                  }}
                  helperText={
                    keyword
                      ? `${filteredAccounts.length} dari ${accounts.length} akun cocok dengan "${query.trim()}"`
                      : 'Filter berdasarkan email user, nama akun, atau login MT5.'
                  }
                />
              </Stack>
            )}

            {loading ? (
              <Box sx={{ display: 'flex', justifyContent: 'center', py: 4 }}>
                <CircularProgress size={28} />
              </Box>
            ) : accounts.length === 0 ? (
              <Card variant="outlined" sx={{ borderStyle: 'dashed' }}>
                <Stack spacing={1} alignItems="center" sx={{ py: 6, px: 2, textAlign: 'center' }}>
                  <RouterOutlinedIcon color="disabled" sx={{ fontSize: 44 }} />
                  <Typography variant="h5">Belum ada akun MT5 terdaftar</Typography>
                  <Typography variant="body2" color="text.secondary">
                    Akun MT5 yang ditambahkan member akan muncul di sini untuk konfigurasi bridge.
                  </Typography>
                </Stack>
              </Card>
            ) : filteredAccounts.length === 0 ? (
              <Card variant="outlined" sx={{ borderStyle: 'dashed' }}>
                <Stack spacing={1} alignItems="center" sx={{ py: 4, px: 2, textAlign: 'center' }}>
                  <SearchIcon color="disabled" sx={{ fontSize: 38 }} />
                  <Typography variant="subtitle1">Tidak ada akun yang cocok</Typography>
                  <Typography variant="body2" color="text.secondary">
                    Coba kata kunci lain untuk email user atau login MT5.
                  </Typography>
                  <Button size="small" onClick={() => setQuery('')}>
                    Reset pencarian
                  </Button>
                </Stack>
              </Card>
            ) : (
              <Grid container spacing={2}>
                {filteredAccounts.map((acc) => {
                  const chip = statusChip(acc);
                  const bridge = bridges[acc.id];
                  const bridgeHost = bridge
                    ? `${bridge.scheme || 'http'}://${bridge.host}${bridge.port ? `:${bridge.port}` : ''}${bridge.path || ''}`
                    : null;
                  const owner = acc.user_email || acc.user_id;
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
                                  width: 40,
                                  height: 40
                                }}
                              >
                                {initials(acc.name || acc.label)}
                              </Avatar>
                              <Box sx={{ minWidth: 0, flex: 1 }}>
                                <Typography variant="h5" noWrap>
                                  {acc.name || acc.label}
                                </Typography>
                                <Typography variant="caption" color="text.secondary" noWrap>
                                  {acc.broker} · {acc.login}
                                </Typography>
                              </Box>
                              <Stack spacing={0.5} alignItems="flex-end">
                                <Chip label={chip.label} size="small" color={chip.color} variant="outlined" sx={{ fontWeight: 600 }} />
                                <Chip label={acc.currency || 'USD'} size="small" variant="outlined" />
                              </Stack>
                            </Stack>

                            <Divider />

                            <Stack spacing={1}>
                              <InfoRow icon={<EmailOutlinedIcon />} label="User">
                                <Typography variant="body2" noWrap>
                                  {owner || '-'}
                                </Typography>
                              </InfoRow>
                              <InfoRow icon={<SettingsEthernetOutlinedIcon />} label="Server">
                                <Typography variant="body2" noWrap>
                                  {acc.server || '-'}
                                </Typography>
                              </InfoRow>
                              <InfoRow icon={<KeyOutlinedIcon />} label="Password">
                                <Chip size="small" variant="outlined" label="Tersimpan" color="success" />
                              </InfoRow>
                              <InfoRow icon={<AccountBalanceWalletOutlinedIcon />} label="Tipe">
                                <Chip size="small" variant="outlined" label={acc.account_type || '-'} />
                              </InfoRow>
                              <InfoRow icon={<RouterOutlinedIcon />} label="Bridge">
                                <Typography variant="body2" color={bridgeHost ? 'text.primary' : 'text.secondary'} noWrap>
                                  {bridgeHost || 'Belum diatur'}
                                </Typography>
                                <Typography variant="caption" color="text.secondary" noWrap component="div">
                                  API key: {bridge?.has_api_key ? 'tersimpan' : 'belum diisi'}
                                  {bridge?.mt5_port ? ` · .env MT5_PORT ${bridge.mt5_port}` : ''}
                                </Typography>
                                {bridge?.terminal_path && (
                                  <Typography
                                    variant="caption"
                                    color="text.secondary"
                                    noWrap
                                    component="div"
                                    title={bridge.terminal_path}
                                  >
                                    Path: {bridge.terminal_path}
                                  </Typography>
                                )}
                              </InfoRow>
                              <InfoRow icon={<CalendarMonthOutlinedIcon />} label="Lisensi">
                                <Typography variant="body2" color={acc.is_active ? 'text.primary' : 'text.secondary'}>
                                  {acc.expires_at ? formatDate(acc.expires_at) : 'Nonaktif (belum ada lisensi)'}
                                </Typography>
                              </InfoRow>
                            </Stack>
                          </Stack>
                        </Box>

                        <Divider />
                        <Stack direction="row" spacing={1} useFlexGap flexWrap="wrap" sx={{ p: 1.5, bgcolor: 'action.hover', mt: 'auto' }}>
                          <Button
                            size="small"
                            variant="contained"
                            startIcon={<RouterOutlinedIcon />}
                            onClick={() => openBridge(acc)}
                            sx={{ textTransform: 'none' }}
                          >
                            Atur Bridge
                          </Button>
                          <Button
                            size="small"
                            variant="outlined"
                            startIcon={<CloudUploadOutlinedIcon />}
                            onClick={() => setInstallAccount(acc)}
                            sx={{ textTransform: 'none' }}
                          >
                            Pasang ke VPS
                          </Button>
                          {bridge && (
                            <Button
                              size="small"
                              variant="outlined"
                              startIcon={<DownloadOutlinedIcon />}
                              onClick={() => downloadEnv(acc)}
                              disabled={busy === `env:${acc.id}`}
                              sx={{ textTransform: 'none' }}
                            >
                              {busy === `env:${acc.id}` ? 'Menyiapkan...' : 'Download .env'}
                            </Button>
                          )}
                          <Button
                            size="small"
                            variant="outlined"
                            startIcon={<CalendarMonthOutlinedIcon />}
                            onClick={() => openLicense(acc)}
                            sx={{ textTransform: 'none' }}
                          >
                            Lisensi
                          </Button>
                          <Button
                            size="small"
                            variant="outlined"
                            onClick={() => openCheck(acc, 'health')}
                            disabled={busy === `health:${acc.id}`}
                            sx={{ textTransform: 'none' }}
                          >
                            Check Health
                          </Button>
                          <Button
                            size="small"
                            variant="outlined"
                            onClick={() => openCheck(acc, 'account')}
                            disabled={busy === `balance:${acc.id}`}
                            sx={{ textTransform: 'none' }}
                          >
                            Check Akun
                          </Button>
                          {bridge && (
                            <>
                              <Button
                                size="small"
                                variant="outlined"
                                color="warning"
                                onClick={() => rotateKey(acc)}
                                disabled={busy === `rotate:${acc.id}`}
                                sx={{ textTransform: 'none' }}
                              >
                                Rotate Key
                              </Button>
                              <Button
                                size="small"
                                variant="outlined"
                                color="error"
                                onClick={() => deleteBridge(acc)}
                                disabled={busy === `delete:${acc.id}`}
                                sx={{ textTransform: 'none' }}
                              >
                                Hapus Bridge
                              </Button>
                            </>
                          )}
                        </Stack>
                      </Card>
                    </Grid>
                  );
                })}
              </Grid>
            )}
          </Stack>
        </MainCard>
      </Grid>

      <Dialog open={Boolean(dialogAccount)} onClose={() => setDialogAccount(null)} maxWidth="sm" fullWidth>
        <form onSubmit={saveBridge}>
          <DialogTitle>
            {bridges[dialogAccount?.id] ? 'Atur Bridge' : 'Buat Bridge'} — {dialogAccount?.name || 'Akun MT5'}
          </DialogTitle>
          <DialogContent dividers>
            <Stack spacing={2} sx={{ pt: 0.5 }}>
              {formError && <Alert severity="error">{formError}</Alert>}
              <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                <FormControl sx={{ minWidth: 110 }} size="small">
                  <InputLabel id="bridge-scheme-label">Protocol</InputLabel>
                  <Select
                    labelId="bridge-scheme-label"
                    label="Protocol"
                    value={form.scheme || 'http'}
                    onChange={(e) => setField('scheme', e.target.value)}
                  >
                    <MenuItem value="http">HTTP</MenuItem>
                    <MenuItem value="https">HTTPS</MenuItem>
                  </Select>
                </FormControl>
                <TextField
                  label="Host / IP VPS"
                  value={form.host}
                  onChange={(e) => setField('host', e.target.value)}
                  fullWidth
                  required
                  helperText="Tanpa http://; host + port unik antar akun."
                />
                <TextField
                  label="Bridge Port (REST)"
                  type="number"
                  value={form.port}
                  onChange={(e) => setField('port', e.target.value)}
                  fullWidth
                  required
                  helperText="1-65535"
                />
              </Stack>
              <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                <TextField
                  label="MT5 Port (.env)"
                  type="number"
                  value={form.mt5_port}
                  onChange={(e) => setField('mt5_port', e.target.value)}
                  fullWidth
                  helperText="MT5_PORT listen bridge di .env"
                />
                <TextField
                  label="Path (opsional)"
                  value={form.path}
                  onChange={(e) => setField('path', e.target.value)}
                  placeholder="/bridge"
                  fullWidth
                  helperText="Prefix URL API bridge."
                />
              </Stack>
              <TextField
                label="Terminal Path (opsional)"
                value={form.terminal_path}
                onChange={(e) => setField('terminal_path', e.target.value)}
                placeholder={'C:\\mt5\\acc-xxxx\\mt5\\terminal64.exe'}
              />
              <Divider>Trading Defaults (.env)</Divider>
              <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                <TextField
                  label="MT5_DEFAULT_MAGIC"
                  type="number"
                  value={form.default_magic}
                  onChange={(e) => setField('default_magic', e.target.value)}
                  fullWidth
                />
                <TextField
                  label="MT5_DEFAULT_DEVIATION_POINTS"
                  type="number"
                  value={form.default_deviation_points}
                  onChange={(e) => setField('default_deviation_points', e.target.value)}
                  fullWidth
                />
              </Stack>
              <TextField
                label="MT5_DEFAULT_COMMENT"
                value={form.default_comment}
                onChange={(e) => setField('default_comment', e.target.value)}
              />
              <Divider>Notifikasi</Divider>
              <FormControlLabel
                control={
                  <Switch
                    checked={Boolean(form.notify_enabled)}
                    onChange={(e) => setField('notify_enabled', e.target.checked)}
                  />
                }
                label="MT5_NOTIFY_ENABLED"
              />
              <TextField
                label={bridges[dialogAccount?.id] ? 'Telegram Token (kosongkan untuk mempertahankan)' : 'Telegram Token'}
                type="password"
                value={form.notify_telegram_token}
                onChange={(e) => setField('notify_telegram_token', e.target.value)}
              />
              <TextField
                label="Telegram Chat ID"
                value={form.notify_telegram_chat_id}
                onChange={(e) => setField('notify_telegram_chat_id', e.target.value)}
              />
              <TextField
                label="Webhook URL"
                value={form.notify_webhook_url}
                onChange={(e) => setField('notify_webhook_url', e.target.value)}
              />
              <TextField
                label={bridges[dialogAccount?.id] ? 'Webhook Secret (kosongkan untuk mempertahankan)' : 'Webhook Secret'}
                type="password"
                value={form.notify_webhook_secret}
                onChange={(e) => setField('notify_webhook_secret', e.target.value)}
              />
            </Stack>
          </DialogContent>
          <DialogActions>
            <Button onClick={() => setDialogAccount(null)} disabled={saving}>
              Batal
            </Button>
            <Button type="submit" variant="contained" disabled={saving}>
              {saving ? 'Menyimpan...' : 'Simpan'}
            </Button>
          </DialogActions>
        </form>
      </Dialog>

      <Dialog open={licenseOpen} onClose={() => setLicenseOpen(false)} maxWidth="sm" fullWidth>
        <form onSubmit={handleGrantLicense}>
          <DialogTitle>Lisensi — {licenseAccount?.name}</DialogTitle>
          <DialogContent>
            <Stack spacing={2} sx={{ mt: 1 }}>
              {licenseError && <Alert severity="error">{licenseError}</Alert>}
              <Alert severity={licenseAccount?.is_active ? 'success' : 'info'}>
                Status saat ini:{' '}
                <strong>
                  {licenseAccount?.is_active ? 'Aktif' : licenseAccount?.expires_at ? 'Expired' : 'Nonaktif (belum ada lisensi)'}
                </strong>
                <br />
                Lisensi sampai: {formatDate(licenseAccount?.expires_at)}
              </Alert>
              <FormControl fullWidth>
                <InputLabel id="license-mode-label">Cara pemberian lisensi</InputLabel>
                <Select
                  labelId="license-mode-label"
                  label="Cara pemberian lisensi"
                  value={licenseMode}
                  onChange={(e) => setLicenseMode(e.target.value)}
                >
                  <MenuItem value="months">By Bulan</MenuItem>
                  <MenuItem value="days">By Hari</MenuItem>
                  <MenuItem value="custom">Custom sampai tanggal</MenuItem>
                </Select>
              </FormControl>
              {licenseMode === 'months' && (
                <TextField
                  label="Tambah lisensi (bulan)"
                  type="number"
                  value={licenseMonths}
                  onChange={(e) => setLicenseMonths(e.target.value)}
                  required
                  helperText="Dihitung dari expiry aktif; jika sudah expired/nonaktif dari sekarang."
                  slotProps={{ htmlInput: { min: '1', max: '120', step: '1' } }}
                />
              )}
              {licenseMode === 'days' && (
                <TextField
                  label="Tambah lisensi (hari)"
                  type="number"
                  value={licenseDays}
                  onChange={(e) => setLicenseDays(e.target.value)}
                  required
                  helperText="Dihitung dari expiry aktif; jika sudah expired/nonaktif dari sekarang."
                  slotProps={{ htmlInput: { min: '1', max: '3650', step: '1' } }}
                />
              )}
              {licenseMode === 'custom' && (
                <TextField
                  label="Lisensi berlaku sampai"
                  type="date"
                  value={licenseDate}
                  onChange={(e) => setLicenseDate(e.target.value)}
                  required
                  helperText="Berlaku sampai akhir hari yang dipilih (waktu lokal)."
                  slotProps={{ htmlInput: { min: dateInputValue(new Date()) }, inputLabel: { shrink: true } }}
                />
              )}
              <Typography variant="body2" color="text.secondary">
                Akun hanya dianggap aktif jika lisensi ada dan belum lewat. Tanpa lisensi, akun nonaktif walaupun bridge terpasang.
              </Typography>
            </Stack>
          </DialogContent>
          <DialogActions>
            <Button onClick={() => setLicenseOpen(false)} disabled={licenseSaving}>
              Batal
            </Button>
            {licenseAccount?.expires_at && (
              <Button color="error" onClick={handleRevokeLicense} disabled={licenseSaving}>
                Cabut Lisensi
              </Button>
            )}
            <Button type="submit" variant="contained" disabled={licenseSaving}>
              {licenseSaving ? 'Menyimpan...' : 'Beri / Perpanjang'}
            </Button>
          </DialogActions>
        </form>
      </Dialog>

      <Dialog open={checkOpen} onClose={() => (checkLoading ? undefined : setCheckOpen(false))} maxWidth="sm" fullWidth>
        <DialogTitle>
          {checkType === 'health' ? 'Check Health Bridge' : 'Check Akun MT5'} — {checkAccount?.name}
        </DialogTitle>
        <DialogContent dividers>
          <Stack spacing={2}>
            <Typography variant="caption" color="text.secondary">
              {checkAccount?.id ? `Akun ${checkAccount.login || checkAccount.name} · ${checkAccount.server || '-'}` : ''}
            </Typography>
            {checkLoading && (
              <Stack direction="row" spacing={1.5} alignItems="center" sx={{ py: 3, justifyContent: 'center' }}>
                <CircularProgress size={22} />
                <Typography variant="body2" color="text.secondary">
                  Menghubungi bridge...
                </Typography>
              </Stack>
            )}
            {checkError && <Alert severity="error">{checkError}</Alert>}
            {!checkLoading && checkData && checkType === 'health' && (
              <>
                <Alert
                  severity={
                    !checkData.mt5_connected
                      ? 'error'
                      : healthWarnings.length > 0
                        ? 'warning'
                        : 'success'
                  }
                >
                  {!checkData.mt5_connected
                    ? 'Bridge merespon tetapi MT5 belum terhubung.'
                    : healthWarnings.length > 0
                      ? 'Bridge terhubung, tetapi ada peringatan yang perlu dicek.'
                      : 'Bridge healthy.'}
                </Alert>
                {healthWarnings.length > 0 && (
                  <Alert severity="warning">
                    <Typography variant="subtitle2" sx={{ mb: 0.5 }}>
                      Peringatan
                    </Typography>
                    <Box component="ul" sx={{ m: 0, pl: 2.5 }}>
                      {healthWarnings.map((warning, idx) => (
                        <li key={`${idx}-${warning}`}>{warning}</li>
                      ))}
                    </Box>
                  </Alert>
                )}
                <TableContainer component={Card} variant="outlined">
                  <Table size="small">
                    <TableBody>
                      {healthCoreRows.map(([key, value]) => (
                        <TableRow key={key}>
                          <TableCell sx={{ width: '45%', color: 'text.secondary' }}>{key}</TableCell>
                          <TableCell sx={{ fontWeight: 600, wordBreak: 'break-word' }}>
                            {key === 'Algo Trading Enabled' && value === false ? (
                              <Chip size="small" color="error" variant="outlined" label="Tidak (masih mati)" />
                            ) : (
                              formatValue(value)
                            )}
                          </TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </TableContainer>
                {healthIdentityRows.length > 0 && (
                  <Box>
                    <Typography variant="subtitle2" sx={{ mb: 0.75 }}>
                      Identity
                    </Typography>
                    <TableContainer component={Card} variant="outlined">
                      <Table size="small">
                        <TableBody>
                          {healthIdentityRows.map(([key, value]) => (
                            <TableRow key={key}>
                              <TableCell sx={{ width: '45%', color: 'text.secondary' }}>{key}</TableCell>
                              <TableCell sx={{ fontWeight: 600 }}>{formatValue(value)}</TableCell>
                            </TableRow>
                          ))}
                        </TableBody>
                      </Table>
                    </TableContainer>
                  </Box>
                )}
                {healthSupervisorRows.length > 0 && (
                  <Box>
                    <Typography variant="subtitle2" sx={{ mb: 0.75 }}>
                      Supervisor
                    </Typography>
                    <TableContainer component={Card} variant="outlined">
                      <Table size="small">
                        <TableBody>
                          {healthSupervisorRows.map(([key, value]) => (
                            <TableRow key={key}>
                              <TableCell sx={{ width: '45%', color: 'text.secondary' }}>{key}</TableCell>
                              <TableCell sx={{ fontWeight: 600 }}>{formatValue(value)}</TableCell>
                            </TableRow>
                          ))}
                        </TableBody>
                      </Table>
                    </TableContainer>
                  </Box>
                )}
                {healthAccountRows.length > 0 && (
                  <Box>
                    <Typography variant="subtitle2" sx={{ mb: 0.75 }}>
                      Account
                    </Typography>
                    <TableContainer component={Card} variant="outlined">
                      <Table size="small">
                        <TableBody>
                          {healthAccountRows.map(([key, value]) => (
                            <TableRow key={key}>
                              <TableCell sx={{ width: '45%', color: 'text.secondary' }}>{key}</TableCell>
                              <TableCell sx={{ fontWeight: 600 }}>{formatValue(value)}</TableCell>
                            </TableRow>
                          ))}
                        </TableBody>
                      </Table>
                    </TableContainer>
                  </Box>
                )}
              </>
            )}
            {!checkLoading && checkData && checkType === 'account' && (
              <>
                <Alert severity="success">Akun MT5 berhasil dibaca dari bridge.</Alert>
                <TableContainer component={Card} variant="outlined">
                  <Table size="small">
                    <TableBody>
                      {accountRows.map(([key, value]) => (
                        <TableRow key={key}>
                          <TableCell sx={{ width: '45%', color: 'text.secondary', textTransform: 'capitalize' }}>
                            {key.replace(/_/g, ' ')}
                          </TableCell>
                          <TableCell sx={{ fontWeight: 600, wordBreak: 'break-word' }}>{formatValue(value)}</TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </TableContainer>
              </>
            )}
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setCheckOpen(false)} disabled={checkLoading}>
            Tutup
          </Button>
          {checkAccount && !checkLoading && (
            <Button variant="contained" onClick={() => openCheck(checkAccount, checkType)}>
              Cek Ulang
            </Button>
          )}
        </DialogActions>
      </Dialog>

      <AccountVpsInstallDialog
        account={installAccount}
        open={Boolean(installAccount)}
        onClose={() => setInstallAccount(null)}
        onInstalled={async (data) => {
          const jobId = data?.job_id || '';
          setSuccess(`Job pemasangan dibuat${jobId ? ` (job ${jobId})` : ''}.`);
          setInstallAccount(null);
          await load();
        }}
      />
    </Grid>
  );
}
