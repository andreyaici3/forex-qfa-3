import { useCallback, useEffect, useState } from 'react';

import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Chip from '@mui/material/Chip';
import CircularProgress from '@mui/material/CircularProgress';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogTitle from '@mui/material/DialogTitle';
import FormControl from '@mui/material/FormControl';
import InputLabel from '@mui/material/InputLabel';
import MenuItem from '@mui/material/MenuItem';
import Select from '@mui/material/Select';
import Stack from '@mui/material/Stack';
import TextField from '@mui/material/TextField';
import Typography from '@mui/material/Typography';

import { orchestratorApi } from 'api/client';

function shortAccountId(id) {
  return String(id || '').slice(0, 8);
}

function portStatusColor(status) {
  if (status === 'succeeded') return 'success';
  if (status === 'failed') return 'error';
  if (status === 'starting' || status === 'queued') return 'warning';
  return 'info';
}

export default function AccountVpsInstallDialog({ account, open, onClose, onInstalled }) {
  const [status, setStatus] = useState(null);
  const [vpsList, setVpsList] = useState([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [busy, setBusy] = useState('');
  const [vpsId, setVpsId] = useState('');
  const [port, setPort] = useState('');
  const [usedPorts, setUsedPorts] = useState([]);
  const [portsLoading, setPortsLoading] = useState(false);
  const [portsError, setPortsError] = useState('');
  const [portsNotice, setPortsNotice] = useState('');

  useEffect(() => {
    if (!open || !account) return undefined;
    let cancelled = false;
    setError('');
    setBusy('');
    setVpsList([]);
    setVpsId('');
    setPort('');
    setUsedPorts([]);
    setPortsError('');
    setPortsNotice('');
    setPortsLoading(false);
    setLoading(true);
    (async () => {
      try {
        const st = await orchestratorApi.status();
        if (cancelled) return;
        setStatus(st);
        if (st?.configured) {
          const data = await orchestratorApi.listVps();
          if (cancelled) return;
          const list = data?.vps || [];
          setVpsList(list);
          if (list.length > 0) setVpsId(list[0].id);
        }
      } catch (err) {
        if (!cancelled) setError(err.message || 'Gagal memuat data orkestrator');
      } finally {
        if (!cancelled) setLoading(false);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [open, account]);

  const loadPorts = useCallback(
    async (targetVps, reroll = false) => {
      if (!targetVps || !account) return;
      setPortsLoading(true);
      setPortsError('');
      setPortsNotice('');
      try {
        const data = await orchestratorApi.vpsPorts(targetVps, {
          mt5_account_id: account.id,
          ...(reroll ? { reroll: 'true' } : {})
        });
        setUsedPorts(data?.used_ports || []);
        if (data?.orchestrator_error) {
          setPortsNotice(`Gagal sinkron daftar port dari orkestrator: ${data.orchestrator_error}`);
        }
        if (data?.suggested_port) setPort(String(data.suggested_port));
      } catch (err) {
        setUsedPorts([]);
        setPortsError(err.message || 'Gagal memuat daftar port VPS');
      } finally {
        setPortsLoading(false);
      }
    },
    [account]
  );

  useEffect(() => {
    if (!open || !status?.configured || !vpsId) return;
    loadPorts(vpsId, false);
  }, [open, status, vpsId, loadPorts]);

  const portNumber = Number(port);
  const portValid = Number.isInteger(portNumber) && portNumber >= 1 && portNumber <= 65535;
  const portConflict = portValid && usedPorts.some((u) => Number(u.port) === portNumber);
  const hasPassword = Boolean(account?.has_mt5_password ?? account?.login);
  const selectedVps = vpsList.find((v) => v.id === vpsId);
  const selectedVpsIp = selectedVps?.ip_address || selectedVps?.last_ip || '';
  const configured = Boolean(status?.configured);
  const loginValue = String(account?.login || '').trim();
  const serverValue = String(account?.server || '').trim();
  const defaultTargetDir = `C:\\mt5\\acc-${shortAccountId(account?.id)}`;
  const defaultTerminalPath = `${defaultTargetDir}\\mt5\\terminal64.exe`;
  const canSubmit =
    configured &&
    hasPassword &&
    loginValue !== '' &&
    serverValue !== '' &&
    vpsId !== '' &&
    portValid &&
    !portConflict &&
    busy !== 'install';

  const submit = async () => {
    if (!canSubmit || !account) return;
    setBusy('install');
    setError('');
    try {
      const data = await orchestratorApi.installAccount(account.id, {
        vps_id: vpsId,
        bridge_port: portNumber
      });
      const jobId = data?.job_id || data?.deployment?.job_id || '';
      if (jobId) {
        try {
          const key = 'qfa_autotrade_orch_install_jobs';
          const prev = JSON.parse(window.localStorage.getItem(key) || '[]');
          const next = [jobId, ...(Array.isArray(prev) ? prev.filter((x) => x !== jobId) : [])].slice(0, 10);
          window.localStorage.setItem(key, JSON.stringify(next));
        } catch {
          // ignore storage error
        }
        window.dispatchEvent(new CustomEvent('orch:job-created', { detail: { job_id: jobId, account_id: account.id } }));
      }
      onInstalled?.(data);
      onClose?.();
    } catch (err) {
      setError(err.message || 'Gagal membuat job pemasangan');
    } finally {
      setBusy('');
    }
  };

  return (
    <Dialog open={open} onClose={busy === 'install' ? undefined : onClose} maxWidth="sm" fullWidth>
      <DialogTitle>
        Pasang MT5 + Bridge — {account?.name || account?.label || account?.login || 'Akun MT5'}
      </DialogTitle>
      <DialogContent dividers>
        {loading ? (
          <Box sx={{ display: 'flex', justifyContent: 'center', py: 4 }}>
            <CircularProgress size={28} />
          </Box>
        ) : !configured ? (
          <Alert severity="warning">
            Orkestrator MT5 belum dikonfigurasi. Isi <code>MT5_ORCHESTRATOR_API_KEY</code> di <code>.env</code> server Go lalu
            restart.
          </Alert>
        ) : (
          <Stack spacing={2} sx={{ pt: 0.5 }}>
            {error && <Alert severity="error">{error}</Alert>}

            <Alert severity={hasPassword ? 'info' : 'warning'}>
              Data akun diisi otomatis dari akun MT5:
              <Box component="ul" sx={{ m: 0, mt: 0.5, pl: 2.5 }}>
                <li>
                  Login: <strong>{loginValue || '(kosong)'}</strong>
                </li>
                <li>
                  Server: <strong>{serverValue || '(kosong)'}</strong>
                </li>
                <li>
                  Password:{' '}
                  <strong>{hasPassword ? 'otomatis dari password MT5 tersimpan (tidak ditampilkan)' : 'belum tersimpan'}</strong>
                </li>
                <li>
                  Terminal path: <strong>{account?.mt5_terminal_path || defaultTerminalPath}</strong>
                </li>
              </Box>
            </Alert>
            {!hasPassword && (
              <Alert severity="error">Password MT5 akun belum diisi. Minta member / lengkapi konfigurasi akun terlebih dahulu.</Alert>
            )}
            {(!loginValue || !serverValue) && (
              <Alert severity="error">Login dan server MT5 akun harus terisi sebelum pemasangan otomatis.</Alert>
            )}

            <FormControl size="small" fullWidth disabled={vpsList.length === 0}>
              <InputLabel id="acct-orch-vps">VPS Tujuan</InputLabel>
              <Select
                labelId="acct-orch-vps"
                label="VPS Tujuan"
                value={vpsId}
                onChange={(e) => setVpsId(e.target.value)}
              >
                {vpsList.map((v) => (
                  <MenuItem key={v.id} value={v.id}>
                    {v.id} {v.name ? `· ${v.name}` : ''} {v.ip_address ? `· ${v.ip_address}` : ''}
                  </MenuItem>
                ))}
              </Select>
            </FormControl>
            {vpsList.length === 0 && (
              <Alert severity="warning">
                Belum ada VPS terdaftar di orkestrator. Tambahkan VPS dulu di panel Orkestrator MT5.
              </Alert>
            )}

            <Stack direction={{ xs: 'column', sm: 'row' }} spacing={1.5} alignItems={{ sm: 'flex-start' }}>
              <TextField
                size="small"
                label="Port Bridge (dipakai sebagai MT5_PORT)"
                value={port}
                onChange={(e) => setPort(e.target.value.replace(/[^0-9]/g, ''))}
                error={Boolean(port) && (!portValid || portConflict)}
                helperText={
                  portConflict
                    ? `Port ${portNumber} sudah dipakai di VPS ini.`
                    : port && !portValid
                      ? 'Port harus 1-65535.'
                      : 'Otomatis disarankan acak bebas dan disimpan ke MT5_PORT akun.'
                }
                sx={{ flex: 1 }}
                slotProps={{ htmlInput: { inputMode: 'numeric', maxLength: 5 } }}
              />
              <Button
                variant="outlined"
                onClick={() => loadPorts(vpsId, true)}
                disabled={!vpsId || portsLoading || busy === 'install'}
                sx={{ whiteSpace: 'nowrap', mt: { sm: 0.5 } }}
              >
                {portsLoading ? 'Mencari...' : 'Acak Port'}
              </Button>
            </Stack>

            {portsError && <Alert severity="warning">{portsError}</Alert>}
            {portsNotice && <Alert severity="warning">{portsNotice}</Alert>}
            <Box>
              <Typography variant="subtitle2" sx={{ mb: 0.75 }}>
                Port sudah terpakai di {vpsId || 'VPS tujuan'}
              </Typography>
              {portsLoading ? (
                <Stack direction="row" spacing={1} alignItems="center">
                  <CircularProgress size={16} />
                  <Typography variant="caption" color="text.secondary">
                    Memuat daftar port...
                  </Typography>
                </Stack>
              ) : usedPorts.length === 0 ? (
                <Typography variant="body2" color="text.secondary">
                  Belum ada port terpakai yang tercatat untuk VPS ini.
                </Typography>
              ) : (
                <Stack direction="row" spacing={0.75} useFlexGap flexWrap="wrap">
                  {usedPorts.map((u) => (
                    <Chip
                      key={`${u.port}-${u.job_id || u.mt5_account_id || 'x'}`}
                      size="small"
                      variant={Number(u.port) === portNumber ? 'filled' : 'outlined'}
                      color={Number(u.port) === portNumber ? 'error' : portStatusColor(u.status)}
                      label={`${u.port} · ${u.account_label || (u.mt5_account_id ? shortAccountId(u.mt5_account_id) : u.job_id || 'deployment')}${u.status ? ` (${u.status})` : ''}`}
                    />
                  ))}
                </Stack>
              )}
              <Typography variant="caption" color="text.secondary" sx={{ display: 'block', mt: 0.75 }}>
                Daftar digabung dari job install di orkestrator dan registry deployment aplikasi ini. Port milik layanan manual di
                luar orkestrator tetap tidak terdeteksi otomatis.
              </Typography>
            </Box>

            <Typography variant="caption" color="text.secondary">
              Target dir akun otomatis: <code>{defaultTargetDir}</code> (MT5 <code>{defaultTargetDir}\mt5</code>, Bridge{' '}
              <code>{defaultTargetDir}\bridge</code>) · Bridge listen{' '}
              <code>0.0.0.0:{portValid ? portNumber : '<port>'}</code> mode production.
              {selectedVpsIp ? (
                <>
                  {' '}
                  Bridge Host akun otomatis diisi <code>{selectedVpsIp}</code> jika akun belum punya bridge_host.
                </>
              ) : (
                ' Setelah job selesai, arahkan Bridge Host/Port akun ke IP VPS.'
              )}
            </Typography>
          </Stack>
        )}
      </DialogContent>
      <DialogActions>
        <Button onClick={onClose} disabled={busy === 'install'}>
          Batal
        </Button>
        <Button variant="contained" onClick={submit} disabled={!canSubmit}>
          {busy === 'install' ? 'Membuat job...' : 'Pasang MT5 + Bridge'}
        </Button>
      </DialogActions>
    </Dialog>
  );
}
