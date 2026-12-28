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
import Divider from '@mui/material/Divider';
import FormControlLabel from '@mui/material/FormControlLabel';
import Grid from '@mui/material/Grid';
import Stack from '@mui/material/Stack';
import Switch from '@mui/material/Switch';
import Table from '@mui/material/Table';
import TableBody from '@mui/material/TableBody';
import TableCell from '@mui/material/TableCell';
import TableContainer from '@mui/material/TableContainer';
import TableHead from '@mui/material/TableHead';
import TableRow from '@mui/material/TableRow';
import Typography from '@mui/material/Typography';

import RefreshOutlinedIcon from '@mui/icons-material/RefreshOutlined';

import MainCard from 'ui-component/cards/MainCard';
import { runtimeApi } from 'api/client';

function fmtNumber(v, digits = 0) {
  if (v === undefined || v === null) return '-';
  const n = Number(v);
  if (Number.isNaN(n)) return String(v);
  return n.toLocaleString('id-ID', { maximumFractionDigits: digits });
}

function fmtBytes(v) {
  if (v === undefined || v === null) return '-';
  const n = Number(v);
  if (Number.isNaN(n)) return '-';
  if (n < 1024) return `${n.toLocaleString('id-ID')} B`;
  const units = ['KB', 'MB', 'GB', 'TB'];
  let val = n / 1024;
  let i = 0;
  while (val >= 1024 && i < units.length - 1) {
    val /= 1024;
    i++;
  }
  return `${val.toLocaleString('id-ID', { maximumFractionDigits: 2 })} ${units[i]}`;
}

function fmtUptime(sec) {
  if (sec === undefined || sec === null) return '-';
  let s = Math.floor(Number(sec) || 0);
  const d = Math.floor(s / 86400);
  s %= 86400;
  const h = Math.floor(s / 3600);
  s %= 3600;
  const m = Math.floor(s / 60);
  s %= 60;
  const parts = [];
  if (d) parts.push(`${d} hari`);
  if (h) parts.push(`${h} jam`);
  if (m) parts.push(`${m} mnt`);
  parts.push(`${s} dtk`);
  return parts.join(' ');
}

function fmtDate(v) {
  if (!v) return '-';
  const d = new Date(v);
  return Number.isNaN(d.getTime()) ? String(v) : d.toLocaleString('id-ID');
}

function fmtMs(v) {
  if (v === undefined || v === null) return '-';
  return `${fmtNumber(v, 2)} ms`;
}

function fmtValue(v) {
  if (v === undefined || v === null || v === '') return '-';
  return String(v);
}

function goroutineStateColor(state) {
  const s = String(state || '').toLowerCase();
  if (s === 'running') return 'success';
  if (s === 'runnable') return 'warning';
  if (s.includes('chan') || s.includes('select') || s.includes('sleep') || s.includes('wait')) return 'info';
  return 'default';
}

function actionColor(action) {
  if (action === 'place') return 'info';
  if (action === 'modify') return 'warning';
  if (action === 'cancel') return 'error';
  return 'default';
}

const MEMORY_ROWS = [
  { key: 'process_rss_bytes', label: 'RSS proses (resident)', hint: 'Memori fisik yang dipakai proses server saat ini' },
  { key: 'process_peak_rss_bytes', label: 'Peak RSS', hint: 'Puncak RSS sejak proses dijalankan' },
  { key: 'process_vms_bytes', label: 'VmSize (virtual)', hint: 'Total virtual memory mapping proses' },
  { key: 'go_heap_alloc_bytes', label: 'Go Heap Alloc', hint: 'Byte heap aktif (objek Go yang masih hidup)' },
  { key: 'go_heap_inuse_bytes', label: 'Go Heap Inuse', hint: 'Heap yang sedang terpakai termasuk belum di-GC' },
  { key: 'go_heap_idle_bytes', label: 'Go Heap Idle', hint: 'Heap menganggur yang bisa dipakai ulang' },
  { key: 'go_heap_released_bytes', label: 'Go Heap Released', hint: 'Heap yang sudah dikembalikan ke OS' },
  { key: 'go_heap_sys_bytes', label: 'Go Heap Sys', hint: 'Total memori yang diminta Go untuk heap dari OS' },
  { key: 'go_stack_inuse_bytes', label: 'Go Stack Inuse', hint: 'Memori stack semua goroutine' },
  { key: 'go_stack_sys_bytes', label: 'Go Stack Sys', hint: 'Total memori stack yang disediakan Go' },
  { key: 'go_ms_span_inuse_bytes', label: 'MSpan Inuse', hint: 'Metadata span alokator Go' },
  { key: 'go_ms_cache_inuse_bytes', label: 'MCache Inuse', hint: 'Cache alokator per-P Go' },
  { key: 'go_other_sys_bytes', label: 'Other Sys', hint: 'Alokasi runtime Go lain di luar heap' },
  { key: 'go_gc_sys_bytes', label: 'GC Sys', hint: 'Metadata garbage collector' },
  { key: 'go_sys_bytes', label: 'Go Sys total', hint: 'Total memori yang diperoleh runtime Go dari OS' },
  { key: 'go_total_alloc_bytes', label: 'Total Alloc (kumulatif)', hint: 'Total byte yang pernah dialokasikan sejak proses start' }
];

const WORKER_FIELDS = [
  { key: 'active_commands', label: 'Command aktif diproses', format: (v) => fmtNumber(v) },
  { key: 'processed_commands', label: 'Total command sukses', format: (v) => fmtNumber(v) },
  { key: 'failed_commands', label: 'Total command gagal', format: (v) => fmtNumber(v) },
  { key: 'active_syncs', label: 'Sync akun sedang berjalan', format: (v) => fmtNumber(v) },
  { key: 'last_sync_at', label: 'Sync terakhir', format: (v) => fmtDate(v) },
  { key: 'last_sync_duration_ms', label: 'Durasi sync terakhir', format: (v) => fmtMs(v) },
  { key: 'last_sync_accounts', label: 'Akun diproses di sync terakhir', format: (v) => fmtNumber(v) },
  { key: 'last_sync_updated', label: 'Posisi ter-update di sync terakhir', format: (v) => fmtNumber(v) },
  { key: 'last_sync_failed', label: 'Akun gagal di sync terakhir', format: (v) => fmtNumber(v) },
  { key: 'sync_interval_sec', label: 'Interval sync', format: (v) => (v === undefined || v === null ? '-' : `${fmtNumber(v)} detik`) },
  { key: 'tracked_account_locks', label: 'Akun ter-track untuk lock sync', format: (v) => fmtNumber(v) }
];

function Tile({ label, value, sub, color }) {
  return (
    <Card variant="outlined" sx={{ height: '100%' }}>
      <Box sx={{ p: 2 }}>
        <Typography variant="caption" color="text.secondary" sx={{ textTransform: 'uppercase', letterSpacing: 0.6 }}>
          {label}
        </Typography>
        <Typography variant="h5" sx={{ mt: 0.5, color: color || 'text.primary', wordBreak: 'break-word' }}>
          {value}
        </Typography>
        {sub && (
          <Typography variant="caption" color="text.secondary" sx={{ display: 'block', mt: 0.5 }}>
            {sub}
          </Typography>
        )}
      </Box>
    </Card>
  );
}

function KV({ label, value }) {
  return (
    <Stack direction="row" justifyContent="space-between" spacing={2} sx={{ py: 0.75 }}>
      <Typography variant="body2" color="text.secondary">
        {label}
      </Typography>
      <Typography variant="body2" sx={{ fontWeight: 600, textAlign: 'right', wordBreak: 'break-word' }}>
        {value}
      </Typography>
    </Stack>
  );
}

function MemorySection({ mem }) {
  const base = Math.max(Number(mem.process_rss_bytes) || 0, Number(mem.go_sys_bytes) || 0, 1);
  return (
    <MainCard title="Memori Proses">
      <Stack spacing={1} alignItems="center" direction="row" sx={{ mb: 1.5 }}>
        <Typography variant="h4">{fmtBytes(mem.process_rss_bytes)}</Typography>
        <Typography variant="body2" color="text.secondary">
          RSS proses · Heap Alloc {fmtBytes(mem.go_heap_alloc_bytes)} · {fmtNumber(mem.go_heap_objects)} objek heap
        </Typography>
      </Stack>
      <Divider sx={{ mb: 1.5 }} />
      <TableContainer>
        <Table size="small">
          <TableHead>
            <TableRow>
              <TableCell>Area Memori</TableCell>
              <TableCell align="right">Ukuran</TableCell>
              <TableCell sx={{ width: { xs: 110, sm: 260 } }}>Proporsi</TableCell>
            </TableRow>
          </TableHead>
          <TableBody>
            {MEMORY_ROWS.map((row) => {
              const raw = Number(mem[row.key]) || 0;
              const pct = Math.min(100, Math.max(0, (raw / base) * 100));
              return (
                <TableRow key={row.key} hover>
                  <TableCell>
                    <Typography variant="body2">{row.label}</Typography>
                    <Typography variant="caption" color="text.secondary">
                      {row.hint}
                    </Typography>
                  </TableCell>
                  <TableCell align="right" sx={{ whiteSpace: 'nowrap', fontWeight: 600 }}>
                    {fmtBytes(raw)}
                  </TableCell>
                  <TableCell>
                    <Box sx={{ height: 8, bgcolor: 'action.hover', borderRadius: 1, overflow: 'hidden' }}>
                      <Box sx={{ width: `${pct}%`, height: '100%', bgcolor: 'primary.main' }} />
                    </Box>
                  </TableCell>
                </TableRow>
              );
            })}
          </TableBody>
        </Table>
      </TableContainer>
    </MainCard>
  );
}

function GoroutinesSection({ gr, onShowStack }) {
  const byState = gr.by_state || [];
  const groups = gr.groups || [];
  return (
    <MainCard title={`Goroutine / Proses Internal (${fmtNumber(gr.total ?? 0)})`}>
      <Stack direction="row" spacing={1} useFlexGap flexWrap="wrap" sx={{ mb: 2 }}>
        {byState.map((st) => (
          <Chip
            key={st.state}
            size="small"
            color={goroutineStateColor(st.state)}
            label={`${st.state}: ${fmtNumber(st.count)}`}
          />
        ))}
      </Stack>
      <Typography variant="caption" color="text.secondary" sx={{ display: 'block', mb: 1 }}>
        Go tidak menyediakan pengukuran memori per goroutine; memori stack semua goroutine tercatat sebagai Go Stack Inuse.
        Tabel di bawah mengelompokkan goroutine yang sedang berjalan berdasarkan state dan fungsi teratas.
      </Typography>
      <TableContainer>
        <Table size="small">
          <TableHead>
            <TableRow>
              <TableCell>State</TableCell>
              <TableCell>Fungsi / Proses</TableCell>
              <TableCell align="right">Jumlah</TableCell>
              <TableCell align="right">Stack</TableCell>
            </TableRow>
          </TableHead>
          <TableBody>
            {groups.length === 0 ? (
              <TableRow>
                <TableCell colSpan={4}>
                  <Typography variant="body2" color="text.secondary">
                    Tidak ada data goroutine.
                  </Typography>
                </TableCell>
              </TableRow>
            ) : (
              groups.map((g, idx) => (
                <TableRow key={`${g.state}-${g.function}-${idx}`} hover>
                  <TableCell sx={{ whiteSpace: 'nowrap' }}>
                    <Chip size="small" label={g.state} color={goroutineStateColor(g.state)} />
                  </TableCell>
                  <TableCell>
                    <Typography variant="body2" sx={{ fontFamily: 'monospace', wordBreak: 'break-all' }}>
                      {g.function}
                    </Typography>
                  </TableCell>
                  <TableCell align="right">{fmtNumber(g.count)}</TableCell>
                  <TableCell align="right">
                    <Button size="small" onClick={() => onShowStack(g)}>
                      Lihat
                    </Button>
                  </TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </TableContainer>
    </MainCard>
  );
}

function QueueCard({ q }) {
  const deadLetters = q.recent_dead_letters || [];
  return (
    <Card variant="outlined">
      <Box sx={{ p: 2 }}>
        <Stack direction="row" justifyContent="space-between" alignItems="center" spacing={1} sx={{ mb: 1.5 }}>
          <Typography variant="h6" sx={{ fontFamily: 'monospace' }}>
            {q.name}
          </Typography>
          {q.error && <Chip size="small" color="error" label="error statistik" />}
        </Stack>
        {q.error && (
          <Alert severity="warning" sx={{ mb: 1.5 }}>
            {q.error}
          </Alert>
        )}
        <Grid container spacing={1.5} sx={{ mb: 1.5 }}>
          <Grid size={{ xs: 6, sm: 4 }}>
            <Tile label="Waiting" value={fmtNumber(q.waiting)} sub="Di antrian Redis" />
          </Grid>
          <Grid size={{ xs: 6, sm: 4 }}>
            <Tile label="Delayed" value={fmtNumber(q.delayed)} sub="Menunggu retry" color={q.delayed > 0 ? 'warning.main' : undefined} />
          </Grid>
          <Grid size={{ xs: 6, sm: 4 }}>
            <Tile label="Dead Letter" value={fmtNumber(q.dead_letters)} sub="Gagal permanen" color={q.dead_letters > 0 ? 'error.main' : undefined} />
          </Grid>
          <Grid size={{ xs: 6, sm: 4 }}>
            <Tile label="Active" value={fmtNumber(q.active)} sub="Sedang diproses worker" color={q.active > 0 ? 'info.main' : undefined} />
          </Grid>
          <Grid size={{ xs: 6, sm: 4 }}>
            <Tile label="Processed" value={fmtNumber(q.processed)} sub="Sukses sesi ini" color="success.main" />
          </Grid>
          <Grid size={{ xs: 6, sm: 4 }}>
            <Tile label="Failed" value={fmtNumber(q.failed)} sub="Percobaan gagal sesi ini" color={q.failed > 0 ? 'error.main' : undefined} />
          </Grid>
        </Grid>

        {q.last_failure && (
          <Alert severity="error" sx={{ mb: 1.5 }}>
            <strong>Kegagalan terakhir:</strong> {q.last_failure.job_type || 'job'} {q.last_failure.job_id || ''} (attempt{' '}
            {q.last_failure.attempt}) — {q.last_failure.message}
            <Typography variant="caption" color="text.secondary" sx={{ display: 'block' }}>
              {fmtDate(q.last_failure.at)}
            </Typography>
          </Alert>
        )}

        <Typography variant="subtitle2" sx={{ mb: 1 }}>
          Dead letter terbaru
        </Typography>
        {deadLetters.length === 0 ? (
          <Typography variant="body2" color="text.secondary">
            Tidak ada dead letter.
          </Typography>
        ) : (
          <TableContainer>
            <Table size="small">
              <TableHead>
                <TableRow>
                  <TableCell>Job</TableCell>
                  <TableCell>Target</TableCell>
                  <TableCell align="right">Attempt</TableCell>
                  <TableCell>Error</TableCell>
                  <TableCell>Gagal</TableCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {deadLetters.map((dl) => (
                  <TableRow key={dl.id}>
                    <TableCell>
                      <Typography variant="body2" sx={{ fontFamily: 'monospace', fontSize: 12 }}>
                        {dl.id}
                      </Typography>
                      <Typography variant="caption" color="text.secondary">
                        {dl.type}
                      </Typography>
                    </TableCell>
                    <TableCell>{fmtValue(dl.target)}</TableCell>
                    <TableCell align="right">{fmtNumber(dl.attempt)}</TableCell>
                    <TableCell sx={{ maxWidth: 320, wordBreak: 'break-word' }}>{fmtValue(dl.error)}</TableCell>
                    <TableCell sx={{ whiteSpace: 'nowrap' }}>{fmtDate(dl.failed_at)}</TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </TableContainer>
        )}
      </Box>
    </Card>
  );
}

function BridgeJobSection({ bridge }) {
  const counts = bridge.counts || {};
  const positions = bridge.positions || {};
  const worker = bridge.worker || {};
  const inProgress = bridge.in_progress || [];
  const failedCommands = bridge.recent_failed || [];
  const failedPositions = bridge.failed_positions || [];

  return (
    <MainCard title="Bridge Outbox & Worker">
      <Stack spacing={2}>
        {bridge.error && <Alert severity="warning">Sebagian statistik bridge gagal dimuat: {bridge.error}</Alert>}

        <Grid container spacing={1.5}>
          <Grid size={{ xs: 6, sm: 4, md: 2 }}>
            <Tile label="Queued" value={fmtNumber(counts.queued)} color={counts.queued > 0 ? 'warning.main' : undefined} />
          </Grid>
          <Grid size={{ xs: 6, sm: 4, md: 2 }}>
            <Tile label="Sent" value={fmtNumber(counts.sent)} color={counts.sent > 0 ? 'info.main' : undefined} />
          </Grid>
          <Grid size={{ xs: 6, sm: 4, md: 2 }}>
            <Tile label="Done" value={fmtNumber(counts.done)} color="success.main" />
          </Grid>
          <Grid size={{ xs: 6, sm: 4, md: 2 }}>
            <Tile label="Failed" value={fmtNumber(counts.failed)} color={counts.failed > 0 ? 'error.main' : undefined} />
          </Grid>
          <Grid size={{ xs: 6, sm: 4, md: 2 }}>
            <Tile label="Posisi Open" value={fmtNumber(positions.open)} sub={`Pending ${fmtNumber(positions.pending)}`} />
          </Grid>
          <Grid size={{ xs: 6, sm: 4, md: 2 }}>
            <Tile label="Posisi Failed" value={fmtNumber(positions.failed)} color={positions.failed > 0 ? 'error.main' : undefined} />
          </Grid>
        </Grid>

        <Alert severity="info" icon={false}>
          Akun MT5 yang dipolling (punya posisi pending/open bertiket): <strong>{fmtNumber(bridge.active_poll_accounts)}</strong>
        </Alert>

        {bridge.worker ? (
          <Card variant="outlined">
            <Box sx={{ p: 2 }}>
              <Typography variant="subtitle1" sx={{ mb: 0.5 }}>
                Worker Bridge {worker.worker_id ? `(${worker.worker_id})` : ''}
              </Typography>
              {worker.last_sync_error && (
                <Alert severity="error" sx={{ mb: 1 }}>
                  Error sync terakhir: {worker.last_sync_error}
                </Alert>
              )}
              <Grid container spacing={1}>
                {WORKER_FIELDS.map((f) =>
                  worker[f.key] === undefined ? null : (
                    <Grid key={f.key} size={{ xs: 12, sm: 6, md: 4 }}>
                      <KV label={f.label} value={f.format(worker[f.key])} />
                    </Grid>
                  )
                )}
              </Grid>
            </Box>
          </Card>
        ) : (
          <Typography variant="body2" color="text.secondary">
            Worker bridge tidak aktif / statistik worker tidak tersedia.
          </Typography>
        )}

        <Box>
          <Typography variant="subtitle1" sx={{ mb: 1 }}>
            Command sedang berjalan ({inProgress.length})
          </Typography>
          {inProgress.length === 0 ? (
            <Typography variant="body2" color="text.secondary">
              Tidak ada command queued/sent.
            </Typography>
          ) : (
            <TableContainer>
              <Table size="small">
                <TableHead>
                  <TableRow>
                    <TableCell>Aksi</TableCell>
                    <TableCell>Signal</TableCell>
                    <TableCell>Simbol</TableCell>
                    <TableCell>Akun</TableCell>
                    <TableCell align="right">Attempt</TableCell>
                    <TableCell>Dibuat</TableCell>
                  </TableRow>
                </TableHead>
                <TableBody>
                  {inProgress.map((c) => (
                    <TableRow key={c.id} hover>
                      <TableCell>
                        <Chip size="small" label={c.action} color={actionColor(c.action)} />
                      </TableCell>
                      <TableCell>{fmtValue(c.signal_code || c.signal_id)}</TableCell>
                      <TableCell>{fmtValue(c.symbol)}</TableCell>
                      <TableCell>
                        {fmtValue(c.account_label || c.mt5_account_id)}
                        {c.user_email ? (
                          <Typography variant="caption" color="text.secondary" sx={{ display: 'block' }}>
                            {c.user_email}
                          </Typography>
                        ) : null}
                      </TableCell>
                      <TableCell align="right">{fmtNumber(c.attempts)}</TableCell>
                      <TableCell sx={{ whiteSpace: 'nowrap' }}>{fmtDate(c.created_at)}</TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </TableContainer>
          )}
        </Box>

        <Box>
          <Typography variant="subtitle1" sx={{ mb: 1 }}>
            Command gagal terakhir ({failedCommands.length})
          </Typography>
          {failedCommands.length === 0 ? (
            <Typography variant="body2" color="text.secondary">
              Tidak ada command failed.
            </Typography>
          ) : (
            <TableContainer>
              <Table size="small">
                <TableHead>
                  <TableRow>
                    <TableCell>Aksi</TableCell>
                    <TableCell>Signal</TableCell>
                    <TableCell>Simbol</TableCell>
                    <TableCell>Akun</TableCell>
                    <TableCell align="right">Attempt</TableCell>
                    <TableCell>Error</TableCell>
                    <TableCell>Update</TableCell>
                  </TableRow>
                </TableHead>
                <TableBody>
                  {failedCommands.map((c) => (
                    <TableRow key={c.id} hover>
                      <TableCell>
                        <Chip size="small" label={c.action} color={actionColor(c.action)} />
                      </TableCell>
                      <TableCell>{fmtValue(c.signal_code || c.signal_id)}</TableCell>
                      <TableCell>{fmtValue(c.symbol)}</TableCell>
                      <TableCell>
                        {fmtValue(c.account_label || c.mt5_account_id)}
                        {c.user_email ? (
                          <Typography variant="caption" color="text.secondary" sx={{ display: 'block' }}>
                            {c.user_email}
                          </Typography>
                        ) : null}
                      </TableCell>
                      <TableCell align="right">{fmtNumber(c.attempts)}</TableCell>
                      <TableCell sx={{ maxWidth: 320, wordBreak: 'break-word' }}>{fmtValue(c.last_error)}</TableCell>
                      <TableCell sx={{ whiteSpace: 'nowrap' }}>{fmtDate(c.updated_at)}</TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </TableContainer>
          )}
        </Box>

        {failedPositions.length > 0 && (
          <Box>
            <Typography variant="subtitle1" sx={{ mb: 1 }}>
              Posisi gagal terakhir ({failedPositions.length})
            </Typography>
            <TableContainer>
              <Table size="small">
                <TableHead>
                  <TableRow>
                    <TableCell>Signal</TableCell>
                    <TableCell>Simbol</TableCell>
                    <TableCell>Akun</TableCell>
                    <TableCell>Error</TableCell>
                    <TableCell>Update</TableCell>
                  </TableRow>
                </TableHead>
                <TableBody>
                  {failedPositions.map((p) => (
                    <TableRow key={p.position_id} hover>
                      <TableCell>{fmtValue(p.signal_code || p.signal_id)}</TableCell>
                      <TableCell>{fmtValue(p.symbol)}</TableCell>
                      <TableCell>
                        {fmtValue(p.account_label || p.mt5_account_id)}
                        {p.user_email ? (
                          <Typography variant="caption" color="text.secondary" sx={{ display: 'block' }}>
                            {p.user_email}
                          </Typography>
                        ) : null}
                      </TableCell>
                      <TableCell sx={{ maxWidth: 360, wordBreak: 'break-word' }}>{fmtValue(p.last_error)}</TableCell>
                      <TableCell sx={{ whiteSpace: 'nowrap' }}>{fmtDate(p.updated_at)}</TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </TableContainer>
          </Box>
        )}
      </Stack>
    </MainCard>
  );
}

function DatastoreSection({ ds }) {
  const pg = ds.postgres;
  const rd = ds.redis;
  return (
    <MainCard title="Datastore & Koneksi">
      <Grid container spacing={2}>
        <Grid size={{ xs: 12, md: 6 }}>
          <Card variant="outlined" sx={{ height: '100%' }}>
            <Box sx={{ p: 2 }}>
              <Typography variant="subtitle1" sx={{ mb: 1 }}>
                PostgreSQL Pool
              </Typography>
              {!pg ? (
                <Typography variant="body2" color="text.secondary">
                  Statistik pool tidak tersedia.
                </Typography>
              ) : (
                <>
                  <Stack spacing={1.5} alignItems="center" direction="row" sx={{ mb: 1 }}>
                    <Typography variant="h5">
                      {fmtNumber(pg.acquired_conns)} / {fmtNumber(pg.max_conns)}
                    </Typography>
                    <Typography variant="body2" color="text.secondary">
                      koneksi terpakai · total {fmtNumber(pg.total_conns)} · idle {fmtNumber(pg.idle_conns)}
                    </Typography>
                  </Stack>
                  <Box sx={{ height: 8, bgcolor: 'action.hover', borderRadius: 1, overflow: 'hidden', mb: 1.5 }}>
                    <Box
                      sx={{
                        width: `${Math.min(100, pg.max_conns ? (Number(pg.acquired_conns) / Number(pg.max_conns)) * 100 : 0)}%`,
                        height: '100%',
                        bgcolor: 'primary.main'
                      }}
                    />
                  </Box>
                  <KV label="Constructing" value={fmtNumber(pg.constructing_conns)} />
                  <KV label="Total acquire" value={fmtNumber(pg.acquire_count)} />
                  <KV label="Total waktu acquire" value={fmtMs(pg.acquire_ms)} />
                  <KV label="Empty acquire (harus menunggu)" value={fmtNumber(pg.empty_acquire_count)} />
                  <KV label="Waktu tunggu empty acquire" value={fmtMs(pg.empty_acquire_wait_ms)} />
                  <KV label="Canceled acquire" value={fmtNumber(pg.canceled_acquire_count)} />
                  <KV label="Koneksi baru dibuat" value={fmtNumber(pg.new_conns_count)} />
                </>
              )}
            </Box>
          </Card>
        </Grid>
        <Grid size={{ xs: 12, md: 6 }}>
          <Card variant="outlined" sx={{ height: '100%' }}>
            <Box sx={{ p: 2 }}>
              <Typography variant="subtitle1" sx={{ mb: 1 }}>
                Redis Pool & SSE
              </Typography>
              {rd ? (
                <>
                  <Stack spacing={1.5} alignItems="center" direction="row" sx={{ mb: 1.5 }}>
                    <Typography variant="h5">
                      {fmtNumber(rd.total_conns)} koneksi
                    </Typography>
                    <Typography variant="body2" color="text.secondary">
                      idle {fmtNumber(rd.idle_conns)} · pending {fmtNumber(rd.pending_requests)}
                    </Typography>
                  </Stack>
                  <KV label="Hits / Misses pool" value={`${fmtNumber(rd.hits)} / ${fmtNumber(rd.misses)}`} />
                  <KV label="Timeouts" value={fmtNumber(rd.timeouts)} />
                  <KV label="Wait count" value={fmtNumber(rd.wait_count)} />
                  <KV label="Total wait" value={fmtMs(rd.wait_ms)} />
                  <KV label="Stale connections" value={fmtNumber(rd.stale_conns)} />
                  <KV label="Unusable connections" value={fmtNumber(rd.unusable)} />
                </>
              ) : (
                <Typography variant="body2" color="text.secondary" sx={{ mb: 1.5 }}>
                  Statistik pool Redis tidak tersedia.
                </Typography>
              )}
              <Divider sx={{ my: 1.5 }} />
              <KV label="Subscriber SSE aktif" value={fmtNumber(ds.sse_subscribers)} />
            </Box>
          </Card>
        </Grid>
      </Grid>
    </MainCard>
  );
}

export default function AdminRuntime() {
  const [data, setData] = useState(null);
  const [loading, setLoading] = useState(true);
  const [refreshing, setRefreshing] = useState(false);
  const [error, setError] = useState('');
  const [autoRefresh, setAutoRefresh] = useState(true);
  const [stackGroup, setStackGroup] = useState(null);

  const load = useCallback(async (silent = false) => {
    if (silent) setRefreshing(true);
    try {
      const res = await runtimeApi.get();
      setData(res);
      setError('');
    } catch (err) {
      setError(err.message || 'Gagal memuat statistik runtime');
    } finally {
      setLoading(false);
      setRefreshing(false);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  useEffect(() => {
    if (!autoRefresh) return undefined;
    const timer = window.setInterval(() => {
      if (!document.hidden) load(true);
    }, 5000);
    return () => window.clearInterval(timer);
  }, [autoRefresh, load]);

  if (loading && !data) {
    return (
      <Box sx={{ display: 'flex', justifyContent: 'center', py: 6 }}>
        <CircularProgress />
      </Box>
    );
  }

  const rt = data?.runtime || {};
  const mem = data?.memory || {};
  const gr = data?.goroutines || {};
  const ds = data?.datastores || {};
  const jobs = data?.jobs || {};
  const queues = jobs.queues || [];
  const bridge = jobs.bridge || {};
  const pg = ds.postgres || {};

  return (
    <Grid container spacing={2}>
      <Grid size={{ xs: 12 }}>
        <MainCard
          title="Statistik Runtime"
          secondary={
            <Stack direction="row" spacing={1} alignItems="center">
              <FormControlLabel
                control={<Switch size="small" checked={autoRefresh} onChange={(e) => setAutoRefresh(e.target.checked)} />}
                label={<Typography variant="caption">Auto 5 dtk</Typography>}
                sx={{ m: 0 }}
              />
              <Button
                size="small"
                variant="outlined"
                startIcon={<RefreshOutlinedIcon />}
                onClick={() => load(true)}
                disabled={refreshing}
              >
                {refreshing ? 'Memuat...' : 'Refresh'}
              </Button>
            </Stack>
          }
        >
          <Stack spacing={2}>
            {error && <Alert severity="error">{error}</Alert>}
            {data && (
              <Typography variant="caption" color="text.secondary">
                Diperbarui: {fmtDate(data.generated_at)} · Go {fmtValue(rt.go_version)} · {fmtValue(rt.os)}/{fmtValue(rt.arch)} ·{' '}
                {fmtNumber(rt.num_cpu)} CPU · GOMAXPROCS {fmtNumber(rt.gomaxprocs)} · start {fmtDate(rt.started_at)}
              </Typography>
            )}
            {!data ? (
              <Alert severity="warning">Data runtime belum tersedia. Coba refresh.</Alert>
            ) : (
              <Grid container spacing={1.5}>
                <Grid size={{ xs: 6, sm: 4, md: 2 }}>
                  <Tile label="Goroutine" value={fmtNumber(rt.goroutines)} sub="Goroutine aktif" color="info.main" />
                </Grid>
                <Grid size={{ xs: 6, sm: 4, md: 2 }}>
                  <Tile label="Memori RSS" value={fmtBytes(mem.process_rss_bytes)} sub={`Heap Alloc ${fmtBytes(mem.go_heap_alloc_bytes)}`} />
                </Grid>
                <Grid size={{ xs: 6, sm: 4, md: 2 }}>
                  <Tile label="Peak RSS" value={fmtBytes(mem.process_peak_rss_bytes)} sub={`Go Sys ${fmtBytes(mem.go_sys_bytes)}`} />
                </Grid>
                <Grid size={{ xs: 6, sm: 4, md: 2 }}>
                  <Tile label="Threads / FD" value={`${fmtNumber(rt.threads)} / ${fmtNumber(rt.open_fds)}`} sub="OS thread / open file" />
                </Grid>
                <Grid size={{ xs: 6, sm: 4, md: 2 }}>
                  <Tile label="Uptime" value={fmtUptime(rt.uptime_seconds)} sub={fmtDate(rt.started_at)} />
                </Grid>
                <Grid size={{ xs: 6, sm: 4, md: 2 }}>
                  <Tile
                    label="GC"
                    value={`${fmtNumber(rt.gc_count)}x`}
                    sub={`Pause total ${fmtMs(rt.gc_pause_total_ms)}`}
                    color={Number(rt.gc_pause_total_ms) > 500 ? 'warning.main' : undefined}
                  />
                </Grid>
                <Grid size={{ xs: 6, sm: 4, md: 3 }}>
                  <Tile
                    label="DB Pool"
                    value={`${fmtNumber(pg.acquired_conns)} / ${fmtNumber(pg.max_conns)}`}
                    sub={`Total ${fmtNumber(pg.total_conns)} · idle ${fmtNumber(pg.idle_conns)}`}
                    color={Number(pg.acquired_conns) >= Number(pg.max_conns) ? 'warning.main' : undefined}
                  />
                </Grid>
                <Grid size={{ xs: 6, sm: 4, md: 3 }}>
                  <Tile label="SSE Subscribers" value={fmtNumber(ds.sse_subscribers)} sub="Client stream aktif" />
                </Grid>
                <Grid size={{ xs: 6, sm: 4, md: 3 }}>
                  <Tile
                    label="Bridge Command"
                    value={fmtNumber(Number((bridge.counts || {}).queued || 0) + Number((bridge.counts || {}).sent || 0))}
                    sub={`Queued ${fmtNumber((bridge.counts || {}).queued)} · Sent ${fmtNumber((bridge.counts || {}).sent)}`}
                  />
                </Grid>
                <Grid size={{ xs: 6, sm: 4, md: 3 }}>
                  <Tile
                    label="Job Gagal"
                    value={fmtNumber(((bridge.counts || {}).failed || 0) + queues.reduce((acc, q) => acc + Number(q.dead_letters || 0), 0))}
                    sub="Bridge failed + dead letter"
                    color={
                      Number((bridge.counts || {}).failed || 0) + queues.reduce((acc, q) => acc + Number(q.dead_letters || 0), 0) > 0
                        ? 'error.main'
                        : 'success.main'
                    }
                  />
                </Grid>
              </Grid>
            )}
          </Stack>
        </MainCard>
      </Grid>

      {data && (
        <>
          <Grid size={{ xs: 12, lg: 6 }}>
            <MemorySection mem={mem} />
          </Grid>
          <Grid size={{ xs: 12, lg: 6 }}>
            <DatastoreSection ds={ds} />
          </Grid>

          <Grid size={{ xs: 12 }}>
            <GoroutinesSection gr={gr} onShowStack={setStackGroup} />
          </Grid>

          <Grid size={{ xs: 12 }}>
            <MainCard title="Antrian Job (Redis)">
              {queues.length === 0 ? (
                <Typography variant="body2" color="text.secondary">
                  Tidak ada antrian terdaftar.
                </Typography>
              ) : (
                <Stack spacing={2}>
                  {queues.map((q) => (
                    <QueueCard key={q.name} q={q} />
                  ))}
                </Stack>
              )}
            </MainCard>
          </Grid>

          <Grid size={{ xs: 12 }}>
            <BridgeJobSection bridge={bridge} />
          </Grid>
        </>
      )}

      <Dialog open={Boolean(stackGroup)} onClose={() => setStackGroup(null)} maxWidth="md" fullWidth>
        <DialogTitle>
          <Stack direction="row" spacing={1} alignItems="center">
            <Chip size="small" label={stackGroup?.state || '-'} color={goroutineStateColor(stackGroup?.state)} />
            <Typography variant="subtitle1" sx={{ fontFamily: 'monospace', wordBreak: 'break-all' }}>
              {stackGroup?.function || ''}
            </Typography>
          </Stack>
        </DialogTitle>
        <DialogContent dividers>
          <Typography variant="caption" color="text.secondary" sx={{ display: 'block', mb: 1 }}>
            Jumlah goroutine pada grup ini: {fmtNumber(stackGroup?.count)}
          </Typography>
          <Box
            component="pre"
            sx={{
              m: 0,
              p: 1.5,
              bgcolor: 'action.hover',
              borderRadius: 1,
              overflow: 'auto',
              fontSize: 12,
              fontFamily: 'monospace',
              whiteSpace: 'pre-wrap',
              wordBreak: 'break-word'
            }}
          >
            {(stackGroup?.sample || []).join('\n') || '-'}
          </Box>
        </DialogContent>
      </Dialog>
    </Grid>
  );
}
