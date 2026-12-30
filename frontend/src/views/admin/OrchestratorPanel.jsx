import { useCallback, useEffect, useState } from 'react';

import Accordion from '@mui/material/Accordion';
import AccordionDetails from '@mui/material/AccordionDetails';
import AccordionSummary from '@mui/material/AccordionSummary';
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
import FormControl from '@mui/material/FormControl';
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
import TextField from '@mui/material/TextField';
import Typography from '@mui/material/Typography';

import AddOutlinedIcon from '@mui/icons-material/AddOutlined';
import ExpandMoreIcon from '@mui/icons-material/ExpandMore';
import BuildOutlinedIcon from '@mui/icons-material/BuildOutlined';
import CloudUploadOutlinedIcon from '@mui/icons-material/CloudUploadOutlined';
import DeleteOutlineIcon from '@mui/icons-material/DeleteOutline';
import DownloadOutlinedIcon from '@mui/icons-material/DownloadOutlined';
import RefreshOutlinedIcon from '@mui/icons-material/RefreshOutlined';

import MainCard from 'ui-component/cards/MainCard';
import ConfirmDialog from 'ui-component/ConfirmDialog';
import { orchestratorApi } from 'api/client';

function toDateValue(v) {
  if (v === undefined || v === null || v === '') return null;
  if (typeof v === 'number') {
    const ms = v < 1e12 ? v * 1000 : v;
    const d = new Date(ms);
    return Number.isNaN(d.getTime()) ? null : d;
  }
  const raw = String(v).trim();
  if (!raw) return null;
  let d = new Date(raw);
  if (Number.isNaN(d.getTime())) d = new Date(raw.replace(' ', 'T'));
  return Number.isNaN(d.getTime()) ? null : d;
}

function formatDate(v) {
  if (v === undefined || v === null || v === '') return '-';
  const d = toDateValue(v);
  return d ? d.toLocaleString('id-ID') : String(v);
}

function pickTime(obj, preferredKeys) {
  if (!obj || typeof obj !== 'object') return null;
  const keys = preferredKeys || [
    'created_at',
    'createdAt',
    'time',
    'timestamp',
    'ts',
    'at',
    'event_time',
    'occurred_at',
    'logged_at',
    'datetime',
    'date',
    'started_at',
    'startedAt',
    'finished_at',
    'finishedAt'
  ];
  for (const key of keys) {
    const v = obj[key];
    if (v !== undefined && v !== null && v !== '') return v;
  }
  for (const [key, value] of Object.entries(obj)) {
    if (/(time|timestamp|date|_at$|At$)/i.test(key) && value !== undefined && value !== null && value !== '') {
      return value;
    }
  }
  return null;
}

function downloadJSON(obj, filename) {
  const blob = new Blob([JSON.stringify(obj, null, 2)], { type: 'application/json' });
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = filename;
  document.body.appendChild(a);
  a.click();
  a.remove();
  URL.revokeObjectURL(url);
}

function eventValue(ev, keys) {
  if (!ev || typeof ev !== 'object') return '-';
  for (const key of keys) {
    const v = ev[key];
    if (v !== undefined && v !== null && v !== '') return v;
  }
  return '-';
}

function CodeSnippet({ children }) {
  const [copied, setCopied] = useState(false);
  const copy = async () => {
    try {
      await navigator.clipboard.writeText(children);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 1500);
    } catch {
      // clipboard tidak tersedia
    }
  };
  return (
    <Box sx={{ position: 'relative', mt: 0.75 }}>
      <Box
        component="pre"
        sx={{
          m: 0,
          p: 1.25,
          pr: 8,
          bgcolor: 'action.hover',
          borderRadius: 1,
          fontSize: 12,
          overflow: 'auto',
          whiteSpace: 'pre-wrap',
          wordBreak: 'break-word'
        }}
      >
        {children}
      </Box>
      <Button size="small" onClick={copy} sx={{ position: 'absolute', top: 4, right: 4, minWidth: 0 }}>
        {copied ? 'Tersalin' : 'Salin'}
      </Button>
    </Box>
  );
}

function TutorialContent() {
  return (
    <Stack spacing={1.5} sx={{ typography: 'body2' }}>
      <Box component="ol" sx={{ m: 0, pl: 2.5, '& li': { mb: 1.25 } }}>
        <li>
          <strong>Siapkan orkestrator & server Go.</strong> Pastikan orkestrator bisa diakses, lalu isi{' '}
          <code>MT5_ORCHESTRATOR_URL</code> dan <code>MT5_ORCHESTRATOR_API_KEY</code> (<code>ORCH_API_KEY</code> dari server
          orkestrator) di <code>.env</code> server Go, kemudian restart server. Status koneksi tampil di panel ini.
        </li>
        <li>
          <strong>Daftarkan Windows VPS.</strong> Klik <strong>Tambah VPS</strong>, isi VPS ID, nama, dan IP VPS (opsional).{' '}
          <em>Agent token hanya tampil sekali</em> di layar — salin atau langsung klik <strong>Download Config Agent</strong>.
        </li>
        <li>
          <strong>Jalankan agent di Windows VPS.</strong> Salin file <code>agent-config-&lt;vps_id&gt;.json</code> ke Windows VPS
          lalu jalankan PowerShell:
          <CodeSnippet>{'vps-windows\install-agent.ps1 -ConfigPath .\agent-config-<vps_id>.json'}</CodeSnippet>
          Agent akan polling job dari orkestrator. Jika agent sudah hidup, kolom <strong>Agent Terakhir Terlihat</strong> pada tabel
          VPS akan terisi.
        </li>
        <li>
          <strong>Pasang MT5 + Bridge dari card akun.</strong> Buka daftar <strong>Admin — Akun MT5</strong> di bawah panel ini,
          klik tombol <strong>Pasang ke VPS</strong> pada akun yang diinginkan. Login, server, password, dan terminal path terisi
          otomatis dari data akun. Cukup pilih <strong>VPS Tujuan</strong> dan <strong>Port</strong> (disarankan otomatis acak
          bebas; daftar port terpakai di VPS tampil di dialog). Port ini otomatis disimpan ke <code>MT5_PORT</code> akun; jika
          akun belum punya <code>bridge_host</code>, IP VPS dipakai sebagai bridge host dan port REST disamakan.
        </li>
        <li>
          <strong>Pantau pemasangan.</strong> Lihat tabel <strong>MT5 Terpasang / Riwayat Install</strong> di panel ini (filter
          VPS/status/jenis job) atau klik job ID untuk melihat detail + events. Tunggu sampai status <code>succeeded</code>. Jika{' '}
          <code>failed</code>, cek kolom Error; port job yang gagal otomatis dilepas setelah status di-refresh.
        </li>
        <li>
          <strong>Upload .env akun MT5.</strong> Di bagian <strong>Upload .env Akun MT5 ke VPS</strong>, pilih VPS tujuan dan akun
          MT5 lalu klik <strong>Upload .env</strong>. Server Go menyusun isi <code>.env</code> dari akun (secret didekripsi
          server-side) dan agen menulisnya ke VPS; kosongkan Install Dir agar otomatis memakai install dir deployment akun.
        </li>
        <li>
          <strong>Restart bridge di Windows VPS.</strong> Sesuai API orkestrator, agent tidak me-restart bridge otomatis setelah
          menulis <code>.env</code> (file lama di-backup ke <code>.env.bak</code>). Restart MT5 bridge secara manual/lewat service
          di VPS agar <code>.env</code> baru dipakai.
        </li>
        <li>
          <strong>Verifikasi & uji.</strong> Pastikan konfigurasi bridge akun mengarah ke{' '}
          <code>http://&lt;IP VPS&gt;:&lt;port&gt;</code>, lalu cek <strong>Check Health</strong> / <strong>Check Akun</strong> di
          card akun MT5 (atau tombol <strong>Sync Bridge</strong> / <strong>Reconcile</strong> di halaman Admin → Bridge). Uji place
          signal dan pantau outbox bridge.
        </li>
      </Box>
      <Alert severity="info" icon={false}>
        <strong>Catatan port:</strong> daftar port terpakai menggabungkan daftar install aktif dari orkestrator + registry
        deployment aplikasi. Port layanan lain yang dipasang manual di luar orkestrator/aplikasi tidak terdeteksi otomatis —
        pilih port di range saran (10000-60000) atau pastikan tidak bentrok. Rotate Token mencabut token agent lama secara
        permanen dan wajib download ulang config agent di Windows VPS.{' '}
        <strong>Hapus Bridge + MT5</strong> (baris MT5 terpasang) membuat job remove_bridge lewat agent untuk menghapus folder
        akun penuh (MT5 + bridge) dan memantau progresnya di baris tersebut; <strong>Tanpa Agent</strong> menandai install
        terhapus paksa tanpa antrean job (folder sudah dihapus manual di VPS). <strong>Hapus VPS</strong> hanya menghapus
        registrasi VPS + riwayat job di orkestrator, file di Windows VPS tidak ikut terhapus.
      </Alert>
    </Stack>
  );
}

const JOB_STORAGE_KEY = 'qfa_autotrade_orch_install_jobs';

export default function OrchestratorPanel({ accounts = [] }) {
  const [status, setStatus] = useState(null);
  const [vpsList, setVpsList] = useState([]);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState('');
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');
  const [secretInfo, setSecretInfo] = useState(null);

  const [vpsDialog, setVpsDialog] = useState(false);
  const [vpsForm, setVpsForm] = useState({ vps_id: '', name: '', ip_address: '' });
  const [vpsError, setVpsError] = useState('');

  const [configVps, setConfigVps] = useState(null);
  const [configDir, setConfigDir] = useState('C:\\mt5agent');

  const [uploadForm, setUploadForm] = useState({ vps_id: '', mt5_account_id: '', install_dir: '' });
  const [uploadError, setUploadError] = useState('');

  const [jobId, setJobId] = useState('');
  const [job, setJob] = useState(null);
  const [events, setEvents] = useState([]);
  const [jobLoading, setJobLoading] = useState(false);
  const [recentJobs, setRecentJobs] = useState(() => {
    try {
      const raw = JSON.parse(window.localStorage.getItem(JOB_STORAGE_KEY) || '[]');
      return Array.isArray(raw) ? raw : [];
    } catch {
      return [];
    }
  });

  const [installs, setInstalls] = useState([]);
  const [installsLoading, setInstallsLoading] = useState(false);
  const [installsError, setInstallsError] = useState('');
  const [installFilter, setInstallFilter] = useState({ vps_id: '', status: '', kind: 'install', include_removed: false });

  const [rawView, setRawView] = useState(null);
  const [confirmDialog, setConfirmDialog] = useState(null);
  const [confirmBusy, setConfirmBusy] = useState(false);

  const rememberJob = useCallback((id) => {
    if (!id) return;
    setRecentJobs((prev) => {
      const next = [id, ...prev.filter((x) => x !== id)].slice(0, 10);
      try {
        window.localStorage.setItem(JOB_STORAGE_KEY, JSON.stringify(next));
      } catch {
        // ignore storage error
      }
      return next;
    });
  }, []);

  const loadOrchestrator = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      const st = await orchestratorApi.status();
      setStatus(st);
      if (st?.configured) {
        const data = await orchestratorApi.listVps();
        setVpsList(data?.vps || []);
      } else {
        setVpsList([]);
      }
    } catch (err) {
      setError(err.message || 'Gagal memuat status orkestrator');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    loadOrchestrator();
  }, [loadOrchestrator]);

  useEffect(() => {
    if (vpsList.length > 0) {
      setUploadForm((f) => (f.vps_id ? f : { ...f, vps_id: vpsList[0].id }));
    }
  }, [vpsList]);

  const loadInstalls = useCallback(async () => {
    if (!status?.configured) return;
    setInstallsLoading(true);
    setInstallsError('');
    try {
      const params = {};
      if (installFilter.vps_id) params.vps_id = installFilter.vps_id;
      if (installFilter.status) params.status = installFilter.status;
      if (installFilter.kind) params.kind = installFilter.kind;
      if (installFilter.include_removed) params.include_removed = 'true';
      const data = await orchestratorApi.listInstalls(params);
      setInstalls(data?.installs || (Array.isArray(data) ? data : []));
    } catch (err) {
      setInstalls([]);
      setInstallsError(err.message || 'Gagal memuat daftar install orkestrator');
    } finally {
      setInstallsLoading(false);
    }
  }, [status, installFilter]);

  useEffect(() => {
    loadInstalls();
  }, [loadInstalls]);

  useEffect(() => {
    const hasActiveRemoval = installs.some((it) => {
      const st = String(it.removal?.status || '').toLowerCase();
      return st === 'queued' || st === 'claimed' || st === 'running';
    });
    if (!hasActiveRemoval || !status?.configured) return undefined;
    const timer = window.setInterval(() => {
      loadInstalls();
    }, 3000);
    return () => window.clearInterval(timer);
  }, [installs, status, loadInstalls]);

  const createVPS = async () => {
    setVpsError('');
    if (vpsForm.vps_id && !/^[A-Za-z0-9_-]{3,40}$/.test(vpsForm.vps_id.trim())) {
      setVpsError('vps_id harus 3-40 karakter [A-Za-z0-9_-]');
      return;
    }
    setBusy('create-vps');
    try {
      const data = await orchestratorApi.createVps({
        vps_id: vpsForm.vps_id.trim(),
        name: vpsForm.name.trim(),
        ip_address: vpsForm.ip_address.trim()
      });
      const created = data?.vps;
      setVpsDialog(false);
      setVpsForm({ vps_id: '', name: '', ip_address: '' });
      if (created?.agent_token) {
        setSecretInfo({ type: 'created', vps_id: created.vps_id, agent_token: created.agent_token });
      }
      setSuccess(`VPS ${created?.vps_id || ''} berhasil didaftarkan.`);
      setError('');
      await loadOrchestrator();
    } catch (err) {
      setVpsError(err.message || 'Gagal mendaftarkan VPS');
    } finally {
      setBusy('');
    }
  };

  const downloadAgentConfig = async (vpsId, installDir) => {
    setBusy(`config:${vpsId}`);
    setError('');
    try {
      const data = await orchestratorApi.agentConfig(vpsId, installDir);
      if (!data?.config) throw new Error('Config agent kosong');
      downloadJSON(data.config, `agent-config-${vpsId}.json`);
      setConfigVps(null);
      setSuccess(`Config agent ${vpsId} berhasil diunduh.`);
    } catch (err) {
      setError(err.message || 'Gagal mengambil config agent');
    } finally {
      setBusy('');
    }
  };

  const rotateToken = async (vps) => {
    const ok = window.confirm(
      `Rotate agent token untuk ${vps.id}? Token lama langsung dicabut dan agent di VPS harus memakai config/token baru.`
    );
    if (!ok) return;
    setBusy(`rotate:${vps.id}`);
    setError('');
    setSuccess('');
    try {
      const data = await orchestratorApi.rotateToken(vps.id);
      const token = data?.token;
      if (token?.agent_token) {
        setSecretInfo({ type: 'rotated', vps_id: vps.id, agent_token: token.agent_token });
      }
      setSuccess(`Token agent ${vps.id} berhasil di-rotate.`);
      await loadOrchestrator();
    } catch (err) {
      setError(err.message || 'Gagal rotate token agent');
    } finally {
      setBusy('');
    }
  };

  const closeConfirmDialog = () => {
    if (!confirmBusy) setConfirmDialog(null);
  };

  const handleConfirmDialog = async () => {
    if (!confirmDialog) return;
    setConfirmBusy(true);
    try {
      await confirmDialog.onConfirm();
      setConfirmDialog(null);
    } catch (err) {
      setConfirmDialog((prev) => (prev ? { ...prev, error: err.message || 'Aksi gagal' } : prev));
    } finally {
      setConfirmBusy(false);
    }
  };

  const requestDeleteVPS = (vps) => {
    setConfirmDialog({
      title: 'Hapus VPS dari Daftar',
      message:
        `VPS "${vps.id}" akan dihapus dari daftar orkestrator beserta seluruh riwayat job/event dan .env tersimpan. ` +
        'Token agent langsung tidak berlaku. File MT5/bridge di Windows VPS TIDAK ikut terhapus — gunakan tombol "Hapus Bridge + MT5" ' +
        'pada baris MT5 terpasang bila ingin membersihkan folder akun lewat agent terlebih dahulu.',
      confirmLabel: 'Hapus VPS',
      onConfirm: async () => {
        setBusy(`delete-vps:${vps.id}`);
        setError('');
        setSuccess('');
        try {
          await orchestratorApi.deleteVps(vps.id);
          setSuccess(`VPS ${vps.id} dihapus dari daftar orkestrator. File bridge/MT5 di Windows VPS tidak dihapus.`);
          if (configVps?.id === vps.id) setConfigVps(null);
          if (uploadForm.vps_id === vps.id) setUploadForm((f) => ({ ...f, vps_id: '' }));
          await loadOrchestrator();
          await loadInstalls();
        } catch (err) {
          const msg = err.message || 'Gagal menghapus VPS';
          setError(msg);
          throw new Error(msg);
        } finally {
          setBusy('');
        }
      }
    });
  };

  const requestRemoveBridge = (target, force = false) => {
    const it = target?.vps_id ? target : null;
    const vpsId = it ? it.vps_id : target?.id;
    if (!vpsId) return;
    if (it && ((it.kind && it.kind !== 'install') || it.status !== 'succeeded')) return;
    const folder = it ? it.account_dir || it.mt5_target_dir || it.install_dir || '-' : 'bridge sukses terakhir';
    setConfirmDialog({
      title: force ? 'Hapus Paksa Tanpa Agent' : 'Hapus Bridge + MT5',
      message: force
        ? `Install pada VPS "${vpsId}" di folder "${folder}" akan ditandai terhapus TANPA membuat job ke agent Windows. ` +
          'Gunakan ini hanya bila folder MT5 + bridge sudah dihapus manual di VPS. Port dan folder akun langsung bebas dipakai lagi.'
        : `Folder akun "${folder}" pada VPS "${vpsId}" akan dihapus lewat agent (job remove_bridge). ` +
          'Agent menghapus folder akun penuh berisi MT5 + bridge (termasuk .venv dan .env). ' +
          'Pastikan proses MT5/bridge sudah dihentikan di Windows VPS. Job install sumber ditandai terhapus setelah job sukses.',
      confirmLabel: force ? 'Hapus Paksa' : 'Hapus Bridge + MT5',
      onConfirm: async () => {
        setBusy(`remove-bridge:${it ? it.job_id : vpsId}${force ? ':force' : ''}`);
        setError('');
        setSuccess('');
        try {
          const data = await orchestratorApi.deleteVpsBridge(vpsId, {
            install_dir: it?.install_dir || undefined,
            job_id: it?.job_id || undefined,
            force: force ? 'true' : undefined
          });
          const jid = data?.job_id || data?.result?.job_id || '';
          setSuccess(
            data?.result?.message ||
              (force
                ? `Install ${vpsId} (${folder}) ditandai terhapus paksa tanpa agent.`
                : `Permintaan hapus bridge + MT5 ${vpsId} (${folder}) masuk antrean${jid ? ` sebagai job ${jid}` : ''}.`)
          );
          if (jid) {
            setJobId(jid);
            rememberJob(jid);
            await loadJob(jid);
          }
          await loadInstalls();
          await loadOrchestrator();
        } catch (err) {
          const msg = err.message || 'Gagal menghapus bridge';
          setError(msg);
          throw new Error(msg);
        } finally {
          setBusy('');
        }
      }
    });
  };

  const loadJob = useCallback(
    async (targetId) => {
      const id = String(targetId || '').trim();
      if (!id) {
        setError('Job ID wajib diisi');
        return;
      }
      setJobLoading(true);
      setError('');
      try {
        const [jobData, eventsData] = await Promise.all([
          orchestratorApi.getInstall(id),
          orchestratorApi.getInstallEvents(id)
        ]);
        setJob(jobData?.job || null);
        let rawEvents = eventsData?.events;
        if (rawEvents && !Array.isArray(rawEvents) && typeof rawEvents === 'object') {
          if (Array.isArray(rawEvents.events)) rawEvents = rawEvents.events;
          else if (Array.isArray(rawEvents.items)) rawEvents = rawEvents.items;
          else if (Array.isArray(rawEvents.data)) rawEvents = rawEvents.data;
        }
        setEvents(Array.isArray(rawEvents) ? rawEvents : rawEvents ? [rawEvents] : []);
        setJobId(id);
        rememberJob(id);
      } catch (err) {
        setJob(null);
        setEvents([]);
        setError(err.message || 'Gagal memuat job pemasangan');
      } finally {
        setJobLoading(false);
      }
    },
    [rememberJob]
  );

  useEffect(() => {
    const onJobCreated = (ev) => {
      const newJobId = ev?.detail?.job_id;
      if (!newJobId) return;
      setSuccess(`Job pemasangan dibuat: ${newJobId}. Memuat status...`);
      setJobId(newJobId);
      rememberJob(newJobId);
      loadJob(newJobId);
      loadInstalls();
    };
    window.addEventListener('orch:job-created', onJobCreated);
    return () => window.removeEventListener('orch:job-created', onJobCreated);
  }, [rememberJob, loadJob, loadInstalls]);

  const uploadEnv = async () => {
    setUploadError('');
    if (!uploadForm.vps_id) {
      setUploadError('Pilih VPS tujuan');
      return;
    }
    if (!uploadForm.mt5_account_id) {
      setUploadError('Pilih akun MT5 sumber .env');
      return;
    }
    setBusy('upload-env');
    try {
      const data = await orchestratorApi.uploadEnv(uploadForm.vps_id, {
        mt5_account_id: uploadForm.mt5_account_id,
        install_dir: uploadForm.install_dir.trim() || undefined
      });
      const jid = data?.job_id || data?.result?.job_id || '';
      setSuccess(data?.result?.message || `File .env diunggah ke ${uploadForm.vps_id}. Agen akan menulis ke VPS; bridge tidak restart otomatis.`);
      setError('');
      if (jid) {
        setJobId(jid);
        rememberJob(jid);
        await loadJob(jid);
      }
    } catch (err) {
      setUploadError(err.message || 'Gagal upload .env ke VPS');
    } finally {
      setBusy('');
    }
  };

  const callArtifacts = async (action) => {
    setBusy(`artifacts:${action}`);
    setError('');
    setSuccess('');
    try {
      const data = action === 'build' ? await orchestratorApi.buildArtifacts(false) : await orchestratorApi.manifest();
      setRawView({
        title: action === 'build' ? 'Build Artifacts' : 'Manifest Artifacts',
        data: action === 'build' ? data?.result : data?.manifest
      });
    } catch (err) {
      setError(err.message || 'Gagal memanggil artifacts orkestrator');
    } finally {
      setBusy('');
    }
  };

  const configured = Boolean(status?.configured);
  const jobStatus = job ? eventValue(job, ['status', 'state', 'phase']) : '-';

  return (
    <MainCard
      title="Orkestrator MT5 — VPS, Pemasangan & .env Bridge"
      secondary={
        <Button size="small" variant="outlined" startIcon={<RefreshOutlinedIcon />} onClick={loadOrchestrator} disabled={loading}>
          Refresh
        </Button>
      }
    >
      <Stack spacing={2}>
        {error && <Alert severity="error">{error}</Alert>}
        {success && <Alert severity="success">{success}</Alert>}

        <Accordion defaultExpanded disableGutters variant="outlined">
          <AccordionSummary expandIcon={<ExpandMoreIcon />}>
            <Typography variant="subtitle2">Panduan / Tutorial Pemasangan MT5 + Bridge</Typography>
          </AccordionSummary>
          <AccordionDetails>
            <TutorialContent />
          </AccordionDetails>
        </Accordion>

        {loading && !status ? (
          <Box sx={{ display: 'flex', justifyContent: 'center', py: 3 }}>
            <CircularProgress size={28} />
          </Box>
        ) : !configured ? (
          <Alert severity="warning">
            Orkestrator MT5 belum dikonfigurasi. Isi <code>MT5_ORCHESTRATOR_URL</code> dan <code>MT5_ORCHESTRATOR_API_KEY</code>{' '}
            di <code>.env</code> server Go lalu restart server. URL default:{' '}
            <code>{status?.base_url || '-'}</code>. Docs API:{' '}
            {status?.docs_url ? (
              <a href={status.docs_url} target="_blank" rel="noreferrer">
                {status.docs_url}
              </a>
            ) : (
              '-'
            )}
          </Alert>
        ) : (
          <>
            <Alert severity={status?.healthy ? 'success' : 'warning'}>
              Orkestrator: <code>{status?.base_url}</code> · health {status?.healthy ? 'OK' : `gagal (${status?.health_error || '-'})`} ·{' '}
              <a href={status?.docs_url} target="_blank" rel="noreferrer">
                Swagger Docs
              </a>
            </Alert>

            {secretInfo && (
              <Alert severity="warning">
                <strong>{secretInfo.type === 'created' ? 'VPS terdaftar' : 'Token agent baru'} — {secretInfo.vps_id}</strong>
                <Typography variant="body2" sx={{ mt: 0.5, mb: 1 }}>
                  Agent token hanya ditampilkan sekali ini. Salin sekarang atau unduh config agent lalu sinkronkan ke Windows VPS.
                </Typography>
                <Box
                  component="code"
                  sx={{ display: 'block', p: 1, bgcolor: 'action.hover', borderRadius: 1, wordBreak: 'break-all', fontSize: 12 }}
                >
                  {secretInfo.agent_token}
                </Box>
                <Stack direction="row" spacing={1} sx={{ mt: 1 }}>
                  <Button
                    size="small"
                    variant="outlined"
                    startIcon={<DownloadOutlinedIcon />}
                    onClick={() => downloadAgentConfig(secretInfo.vps_id, 'C:\\mt5agent')}
                    disabled={busy === `config:${secretInfo.vps_id}`}
                  >
                    Download Config Agent
                  </Button>
                  <Button size="small" onClick={() => setSecretInfo(null)}>
                    Tutup
                  </Button>
                </Stack>
              </Alert>
            )}

            <Stack direction={{ xs: 'column', sm: 'row' }} spacing={1}>
              <Button variant="contained" startIcon={<AddOutlinedIcon />} onClick={() => setVpsDialog(true)}>
                Tambah VPS
              </Button>
              <Button
                variant="outlined"
                startIcon={<BuildOutlinedIcon />}
                onClick={() => callArtifacts('manifest')}
                disabled={busy === 'artifacts:manifest'}
              >
                Manifest Artifacts
              </Button>
              <Button
                variant="outlined"
                color="warning"
                startIcon={<BuildOutlinedIcon />}
                onClick={() => {
                  if (window.confirm('Build artifacts MT5/bridge di orkestrator sekarang? Proses ini bisa memakan waktu.')) {
                    callArtifacts('build');
                  }
                }}
                disabled={busy === 'artifacts:build'}
              >
                Build Artifacts
              </Button>
            </Stack>

            <Box>
              <Typography variant="subtitle1" sx={{ mb: 1 }}>
                Daftar VPS Terdaftar ({vpsList.length})
              </Typography>
              {vpsList.length === 0 ? (
                <Typography variant="body2" color="text.secondary">
                  Belum ada VPS terdaftar di orkestrator.
                </Typography>
              ) : (
                <TableContainer>
                  <Table size="small">
                    <TableHead>
                      <TableRow>
                        <TableCell>VPS ID</TableCell>
                        <TableCell>Nama</TableCell>
                        <TableCell>IP / Last IP</TableCell>
                        <TableCell>Agent Terakhir Terlihat</TableCell>
                        <TableCell>Token Prefix</TableCell>
                        <TableCell>Dibuat</TableCell>
                        <TableCell align="right">Aksi</TableCell>
                      </TableRow>
                    </TableHead>
                    <TableBody>
                      {vpsList.map((v) => (
                        <TableRow key={v.id} hover>
                          <TableCell>
                            <Typography variant="body2" fontWeight={600} sx={{ fontFamily: 'monospace' }}>
                              {v.id}
                            </Typography>
                          </TableCell>
                          <TableCell>{v.name || '-'}</TableCell>
                          <TableCell>
                            <Typography variant="body2">{v.ip_address || '-'}</Typography>
                            {v.last_ip && v.last_ip !== v.ip_address && (
                              <Typography variant="caption" color="text.secondary" display="block">
                                last: {v.last_ip}
                              </Typography>
                            )}
                          </TableCell>
                          <TableCell>
                            {v.last_seen_at ? (
                              formatDate(v.last_seen_at)
                            ) : (
                              <Chip size="small" label="Belum terlihat" variant="outlined" />
                            )}
                          </TableCell>
                          <TableCell sx={{ fontFamily: 'monospace' }}>{v.token_prefix || '-'}</TableCell>
                          <TableCell>{formatDate(v.created_at)}</TableCell>
                          <TableCell align="right">
                            <Stack direction="row" spacing={0.5} justifyContent="flex-end">
                              <Button
                                size="small"
                                startIcon={<DownloadOutlinedIcon />}
                                onClick={() => {
                                  setConfigVps(v);
                                  setConfigDir('C:\\mt5agent');
                                }}
                                disabled={busy === `config:${v.id}`}
                              >
                                Config Agent
                              </Button>
                              <Button
                                size="small"
                                color="warning"
                                onClick={() => rotateToken(v)}
                                disabled={busy === `rotate:${v.id}`}
                              >
                                Rotate Token
                              </Button>
                              <Button
                                size="small"
                                color="error"
                                startIcon={<DeleteOutlineIcon />}
                                onClick={() => requestDeleteVPS(v)}
                                disabled={busy === `delete-vps:${v.id}`}
                              >
                                {busy === `delete-vps:${v.id}` ? 'Menghapus...' : 'Hapus VPS'}
                              </Button>
                            </Stack>
                          </TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </TableContainer>
              )}
            </Box>

            <Divider />

            <Box>
              <Stack direction={{ xs: 'column', sm: 'row' }} spacing={1} alignItems={{ sm: 'center' }} justifyContent="space-between" sx={{ mb: 1 }}>
                <Typography variant="subtitle1">
                  MT5 Terpasang / Riwayat Install ({installs.length})
                </Typography>
                <Button
                  size="small"
                  variant="outlined"
                  startIcon={<RefreshOutlinedIcon />}
                  onClick={loadInstalls}
                  disabled={installsLoading}
                >
                  Refresh
                </Button>
              </Stack>
              <Stack direction={{ xs: 'column', md: 'row' }} spacing={1.5} sx={{ mb: 1.5 }}>
                <FormControl size="small" sx={{ minWidth: 170 }}>
                  <InputLabel id="orch-install-filter-vps">Filter VPS</InputLabel>
                  <Select
                    labelId="orch-install-filter-vps"
                    label="Filter VPS"
                    value={installFilter.vps_id}
                    onChange={(e) => setInstallFilter({ ...installFilter, vps_id: e.target.value })}
                  >
                    <MenuItem value="">Semua VPS</MenuItem>
                    {vpsList.map((v) => (
                      <MenuItem key={v.id} value={v.id}>
                        {v.id} {v.name ? `· ${v.name}` : ''}
                      </MenuItem>
                    ))}
                  </Select>
                </FormControl>
                <FormControl size="small" sx={{ minWidth: 140 }}>
                  <InputLabel id="orch-install-filter-status">Filter Status</InputLabel>
                  <Select
                    labelId="orch-install-filter-status"
                    label="Filter Status"
                    value={installFilter.status}
                    onChange={(e) => setInstallFilter({ ...installFilter, status: e.target.value })}
                  >
                    <MenuItem value="">Semua status</MenuItem>
                    <MenuItem value="succeeded">succeeded</MenuItem>
                    <MenuItem value="running">running</MenuItem>
                    <MenuItem value="queued">queued</MenuItem>
                    <MenuItem value="failed">failed</MenuItem>
                  </Select>
                </FormControl>
                <FormControl size="small" sx={{ minWidth: 160 }}>
                  <InputLabel id="orch-install-filter-kind">Jenis Job</InputLabel>
                  <Select
                    labelId="orch-install-filter-kind"
                    label="Jenis Job"
                    value={installFilter.kind}
                    onChange={(e) => setInstallFilter({ ...installFilter, kind: e.target.value })}
                  >
                    <MenuItem value="">Semua</MenuItem>
                    <MenuItem value="install">install</MenuItem>
                    <MenuItem value="update_env">update_env</MenuItem>
                    <MenuItem value="remove_bridge">remove_bridge</MenuItem>
                  </Select>
                </FormControl>
                <Button
                  size="small"
                  variant={installFilter.include_removed ? 'contained' : 'outlined'}
                  onClick={() => setInstallFilter({ ...installFilter, include_removed: !installFilter.include_removed })}
                >
                  {installFilter.include_removed ? 'Termasuk terhapus' : 'Tampilkan terhapus'}
                </Button>
              </Stack>
              {installsError && <Alert severity="error" sx={{ mb: 1.5 }}>{installsError}</Alert>}
              {installsLoading ? (
                <Box sx={{ display: 'flex', justifyContent: 'center', py: 2 }}>
                  <CircularProgress size={24} />
                </Box>
              ) : installs.length === 0 ? (
                <Typography variant="body2" color="text.secondary">
                  Belum ada job install / MT5 terpasang sesuai filter.
                </Typography>
              ) : (
                <TableContainer>
                  <Table size="small">
                    <TableHead>
                      <TableRow>
                        <TableCell>Job ID</TableCell>
                        <TableCell>VPS</TableCell>
                        <TableCell>Jenis</TableCell>
                        <TableCell>Status</TableCell>
                        <TableCell>Bridge</TableCell>
                        <TableCell>Install Dir</TableCell>
                        <TableCell>MT5</TableCell>
                        <TableCell>Waktu</TableCell>
                        <TableCell>Error</TableCell>
                        <TableCell align="right">Aksi</TableCell>
                      </TableRow>
                    </TableHead>
                    <TableBody>
                      {installs.map((it) => {
                        const st = String(it.status || '').toLowerCase();
                        const ip = it.vps_ip_address || it.vps_last_ip || '';
                        return (
                          <TableRow key={it.job_id} hover>
                            <TableCell>
                              <Button size="small" sx={{ p: 0, minWidth: 0, fontFamily: 'monospace' }} onClick={() => loadJob(it.job_id)}>
                                {it.job_id}
                              </Button>
                            </TableCell>
                            <TableCell>
                              <Typography variant="body2" fontWeight={600}>
                                {it.vps_id}
                              </Typography>
                              <Typography variant="caption" color="text.secondary" display="block">
                                {[it.vps_name, ip].filter(Boolean).join(' · ') || '-'}
                              </Typography>
                            </TableCell>
                            <TableCell>
                              <Chip size="small" variant="outlined" label={it.kind || 'install'} />
                            </TableCell>
                            <TableCell>
                              <Chip
                                size="small"
                                label={it.status || '-'}
                                color={st === 'succeeded' ? 'success' : st === 'failed' ? 'error' : st === 'queued' ? 'warning' : 'info'}
                              />
                            </TableCell>
                            <TableCell sx={{ whiteSpace: 'nowrap' }}>
                              {it.bridge_port ? `${it.bridge_host || '0.0.0.0'}:${it.bridge_port}` : '-'}
                              {it.bridge_mode ? ` (${it.bridge_mode})` : ''}
                            </TableCell>
                            <TableCell sx={{ fontFamily: 'monospace', fontSize: 12 }}>{it.install_dir || '-'}</TableCell>
                            <TableCell>
                              {it.mt5_login ? `#${it.mt5_login}` : '-'}
                              {it.mt5_server ? ` · ${it.mt5_server}` : ''}
                              {it.mt5_target_dir && (
                                <Typography variant="caption" color="text.secondary" display="block">
                                  {it.mt5_target_dir}
                                </Typography>
                              )}
                            </TableCell>
                            <TableCell sx={{ whiteSpace: 'nowrap', fontSize: 12 }}>
                              {formatDate(it.created_at || it.createdAt || it.started_at || it.startedAt)}
                              {(it.finished_at || it.finishedAt) && (
                                <Typography variant="caption" color="text.secondary" display="block">
                                  selesai: {formatDate(it.finished_at || it.finishedAt)}
                                </Typography>
                              )}
                            </TableCell>
                            <TableCell sx={{ maxWidth: 220, wordBreak: 'break-word' }}>
                              <Typography variant="caption" color="error">
                                {it.error || '-'}
                              </Typography>
                            </TableCell>
                            <TableCell align="right">
                              {(it.kind || 'install') === 'install' && st === 'succeeded' && !it.removed_at ? (
                                <Stack spacing={0.75} alignItems="flex-end">
                                  <Stack direction="row" spacing={0.5}>
                                    <Button
                                      size="small"
                                      color="error"
                                      startIcon={<DeleteOutlineIcon />}
                                      onClick={() => requestRemoveBridge(it, false)}
                                      disabled={busy === `remove-bridge:${it.job_id}` || busy === `remove-bridge:${it.job_id}:force`}
                                    >
                                      Hapus Bridge + MT5
                                    </Button>
                                    <Button
                                      size="small"
                                      color="warning"
                                      variant="outlined"
                                      onClick={() => requestRemoveBridge(it, true)}
                                      disabled={busy === `remove-bridge:${it.job_id}` || busy === `remove-bridge:${it.job_id}:force`}
                                    >
                                      Tanpa Agent
                                    </Button>
                                  </Stack>
                                  {it.removal && (
                                    <Box sx={{ minWidth: 200, textAlign: 'left' }}>
                                      <Stack direction="row" spacing={0.5} alignItems="center" flexWrap="wrap" useFlexGap>
                                        <Chip
                                          size="small"
                                          label={`hapus: ${it.removal.status || '-'}`}
                                          color={
                                            it.removal.status === 'succeeded'
                                              ? 'success'
                                              : it.removal.status === 'failed'
                                                ? 'error'
                                                : it.removal.status === 'queued'
                                                  ? 'warning'
                                                  : 'info'
                                          }
                                        />
                                        {it.removal.step && <Chip size="small" variant="outlined" label={it.removal.step} />}
                                        {it.removal.progress !== undefined && it.removal.progress !== null && (
                                          <Typography variant="caption" color="text.secondary">
                                            {it.removal.progress}%
                                          </Typography>
                                        )}
                                      </Stack>
                                      {it.removal.message && (
                                        <Typography variant="caption" color={it.removal.status === 'failed' ? 'error' : 'text.secondary'} display="block">
                                          {it.removal.message}
                                        </Typography>
                                      )}
                                      {it.removal.job_id && (
                                        <Button
                                          size="small"
                                          sx={{ p: 0, minWidth: 0, fontSize: 11, fontFamily: 'monospace' }}
                                          onClick={() => loadJob(it.removal.job_id)}
                                        >
                                          lacak {it.removal.job_id}
                                        </Button>
                                      )}
                                    </Box>
                                  )}
                                </Stack>
                              ) : (
                                <Typography variant="caption" color="text.secondary">
                                  {it.removed_at ? `terhapus ${formatDate(it.removed_at)}` : '-'}
                                </Typography>
                              )}
                            </TableCell>
                          </TableRow>
                        );
                      })}
                    </TableBody>
                  </Table>
                </TableContainer>
              )}
            </Box>

            <Divider />

            <Card variant="outlined">
              <Box sx={{ p: 2 }}>
                <Typography variant="subtitle1" sx={{ mb: 0.5 }}>
                  Upload .env Akun MT5 ke VPS
                </Typography>
                <Typography variant="body2" color="text.secondary" sx={{ mb: 1.5 }}>
                  Server Go menyusun isi .env bridge dari data akun MT5 (secret didekripsi server-side) lalu mengirimkannya ke
                  orkestrator. Jika Install Dir dikosongkan, backend memakai install dir deployment akun di VPS tersebut. Agen di VPS
                  menulis <code>.env</code> dan backup <code>.env.bak</code>; bridge tidak restart otomatis.
                </Typography>
                {uploadError && (
                  <Alert severity="error" sx={{ mb: 1.5 }}>
                    {uploadError}
                  </Alert>
                )}
                <Stack direction={{ xs: 'column', md: 'row' }} spacing={1.5}>
                  <FormControl size="small" sx={{ minWidth: 170 }}>
                    <InputLabel id="orch-upload-vps">VPS Tujuan</InputLabel>
                    <Select
                      labelId="orch-upload-vps"
                      label="VPS Tujuan"
                      value={uploadForm.vps_id}
                      onChange={(e) => setUploadForm({ ...uploadForm, vps_id: e.target.value })}
                    >
                      {vpsList.map((v) => (
                        <MenuItem key={v.id} value={v.id}>
                          {v.id} {v.name ? `· ${v.name}` : ''}
                        </MenuItem>
                      ))}
                    </Select>
                  </FormControl>
                  <FormControl size="small" sx={{ minWidth: 240 }}>
                    <InputLabel id="orch-upload-account">Akun MT5</InputLabel>
                    <Select
                      labelId="orch-upload-account"
                      label="Akun MT5"
                      value={uploadForm.mt5_account_id}
                      onChange={(e) => setUploadForm({ ...uploadForm, mt5_account_id: e.target.value })}
                    >
                      {accounts.map((a) => (
                        <MenuItem key={a.id} value={a.id}>
                          {a.name || a.label || a.id} · {a.login || '-'} {a.server ? `· ${a.server}` : ''}
                        </MenuItem>
                      ))}
                    </Select>
                  </FormControl>
                  <TextField
                    size="small"
                    label="Bridge Install Dir (opsional)"
                    placeholder={String.raw`C:\mt5\acc-xxxx\bridge`}
                    value={uploadForm.install_dir}
                    onChange={(e) => setUploadForm({ ...uploadForm, install_dir: e.target.value })}
                    sx={{ minWidth: 210 }}
                  />
                  <Button
                    variant="contained"
                    startIcon={<CloudUploadOutlinedIcon />}
                    onClick={uploadEnv}
                    disabled={busy === 'upload-env' || vpsList.length === 0 || accounts.length === 0}
                  >
                    {busy === 'upload-env' ? 'Mengunggah...' : 'Upload .env'}
                  </Button>
                </Stack>
              </Box>
            </Card>

            <Divider />

            <Box>
              <Typography variant="subtitle1" sx={{ mb: 1 }}>
                Status Job Pemasangan / Upload
              </Typography>
              <Stack direction={{ xs: 'column', md: 'row' }} spacing={1.5} alignItems={{ md: 'center' }}>
                <TextField
                  size="small"
                  label="Job ID"
                  value={jobId}
                  onChange={(e) => setJobId(e.target.value)}
                  sx={{ minWidth: 260 }}
                />
                <Button variant="outlined" onClick={() => loadJob(jobId)} disabled={jobLoading}>
                  {jobLoading ? 'Memuat...' : 'Lacak Job'}
                </Button>
                {recentJobs.length > 0 && (
                  <Stack direction="row" spacing={0.5} useFlexGap flexWrap="wrap" alignItems="center">
                    <Typography variant="caption" color="text.secondary">
                      Terbaru:
                    </Typography>
                    {recentJobs.map((id) => (
                      <Chip key={id} size="small" label={id} onClick={() => loadJob(id)} variant={id === jobId ? 'filled' : 'outlined'} />
                    ))}
                  </Stack>
                )}
              </Stack>

              {job && (
                <Card variant="outlined" sx={{ mt: 1.5 }}>
                  <Box sx={{ p: 2 }}>
                    <Stack direction="row" spacing={1} alignItems="center" flexWrap="wrap" useFlexGap sx={{ mb: 1 }}>
                      <Typography variant="subtitle2">Job {eventValue(job, ['job_id', 'id'])}</Typography>
                      <Chip
                        size="small"
                        label={String(jobStatus)}
                        color={jobStatus === 'succeeded' ? 'success' : jobStatus === 'failed' ? 'error' : 'info'}
                      />
                      {job.vps_id && <Chip size="small" variant="outlined" label={`VPS ${job.vps_id}`} />}
                      {pickTime(job) && (
                        <Typography variant="caption" color="text.secondary">
                          Waktu: {formatDate(pickTime(job))}
                        </Typography>
                      )}
                      <Button size="small" onClick={() => loadJob(jobId)}>
                        Refresh
                      </Button>
                    </Stack>
                    <Box
                      component="pre"
                      sx={{
                        m: 0,
                        p: 1.5,
                        bgcolor: 'action.hover',
                        borderRadius: 1,
                        overflow: 'auto',
                        fontSize: 12,
                        maxHeight: 180,
                        whiteSpace: 'pre-wrap',
                        wordBreak: 'break-word'
                      }}
                    >
                      {JSON.stringify(job, null, 2)}
                    </Box>

                    <Typography variant="subtitle2" sx={{ mt: 1.5, mb: 0.5 }}>
                      Events ({events.length})
                    </Typography>
                    {events.length === 0 ? (
                      <Typography variant="body2" color="text.secondary">
                        Belum ada event.
                      </Typography>
                    ) : (
                      <TableContainer>
                        <Table size="small">
                          <TableHead>
                            <TableRow>
                              <TableCell>Step</TableCell>
                              <TableCell>Status</TableCell>
                              <TableCell>Level</TableCell>
                              <TableCell align="right">Progress</TableCell>
                              <TableCell>Message</TableCell>
                              <TableCell>Waktu</TableCell>
                            </TableRow>
                          </TableHead>
                          <TableBody>
                            {events.map((ev, idx) => {
                              const e = typeof ev === 'object' && ev ? ev : { message: String(ev) };
                              const level = eventValue(e, ['level']);
                              return (
                                <TableRow key={`${eventValue(e, ['id', 'step'])}-${idx}`}>
                                  <TableCell sx={{ fontFamily: 'monospace' }}>{eventValue(e, ['step', 'name', 'event'])}</TableCell>
                                  <TableCell>{eventValue(e, ['status', 'state'])}</TableCell>
                                  <TableCell>
                                    <Chip
                                      size="small"
                                      label={String(level)}
                                      color={level === 'error' ? 'error' : level === 'warning' ? 'warning' : 'default'}
                                      variant="outlined"
                                    />
                                  </TableCell>
                                  <TableCell align="right">
                                    {e.progress !== undefined && e.progress !== null ? `${e.progress}%` : '-'}
                                  </TableCell>
                                  <TableCell sx={{ maxWidth: 360, wordBreak: 'break-word' }}>
                                    {eventValue(e, ['message', 'msg', 'detail'])}
                                  </TableCell>
                                  <TableCell sx={{ whiteSpace: 'nowrap' }}>
                                    {formatDate(pickTime(e))}
                                  </TableCell>
                                </TableRow>
                              );
                            })}
                          </TableBody>
                        </Table>
                      </TableContainer>
                    )}
                  </Box>
                </Card>
              )}
            </Box>
          </>
        )}
      </Stack>

      <Dialog open={vpsDialog} onClose={() => setVpsDialog(false)} maxWidth="sm" fullWidth>
        <DialogTitle>Tambah VPS Windows</DialogTitle>
        <DialogContent dividers>
          <Stack spacing={2} sx={{ pt: 0.5 }}>
            <Typography variant="body2" color="text.secondary">
              Mendaftarkan VPS target. Agent token hanya muncul sekali di response; setelah itu unduh config agent untuk run di
              Windows VPS.
            </Typography>
            {vpsError && <Alert severity="error">{vpsError}</Alert>}
            <TextField
              size="small"
              label="VPS ID (opsional)"
              placeholder="vps-01"
              helperText="3-40 karakter [A-Za-z0-9_-]; kosongkan untuk dibuat otomatis"
              value={vpsForm.vps_id}
              onChange={(e) => setVpsForm({ ...vpsForm, vps_id: e.target.value })}
            />
            <TextField
              size="small"
              label="Nama VPS (opsional)"
              placeholder="VPS Jakarta 1"
              value={vpsForm.name}
              onChange={(e) => setVpsForm({ ...vpsForm, name: e.target.value })}
            />
            <TextField
              size="small"
              label="IP VPS (opsional)"
              placeholder="203.0.113.10"
              helperText="Dipakai untuk identifikasi dan auto-fill Bridge Host akun MT5"
              value={vpsForm.ip_address}
              onChange={(e) => setVpsForm({ ...vpsForm, ip_address: e.target.value })}
            />
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setVpsDialog(false)}>Batal</Button>
          <Button variant="contained" onClick={createVPS} disabled={busy === 'create-vps'}>
            {busy === 'create-vps' ? 'Mendaftarkan...' : 'Daftarkan'}
          </Button>
        </DialogActions>
      </Dialog>

      <Dialog open={Boolean(configVps)} onClose={() => setConfigVps(null)} maxWidth="sm" fullWidth>
        <DialogTitle>Download Config Agent {configVps?.id}</DialogTitle>
        <DialogContent dividers>
          <Stack spacing={1.5} sx={{ pt: 0.5 }}>
            <Typography variant="body2" color="text.secondary">
              Config berisi agent token dan URL orkestrator. Jalankan di Windows VPS:
              <br />
              <code>vps-windows\install-agent.ps1 -ConfigPath .\agent-config-{configVps?.id}.json</code>
            </Typography>
            <TextField
              size="small"
              label="Install Dir Agent di Windows"
              value={configDir}
              onChange={(e) => setConfigDir(e.target.value)}
            />
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setConfigVps(null)}>Batal</Button>
          <Button
            variant="contained"
            startIcon={<DownloadOutlinedIcon />}
            onClick={() => downloadAgentConfig(configVps.id, configDir)}
            disabled={busy === `config:${configVps?.id}`}
          >
            Download JSON
          </Button>
        </DialogActions>
      </Dialog>

      <Dialog open={Boolean(rawView)} onClose={() => setRawView(null)} maxWidth="md" fullWidth>
        <DialogTitle>{rawView?.title || 'Detail'}</DialogTitle>
        <DialogContent dividers>
          <Box
            component="pre"
            sx={{
              m: 0,
              p: 1.5,
              bgcolor: 'action.hover',
              borderRadius: 1,
              overflow: 'auto',
              fontSize: 12,
              maxHeight: 480,
              whiteSpace: 'pre-wrap',
              wordBreak: 'break-word'
            }}
          >
            {JSON.stringify(rawView?.data ?? null, null, 2)}
          </Box>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setRawView(null)}>Tutup</Button>
        </DialogActions>
      </Dialog>

      <ConfirmDialog
        open={Boolean(confirmDialog)}
        title={confirmDialog?.title}
        message={confirmDialog?.message}
        confirmLabel={confirmDialog?.confirmLabel}
        error={confirmDialog?.error}
        loading={confirmBusy}
        onClose={closeConfirmDialog}
        onConfirm={handleConfirmDialog}
      />
    </MainCard>
  );
}
