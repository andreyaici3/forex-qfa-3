import { useCallback, useEffect, useState } from 'react';

import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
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
import TextField from '@mui/material/TextField';
import Typography from '@mui/material/Typography';

import RefreshOutlinedIcon from '@mui/icons-material/RefreshOutlined';
import SearchIcon from '@mui/icons-material/Search';

import MainCard from 'ui-component/cards/MainCard';
import { auditApi } from 'api/client';

const actorColors = { admin: 'primary', member: 'info', system: 'default', telegram_admin: 'secondary' };

function formatDate(v) {
  return v ? new Date(v).toLocaleString('id-ID') : '-';
}

export default function AuditLogs() {
  const [logs, setLogs] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [actorType, setActorType] = useState('all');
  const [action, setAction] = useState('');
  const [entityType, setEntityType] = useState('');
  const [limit, setLimit] = useState('100');
  const [detail, setDetail] = useState(null);

  const load = useCallback(async () => {
    setError('');
    setLoading(true);
    try {
      const params = { limit };
      if (actorType !== 'all') params.actor_type = actorType;
      if (action.trim()) params.action = action.trim();
      if (entityType.trim()) params.entity_type = entityType.trim();
      const data = await auditApi.list(params);
      setLogs(data?.logs || []);
    } catch (err) {
      setError(err.message || 'Gagal memuat audit log');
    } finally {
      setLoading(false);
    }
  }, [actorType, action, entityType, limit]);

  useEffect(() => {
    load();
  }, [load]);

  return (
    <Grid container spacing={2}>
      <Grid size={{ xs: 12 }}>
        <MainCard
          title="Audit Log"
          secondary={
            <Button size="small" variant="outlined" startIcon={<RefreshOutlinedIcon />} onClick={load}>
              Refresh
            </Button>
          }
        >
          <Stack spacing={2}>
            {error && <Alert severity="error">{error}</Alert>}
            <Stack direction={{ xs: 'column', md: 'row' }} spacing={2}>
              <FormControl size="small" sx={{ minWidth: 170 }}>
                <InputLabel id="audit-actor">Actor</InputLabel>
                <Select labelId="audit-actor" label="Actor" value={actorType} onChange={(e) => setActorType(e.target.value)}>
                  <MenuItem value="all">Semua actor</MenuItem>
                  <MenuItem value="admin">Admin</MenuItem>
                  <MenuItem value="member">Member</MenuItem>
                  <MenuItem value="telegram_admin">Telegram Admin</MenuItem>
                  <MenuItem value="system">System</MenuItem>
                </Select>
              </FormControl>
              <TextField
                size="small"
                label="Action (contains)"
                placeholder="mis. payment, signal, bridge_command"
                value={action}
                onChange={(e) => setAction(e.target.value)}
                InputProps={{ startAdornment: <SearchIcon fontSize="small" sx={{ mr: 1, color: 'text.secondary' }} /> }}
                sx={{ minWidth: 240 }}
              />
              <TextField
                size="small"
                label="Entity Type"
                placeholder="mis. signal, payment, bridge_command"
                value={entityType}
                onChange={(e) => setEntityType(e.target.value)}
                sx={{ minWidth: 200 }}
              />
              <FormControl size="small" sx={{ minWidth: 110 }}>
                <InputLabel id="audit-limit">Limit</InputLabel>
                <Select labelId="audit-limit" label="Limit" value={limit} onChange={(e) => setLimit(e.target.value)}>
                  <MenuItem value="50">50</MenuItem>
                  <MenuItem value="100">100</MenuItem>
                  <MenuItem value="200">200</MenuItem>
                  <MenuItem value="500">500</MenuItem>
                </Select>
              </FormControl>
              <Button variant="contained" onClick={load}>
                Terapkan
              </Button>
            </Stack>
          </Stack>
        </MainCard>
      </Grid>

      <Grid size={{ xs: 12 }}>
        <MainCard title={`Riwayat Aksi (${logs.length})`}>
          {loading ? (
            <Box sx={{ display: 'flex', justifyContent: 'center', py: 4 }}>
              <CircularProgress />
            </Box>
          ) : logs.length === 0 ? (
            <Typography color="text.secondary">Tidak ada audit log untuk filter ini.</Typography>
          ) : (
            <TableContainer>
              <Table size="small">
                <TableHead>
                  <TableRow>
                    <TableCell>Waktu</TableCell>
                    <TableCell>Actor</TableCell>
                    <TableCell>Action</TableCell>
                    <TableCell>Entity</TableCell>
                    <TableCell>Metadata</TableCell>
                    <TableCell align="right">Aksi</TableCell>
                  </TableRow>
                </TableHead>
                <TableBody>
                  {logs.map((l) => (
                    <TableRow key={l.id} hover>
                      <TableCell>{formatDate(l.created_at)}</TableCell>
                      <TableCell>
                        <Chip size="small" label={l.actor_type} color={actorColors[l.actor_type] || 'default'} variant="outlined" />
                        <Typography variant="caption" color="text.secondary" display="block">
                          {l.actor_id}
                        </Typography>
                      </TableCell>
                      <TableCell>
                        <Typography variant="body2" fontWeight={600}>
                          {l.action}
                        </Typography>
                      </TableCell>
                      <TableCell>
                        {l.entity_type}
                        {l.entity_id ? ` · ${l.entity_id}` : ''}
                      </TableCell>
                      <TableCell sx={{ maxWidth: 280 }}>
                        <Typography variant="caption" color="text.secondary" sx={{ wordBreak: 'break-word' }}>
                          {l.metadata ? JSON.stringify(l.metadata) : '-'}
                        </Typography>
                      </TableCell>
                      <TableCell align="right">
                        <Button size="small" onClick={() => setDetail(l)}>
                          Detail
                        </Button>
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </TableContainer>
          )}
        </MainCard>
      </Grid>

      <Dialog open={Boolean(detail)} onClose={() => setDetail(null)} maxWidth="md" fullWidth>
        <DialogTitle>Detail Audit</DialogTitle>
        <DialogContent dividers>
          {detail && (
            <Stack spacing={1.5}>
              <Grid container spacing={2}>
                {[
                  ['ID', detail.id],
                  ['Waktu', formatDate(detail.created_at)],
                  ['Actor', `${detail.actor_type} · ${detail.actor_id}`],
                  ['Action', detail.action],
                  ['Entity', `${detail.entity_type} · ${detail.entity_id}`],
                  ['IP', detail.ip || '-']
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
              <Typography variant="subtitle2">Metadata</Typography>
              <Box component="pre" sx={{ p: 1.5, bgcolor: 'action.hover', borderRadius: 1, overflow: 'auto', fontSize: 12 }}>
                {JSON.stringify(detail.metadata || {}, null, 2)}
              </Box>
            </Stack>
          )}
        </DialogContent>
      </Dialog>
    </Grid>
  );
}
