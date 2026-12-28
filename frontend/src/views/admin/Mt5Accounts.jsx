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
import InputAdornment from '@mui/material/InputAdornment';
import Stack from '@mui/material/Stack';
import Switch from '@mui/material/Switch';
import TextField from '@mui/material/TextField';
import Typography from '@mui/material/Typography';

import CalendarMonthOutlinedIcon from '@mui/icons-material/CalendarMonthOutlined';
import CloudUploadOutlinedIcon from '@mui/icons-material/CloudUploadOutlined';
import ClearIcon from '@mui/icons-material/Clear';
import DownloadOutlinedIcon from '@mui/icons-material/DownloadOutlined';
import SearchIcon from '@mui/icons-material/Search';
import EmailOutlinedIcon from '@mui/icons-material/EmailOutlined';
import KeyOutlinedIcon from '@mui/icons-material/KeyOutlined';
import IconButton from '@mui/material/IconButton';
import PowerSettingsNewOutlinedIcon from '@mui/icons-material/PowerSettingsNewOutlined';
import RouterOutlinedIcon from '@mui/icons-material/RouterOutlined';
import SettingsEthernetOutlinedIcon from '@mui/icons-material/SettingsEthernetOutlined';

import MainCard from 'ui-component/cards/MainCard';
import OrchestratorPanel from './OrchestratorPanel';
import AccountVpsInstallDialog from './AccountVpsInstallDialog';
import { mt5Api } from 'api/client';

function statusChip(acc) {
  if (!acc.enabled) return { label: 'Nonaktif', color: 'default' };
  if (acc.is_active) return { label: 'Aktif', color: 'success' };
  return { label: 'Expired', color: 'warning' };
}

function formatDate(v) {
  return v ? new Date(v).toLocaleString('id-ID') : '-';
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

function generateAPIKey() {
  const bytes = new Uint8Array(24);
  window.crypto.getRandomValues(bytes);
  return Array.from(bytes)
    .map((b) => b.toString(16).padStart(2, '0'))
    .join('');
}

function isBridgeComplete(acc) {
  return Boolean(acc.bridge_host) && Number(acc.bridge_port) > 0 && Number(acc.mt5_port) > 0 && Boolean(acc.has_bridge_api_key);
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

export default function AdminMt5Accounts() {
  const [accounts, setAccounts] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');
  const [busyId, setBusyId] = useState('');
  const [query, setQuery] = useState('');

  const [dialogOpen, setDialogOpen] = useState(false);
  const [editing, setEditing] = useState(null);
  const [form, setForm] = useState({});
  const [formError, setFormError] = useState('');
  const [saving, setSaving] = useState(false);
  const [envBusyId, setEnvBusyId] = useState('');
  const [licenseOpen, setLicenseOpen] = useState(false);
  const [licenseAccount, setLicenseAccount] = useState(null);
  const [licenseMode, setLicenseMode] = useState('months');
  const [licenseMonths, setLicenseMonths] = useState('1');
  const [licenseDays, setLicenseDays] = useState('7');
  const [licenseDate, setLicenseDate] = useState('');
  const [licenseError, setLicenseError] = useState('');
  const [licenseSaving, setLicenseSaving] = useState(false);
  const [installAccount, setInstallAccount] = useState(null);

  const load = useCallback(async () => {
    setError('');
    try {
      const data = await mt5Api.adminList();
      setAccounts(data?.accounts || []);
    } catch (err) {
      setError(err.message || 'Gagal memuat akun MT5');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  const handleInstalled = async (data) => {
    const jobId = data?.job_id || data?.deployment?.job_id || '';
    const port = data?.account_mt5_port || data?.deployment?.bridge_port || '';
    const label = installAccount?.label || installAccount?.login || 'akun MT5';
    const bridgeHost = data?.account_bridge_host || '';
    const warn = data?.warning ? ` Catatan: ${data.warning}` : '';
    setSuccess(
      `Pemasangan MT5 + Bridge untuk ${label} dijadwalkan${jobId ? ` (job ${jobId})` : ''}${port ? ` · port ${port}` : ''}${
        bridgeHost ? ` · bridge host ${bridgeHost}` : ''
      }.${warn}`
    );
    setInstallAccount(null);
    await load();
  };

  const toggle = async (acc) => {
    setBusyId(acc.id);
    setError('');
    try {
      await mt5Api.adminUpdate(acc.id, { enabled: !acc.enabled });
      await load();
    } catch (err) {
      setError(err.message || 'Gagal mengubah status akun');
    } finally {
      setBusyId('');
    }
  };

  const openBridge = (acc) => {
    setEditing(acc);
    setForm({
      bridge_host: acc.bridge_host || '',
      bridge_port: String(acc.bridge_port ?? 0),
      bridge_path: acc.bridge_path || '',
      mt5_port: String(acc.mt5_port || acc.bridge_port || ''),
      mt5_terminal_path: acc.mt5_terminal_path || '',
      mt5_default_magic: String(acc.mt5_default_magic ?? 20260101),
      mt5_default_deviation_points: String(acc.mt5_default_deviation_points ?? 20),
      mt5_default_comment: acc.mt5_default_comment ?? 'mt5bridge',
      mt5_notify_enabled: acc.mt5_notify_enabled ?? true,
      mt5_notify_telegram_token: '',
      mt5_notify_telegram_chat_id: acc.mt5_notify_telegram_chat_id || '',
      mt5_notify_webhook_url: acc.mt5_notify_webhook_url || '',
      mt5_notify_webhook_secret: '',
      bridge_api_key: ''
    });
    setFormError('');
    setDialogOpen(true);
  };

  const setField = (name, value) => setForm((prev) => ({ ...prev, [name]: value }));

  const handleSubmit = async (event) => {
    event.preventDefault();
    if (!editing) return;
    setFormError('');
    setSaving(true);
    const payload = {
      bridge_scheme: (form.bridge_scheme || 'http').toLowerCase(),
      bridge_host: (form.bridge_host || '').trim(),
      bridge_port: Number(form.bridge_port) || 0,
      bridge_path: (form.bridge_path || '').trim(),
      mt5_port: Number(form.mt5_port) || 0,
      mt5_terminal_path: (form.mt5_terminal_path || '').trim(),
      mt5_default_magic: Number(form.mt5_default_magic) || 0,
      mt5_default_deviation_points: Number(form.mt5_default_deviation_points) || 0,
      mt5_default_comment: (form.mt5_default_comment || '').trim(),
      mt5_notify_enabled: Boolean(form.mt5_notify_enabled),
      mt5_notify_telegram_chat_id: (form.mt5_notify_telegram_chat_id || '').trim(),
      mt5_notify_webhook_url: (form.mt5_notify_webhook_url || '').trim()
    };
    if ((form.bridge_api_key || '').trim() !== '') {
      payload.bridge_api_key = form.bridge_api_key.trim();
    }
    if ((form.mt5_notify_telegram_token || '').trim() !== '') {
      payload.mt5_notify_telegram_token = form.mt5_notify_telegram_token.trim();
    }
    if ((form.mt5_notify_webhook_secret || '').trim() !== '') {
      payload.mt5_notify_webhook_secret = form.mt5_notify_webhook_secret.trim();
    }
    try {
      await mt5Api.adminUpdate(editing.id, payload);
      setDialogOpen(false);
      await load();
    } catch (err) {
      setFormError(err.message || 'Gagal menyimpan konfigurasi bridge');
    } finally {
      setSaving(false);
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
    if (!window.confirm(`Cabut lisensi akun "${licenseAccount.label}"?`)) return;
    setLicenseError('');
    setLicenseSaving(true);
    try {
      await mt5Api.adminRevokeLicense(licenseAccount.id);
      setLicenseOpen(false);
      await load();
    } catch (err) {
      setLicenseError(err.message || 'Gagal mencabut lisensi');
    } finally {
      setLicenseSaving(false);
    }
  };

  const handleGenerateAPIKey = () => {
    setField('bridge_api_key', generateAPIKey());
    setFormError('');
  };

  const handleDownloadEnv = async (acc) => {
    setEnvBusyId(acc.id);
    setError('');
    try {
      const data = await mt5Api.adminBridgeEnv(acc.id);
      const content = data?.content || '';
      if (!content) {
        throw new Error('Isi .env kosong');
      }
      const filename = `mt5-bridge-${(acc.label || acc.id).replace(/[^a-zA-Z0-9-_]+/g, '_')}.env`;
      const blob = new Blob([content], { type: 'text/plain;charset=utf-8' });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = filename;
      document.body.appendChild(a);
      a.click();
      a.remove();
      URL.revokeObjectURL(url);
    } catch (err) {
      setError(err.message || 'Gagal generate .env');
    } finally {
      setEnvBusyId('');
    }
  };

  const activeCount = accounts.filter((a) => a.enabled && a.is_active).length;
  const expiredCount = accounts.filter((a) => a.enabled && !a.is_active).length;
  const disabledCount = accounts.filter((a) => !a.enabled).length;

  const keyword = query.trim().toLowerCase();
  const filteredAccounts = keyword
    ? accounts.filter((acc) =>
        [acc.user_email, acc.user_id, acc.login, acc.label, acc.broker, acc.server, acc.mt5_terminal_path]
          .filter(Boolean)
          .some((v) => String(v).toLowerCase().includes(keyword))
      )
    : accounts;

  return (
    <Grid container spacing={2}>
      <Grid size={{ xs: 12 }}>
        <OrchestratorPanel accounts={accounts} />
      </Grid>
      <Grid size={{ xs: 12 }}>
        <MainCard title="Admin — Akun MT5">
          <Stack spacing={2.5}>
        {error && <Alert severity="error">{error}</Alert>}
        {success && (
          <Alert severity="success" onClose={() => setSuccess('')}>
            {success}
          </Alert>
        )}

        {!loading && accounts.length > 0 && (
          <Stack spacing={2}>
            <Stack direction="row" spacing={1} flexWrap="wrap" useFlexGap>
              <Chip label={`Total: ${accounts.length}`} variant="outlined" size="small" />
              <Chip label={`Aktif: ${activeCount}`} color="success" size="small" variant="outlined" />
              <Chip label={`Expired: ${expiredCount}`} color="warning" size="small" variant="outlined" />
              <Chip label={`Nonaktif: ${disabledCount}`} size="small" variant="outlined" />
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
                  : 'Filter berdasarkan email user, label akun, atau login MT5.'
              }
            />
          </Stack>
        )}

        {loading ? (
          <Typography color="text.secondary">Memuat...</Typography>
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
        ) : (
          <>
            {filteredAccounts.length === 0 ? (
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
              const bridgeHost = acc.bridge_host
                ? `${acc.bridge_scheme || 'http'}://${acc.bridge_host}${acc.bridge_port ? `:${acc.bridge_port}` : ''}${acc.bridge_path || ''}`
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
                              bgcolor: acc.enabled && acc.is_active ? 'success.light' : 'grey.200',
                              color: acc.enabled && acc.is_active ? 'success.dark' : 'text.secondary',
                              fontWeight: 700,
                              width: 40,
                              height: 40
                            }}
                          >
                            {(acc.label || 'MT').slice(0, 2).toUpperCase()}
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
                            <Chip
                              size="small"
                              variant="outlined"
                              label={acc.has_mt5_password ? 'Tersimpan' : 'Belum diisi'}
                              color={acc.has_mt5_password ? 'success' : 'default'}
                            />
                          </InfoRow>
                          <InfoRow icon={<RouterOutlinedIcon />} label="Bridge">
                            <Typography variant="body2" color={bridgeHost ? 'text.primary' : 'text.secondary'} noWrap>
                              {bridgeHost || 'Belum diatur'}
                            </Typography>
                            <Typography variant="caption" color="text.secondary" noWrap component="div">
                              API key: {acc.has_bridge_api_key ? 'tersimpan' : 'belum diisi'}
                              {acc.mt5_port ? ` · .env MT5_PORT ${acc.mt5_port}` : ''}
                            </Typography>
                            {acc.mt5_terminal_path && (
                              <Typography variant="caption" color="text.secondary" noWrap component="div" title={acc.mt5_terminal_path}>
                                Path: {acc.mt5_terminal_path}
                              </Typography>
                            )}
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
                      {isBridgeComplete(acc) && (
                        <Button
                          size="small"
                          variant="outlined"
                          startIcon={<DownloadOutlinedIcon />}
                          onClick={() => handleDownloadEnv(acc)}
                          disabled={envBusyId === acc.id}
                          sx={{ textTransform: 'none' }}
                        >
                          {envBusyId === acc.id ? 'Menyiapkan...' : 'Download .env'}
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
                        color={acc.enabled ? 'secondary' : 'success'}
                        startIcon={<PowerSettingsNewOutlinedIcon />}
                        onClick={() => toggle(acc)}
                        disabled={busyId === acc.id}
                        sx={{ textTransform: 'none' }}
                      >
                        {acc.enabled ? 'Nonaktifkan' : 'Aktifkan'}
                      </Button>
                    </Stack>
                  </Card>
                </Grid>
              );
            })}
          </Grid>
            )}
          </>
        )}
      </Stack>

      <Dialog open={dialogOpen} onClose={() => setDialogOpen(false)} maxWidth="sm" fullWidth>
        <form onSubmit={handleSubmit}>
          <DialogTitle>Atur Bridge — {editing?.label}</DialogTitle>
          <DialogContent>
            <Stack spacing={2} sx={{ mt: 1 }}>
              {formError && <Alert severity="error">{formError}</Alert>}
              <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                <FormControl sx={{ minWidth: 120 }} size="small">
                  <InputLabel id="bridge-scheme-label">Protocol</InputLabel>
                  <Select
                    labelId="bridge-scheme-label"
                    label="Protocol"
                    value={form.bridge_scheme || 'http'}
                    onChange={(e) => setField('bridge_scheme', e.target.value)}
                  >
                    <MenuItem value="http">HTTP</MenuItem>
                    <MenuItem value="https">HTTPS</MenuItem>
                  </Select>
                </FormControl>
                <TextField
                  label="Bridge Host (IP/domain VPS)"
                  value={form.bridge_host || ''}
                  onChange={(e) => setField('bridge_host', e.target.value)}
                  fullWidth
                  helperText="Tanpa http:// atau https://; pilih Protocol di samping. Host + port harus unik antar akun."
                  slotProps={{ htmlInput: { name: 'bridge_host' } }}
                />
                <TextField
                  label="Bridge Port"
                  type="number"
                  value={form.bridge_port || ''}
                  onChange={(e) => setField('bridge_port', e.target.value)}
                  fullWidth
                  helperText="Dalam satu VPS, beda instance = beda port."
                  slotProps={{ htmlInput: { name: 'bridge_port', min: '0', max: '65535' } }}
                />
              </Stack>
              <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                <TextField
                  label="MT5 Host (.env)"
                  value="0.0.0.0"
                  fullWidth
                  disabled
                  helperText="Tetap 0.0.0.0 untuk bridge MT5 di VPS."
                  slotProps={{ htmlInput: { name: 'mt5_host' } }}
                />
                <TextField
                  label="MT5 Port (.env)"
                  type="number"
                  value={form.mt5_port || ''}
                  onChange={(e) => setField('mt5_port', e.target.value)}
                  fullWidth
                  helperText="Port listen bridge di file .env (pisah dari Bridge Port REST)."
                  slotProps={{ htmlInput: { name: 'mt5_port', min: '0', max: '65535' } }}
                />
              </Stack>
              <TextField
                label="Path MT5 di VPS (terminal64.exe)"
                value={form.mt5_terminal_path || ''}
                onChange={(e) => setField('mt5_terminal_path', e.target.value)}
                placeholder={'C:\\Program Files\\MetaTrader 5\\terminal64.exe'}
                helperText="Dipakai sebagai MT5_TERMINAL_PATH di file .env bridge."
                slotProps={{ htmlInput: { name: 'mt5_terminal_path' } }}
              />
              <TextField
                label="Bridge Path (opsional)"
                value={form.bridge_path || ''}
                onChange={(e) => setField('bridge_path', e.target.value)}
                helperText="Prefix URL API, mis. /bridge (bukan path file MT5)."
                slotProps={{ htmlInput: { name: 'bridge_path' } }}
              />
              <Stack direction={{ xs: 'column', sm: 'row' }} spacing={1} alignItems={{ sm: 'flex-start' }}>
                <TextField
                  label="Bridge API Key (kosongkan untuk mempertahankan)"
                  type="text"
                  value={form.bridge_api_key || ''}
                  onChange={(e) => setField('bridge_api_key', e.target.value)}
                  fullWidth
                  helperText="Write-only; API key lama tidak bisa ditampilkan ulang."
                  slotProps={{ htmlInput: { name: 'bridge_api_key' } }}
                />
                <Button
                  type="button"
                  variant="outlined"
                  onClick={handleGenerateAPIKey}
                  sx={{ mt: 1, whiteSpace: 'nowrap', textTransform: 'none' }}
                >
                  Generate API Key
                </Button>
              </Stack>
              <Alert severity="info">
                <strong>Protocol + Bridge Host + Bridge Port</strong> = endpoint REST dari Go ke bridge (mis. protocol https + host ngrok + port 80 akan memanggil https://host). <strong>MT5_HOST=0.0.0.0 + MT5 Port</strong> = nilai yang ditulis ke file .env bridge.
                MT5_LOGIN, MT5_PASSWORD, dan MT5_SERVER di file .env diambil dari data akun (password didekripsi saat download).
              </Alert>
              <Divider />
              <Typography variant="subtitle1">Trading Defaults (.env)</Typography>
              <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                <TextField
                  label="MT5_DEFAULT_MAGIC"
                  type="number"
                  value={form.mt5_default_magic ?? ''}
                  onChange={(e) => setField('mt5_default_magic', e.target.value)}
                  fullWidth
                  slotProps={{ htmlInput: { name: 'mt5_default_magic', min: '0' } }}
                />
                <TextField
                  label="MT5_DEFAULT_DEVIATION_POINTS"
                  type="number"
                  value={form.mt5_default_deviation_points ?? ''}
                  onChange={(e) => setField('mt5_default_deviation_points', e.target.value)}
                  fullWidth
                  slotProps={{ htmlInput: { name: 'mt5_default_deviation_points', min: '0' } }}
                />
              </Stack>
              <TextField
                label="MT5_DEFAULT_COMMENT"
                value={form.mt5_default_comment ?? ''}
                onChange={(e) => setField('mt5_default_comment', e.target.value)}
                slotProps={{ htmlInput: { name: 'mt5_default_comment' } }}
              />
              <Divider />
              <Typography variant="subtitle1">Notifikasi (.env)</Typography>
              <FormControlLabel
                control={
                  <Switch
                    checked={Boolean(form.mt5_notify_enabled)}
                    onChange={(e) => setField('mt5_notify_enabled', e.target.checked)}
                    name="mt5_notify_enabled"
                  />
                }
                label="MT5_NOTIFY_ENABLED"
              />
              <TextField
                label={editing?.has_mt5_notify_telegram_token ? 'MT5_NOTIFY_TELEGRAM_TOKEN (kosongkan untuk mempertahankan)' : 'MT5_NOTIFY_TELEGRAM_TOKEN'}
                type="password"
                value={form.mt5_notify_telegram_token || ''}
                onChange={(e) => setField('mt5_notify_telegram_token', e.target.value)}
                helperText="Tersimpan terenkripsi; write-only."
                slotProps={{ htmlInput: { name: 'mt5_notify_telegram_token' } }}
              />
              <TextField
                label="MT5_NOTIFY_TELEGRAM_CHAT_ID"
                value={form.mt5_notify_telegram_chat_id ?? ''}
                onChange={(e) => setField('mt5_notify_telegram_chat_id', e.target.value)}
                slotProps={{ htmlInput: { name: 'mt5_notify_telegram_chat_id' } }}
              />
              <TextField
                label="MT5_NOTIFY_WEBHOOK_URL"
                value={form.mt5_notify_webhook_url ?? ''}
                onChange={(e) => setField('mt5_notify_webhook_url', e.target.value)}
                slotProps={{ htmlInput: { name: 'mt5_notify_webhook_url' } }}
              />
              <TextField
                label={editing?.has_mt5_notify_webhook_secret ? 'MT5_NOTIFY_WEBHOOK_SECRET (kosongkan untuk mempertahankan)' : 'MT5_NOTIFY_WEBHOOK_SECRET'}
                type="password"
                value={form.mt5_notify_webhook_secret || ''}
                onChange={(e) => setField('mt5_notify_webhook_secret', e.target.value)}
                helperText="Tersimpan terenkripsi; write-only."
                slotProps={{ htmlInput: { name: 'mt5_notify_webhook_secret' } }}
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

      <Dialog open={licenseOpen} onClose={() => setLicenseOpen(false)} maxWidth="sm" fullWidth>
        <form onSubmit={handleGrantLicense}>
          <DialogTitle>Lisensi — {licenseAccount?.label}</DialogTitle>
          <DialogContent>
            <Stack spacing={2} sx={{ mt: 1 }}>
              {licenseError && <Alert severity="error">{licenseError}</Alert>}
              <Alert severity={licenseAccount?.is_active ? 'success' : 'info'}>
                Status saat ini: <strong>{licenseAccount?.is_active ? 'Aktif' : licenseAccount?.enabled ? 'Expired' : 'Nonaktif'}</strong>
                <br />
                Lisensi sampai: {formatDate(licenseAccount?.license_expires_at)}
              </Alert>
              <FormControl fullWidth>
                <InputLabel id="license-mode-label">Cara pemberian lisensi</InputLabel>
                <Select
                  labelId="license-mode-label"
                  label="Cara pemberian lisensi"
                  value={licenseMode}
                  onChange={(e) => setLicenseMode(e.target.value)}
                  name="license_mode"
                  inputProps={{ name: 'license_mode' }}
                >
                  <MenuItem value="days">By Hari</MenuItem>
                  <MenuItem value="months">By Bulan</MenuItem>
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
                  helperText="Dihitung dari tanggal expiry yang masih aktif; jika sudah expired dihitung dari sekarang."
                  slotProps={{ htmlInput: { name: 'license_months', min: '1', max: '120', step: '1' } }}
                />
              )}
              {licenseMode === 'days' && (
                <TextField
                  label="Tambah lisensi (hari)"
                  type="number"
                  value={licenseDays}
                  onChange={(e) => setLicenseDays(e.target.value)}
                  required
                  helperText="Dihitung dari tanggal expiry yang masih aktif; jika sudah expired dihitung dari sekarang."
                  slotProps={{ htmlInput: { name: 'license_days', min: '1', max: '3650', step: '1' } }}
                />
              )}
              {licenseMode === 'custom' && (
                <TextField
                  label="Lisensi berlaku sampai"
                  type="date"
                  value={licenseDate}
                  onChange={(e) => setLicenseDate(e.target.value)}
                  required
                  helperText="Berlaku sampai akhir hari yang dipilih (waktu lokal). Mengganti tanggal expiry saat ini."
                  slotProps={{ htmlInput: { name: 'license_date', min: dateInputValue(new Date()) }, inputLabel: { shrink: true } }}
                />
              )}
              <Typography variant="body2" color="text.secondary">
                Memberi lisensi membuat akun dianggap aktif untuk eksekusi dan akses signal penuh (jika enabled).
              </Typography>
            </Stack>
          </DialogContent>
          <DialogActions>
            <Button onClick={() => setLicenseOpen(false)}>Batal</Button>
            {licenseAccount?.license_expires_at && (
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
        </MainCard>
      </Grid>
      <AccountVpsInstallDialog
        account={installAccount}
        open={Boolean(installAccount)}
        onClose={() => setInstallAccount(null)}
        onInstalled={handleInstalled}
      />
    </Grid>
  );
}
