import { useCallback, useEffect, useState } from 'react';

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
import FormControl from '@mui/material/FormControl';
import Grid from '@mui/material/Grid';
import InputLabel from '@mui/material/InputLabel';
import MenuItem from '@mui/material/MenuItem';
import Select from '@mui/material/Select';
import Stack from '@mui/material/Stack';
import TextField from '@mui/material/TextField';
import Typography from '@mui/material/Typography';

import CheckCircleOutlineIcon from '@mui/icons-material/CheckCircleOutline';
import CancelOutlinedIcon from '@mui/icons-material/CancelOutlined';
import ReceiptLongOutlinedIcon from '@mui/icons-material/ReceiptLongOutlined';
import RefreshOutlinedIcon from '@mui/icons-material/RefreshOutlined';

import MainCard from 'ui-component/cards/MainCard';
import { billingApi } from 'api/client';

const statusColors = { pending: 'warning', approved: 'success', rejected: 'error' };

function fmt(v) {
  if (v === undefined || v === null) return '-';
  const n = Number(v);
  return Number.isNaN(n) ? String(v) : n.toLocaleString('id-ID');
}
function formatDate(v) {
  return v ? new Date(v).toLocaleString('id-ID') : '-';
}

function ProofViewer({ paymentId, hasProof }) {
  const [url, setUrl] = useState('');
  const [type, setType] = useState('');
  const [error, setError] = useState('');

  useEffect(() => {
    let active = true;
    let objectUrl = '';
    setUrl('');
    setType('');
    setError('');
    if (!paymentId || !hasProof) return undefined;
    billingApi
      .proofBlob(paymentId)
      .then((blob) => {
        if (!active) return;
        objectUrl = URL.createObjectURL(blob);
        setType(blob.type || '');
        setUrl(objectUrl);
      })
      .catch((err) => {
        if (active) setError(err.message || 'Gagal memuat bukti');
      });
    return () => {
      active = false;
      if (objectUrl) URL.revokeObjectURL(objectUrl);
    };
  }, [paymentId, hasProof]);

  if (!hasProof) return <Typography color="text.secondary">Tidak ada bukti bayar.</Typography>;
  if (error) return <Alert severity="error">{error}</Alert>;
  if (!url) return <CircularProgress size={24} />;
  if (type.startsWith('image/')) {
    return <Box component="img" src={url} alt="bukti bayar" sx={{ width: '100%', maxHeight: 520, objectFit: 'contain', borderRadius: 1 }} />;
  }
  return <Box component="iframe" src={url} title="bukti bayar" sx={{ width: '100%', height: 520, border: 0, borderRadius: 1 }} />;
}

export default function AdminPayments() {
  const [payments, setPayments] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');
  const [statusFilter, setStatusFilter] = useState('pending');
  const [busyId, setBusyId] = useState('');

  const [detail, setDetail] = useState(null);
  const [rejectTarget, setRejectTarget] = useState(null);
  const [rejectReason, setRejectReason] = useState('');
  const [rejectError, setRejectError] = useState('');
  const [rejecting, setRejecting] = useState(false);

  const load = useCallback(async () => {
    setError('');
    try {
      const params = {};
      if (statusFilter !== 'all') params.status = statusFilter;
      const data = await billingApi.adminList(params);
      setPayments(data?.payments || []);
    } catch (err) {
      setError(err.message || 'Gagal memuat pembayaran');
    } finally {
      setLoading(false);
    }
  }, [statusFilter]);

  useEffect(() => {
    load();
  }, [load]);

  const approve = async (payment) => {
    if (!window.confirm(`Approve pembayaran ${payment.user_email} — ${payment.months} bulan? Lisensi akun akan diperpanjang.`)) return;
    setBusyId(payment.id);
    setError('');
    setSuccess('');
    try {
      const res = await billingApi.adminApprove(payment.id);
      const inviteMsg = res?.invite_link
        ? ` Invite channel dibuat${res.invite_sent_dm ? ' dan dikirim via DM Telegram' : ''}.`
        : ' Invite channel belum dibuat (cek konfigurasi bot/channel).';
      setSuccess(`Pembayaran approved. Lisensi diperpanjang ${payment.months} bulan.${inviteMsg}`);
      setDetail(null);
      await load();
    } catch (err) {
      setError(err.message || 'Gagal approve pembayaran');
    } finally {
      setBusyId('');
    }
  };

  const openReject = (payment) => {
    setRejectTarget(payment);
    setRejectReason('');
    setRejectError('');
  };

  const submitReject = async () => {
    if (!rejectTarget) return;
    if (!rejectReason.trim()) {
      setRejectError('Alasan reject wajib diisi.');
      return;
    }
    setRejecting(true);
    setRejectError('');
    try {
      await billingApi.adminReject(rejectTarget.id, rejectReason.trim());
      setRejectTarget(null);
      setDetail(null);
      setSuccess('Pembayaran ditolak.');
      await load();
    } catch (err) {
      setRejectError(err.message || 'Gagal reject pembayaran');
    } finally {
      setRejecting(false);
    }
  };

  return (
    <Grid container spacing={2}>
      <Grid size={{ xs: 12 }}>
        <MainCard
          title="Antrian Pembayaran"
          secondary={
            <Button size="small" variant="outlined" startIcon={<RefreshOutlinedIcon />} onClick={load}>
              Refresh
            </Button>
          }
        >
          <Stack spacing={2}>
            {error && <Alert severity="error">{error}</Alert>}
            {success && <Alert severity="success">{success}</Alert>}
            <FormControl size="small" sx={{ minWidth: 180 }}>
              <InputLabel id="payment-status-filter">Status</InputLabel>
              <Select labelId="payment-status-filter" label="Status" value={statusFilter} onChange={(e) => setStatusFilter(e.target.value)}>
                <MenuItem value="pending">Pending</MenuItem>
                <MenuItem value="approved">Approved</MenuItem>
                <MenuItem value="rejected">Rejected</MenuItem>
                <MenuItem value="all">Semua</MenuItem>
              </Select>
            </FormControl>
          </Stack>
        </MainCard>
      </Grid>

      <Grid size={{ xs: 12 }}>
        {loading ? (
          <Box sx={{ display: 'flex', justifyContent: 'center', py: 6 }}>
            <CircularProgress />
          </Box>
        ) : payments.length === 0 ? (
          <MainCard>
            <Typography color="text.secondary">Tidak ada pembayaran untuk status ini.</Typography>
          </MainCard>
        ) : (
          <Grid container spacing={2}>
            {payments.map((p) => (
              <Grid key={p.id} size={{ xs: 12, md: 6, xl: 4 }}>
                <Card variant="outlined" sx={{ height: '100%' }}>
                  <Box sx={{ p: 2 }}>
                    <Stack spacing={1.5}>
                      <Stack direction="row" justifyContent="space-between" alignItems="center">
                        <Stack direction="row" spacing={1} alignItems="center">
                          <ReceiptLongOutlinedIcon fontSize="small" color="action" />
                          <Typography variant="subtitle2" fontWeight={700}>
                            {p.user_email}
                          </Typography>
                        </Stack>
                        <Chip size="small" label={p.status} color={statusColors[p.status] || 'default'} />
                      </Stack>
                      <Stack direction="row" spacing={2} flexWrap="wrap">
                        <Box>
                          <Typography variant="caption" color="text.secondary">
                            Akun
                          </Typography>
                          <Typography variant="body2" fontWeight={600}>
                            {p.account_label || '-'}
                          </Typography>
                        </Box>
                        <Box>
                          <Typography variant="caption" color="text.secondary">
                            Durasi
                          </Typography>
                          <Typography variant="body2" fontWeight={600}>
                            {p.months} bulan
                          </Typography>
                        </Box>
                        <Box>
                          <Typography variant="caption" color="text.secondary">
                            Nominal
                          </Typography>
                          <Typography variant="body2" fontWeight={600}>
                            Rp {fmt(p.amount)}
                          </Typography>
                        </Box>
                      </Stack>
                      <Typography variant="caption" color="text.secondary">
                        Dibuat {formatDate(p.created_at)}
                      </Typography>
                      {p.admin_note && (
                        <Alert severity={p.status === 'rejected' ? 'error' : 'info'} sx={{ py: 0 }}>
                          Catatan: {p.admin_note}
                        </Alert>
                      )}
                      <Stack direction="row" spacing={1}>
                        <Button size="small" variant="outlined" onClick={() => setDetail(p)}>
                          Detail &amp; Bukti
                        </Button>
                        {p.status === 'pending' && (
                          <>
                            <Button
                              size="small"
                              variant="contained"
                              color="success"
                              startIcon={<CheckCircleOutlineIcon />}
                              disabled={busyId === p.id}
                              onClick={() => approve(p)}
                            >
                              Approve
                            </Button>
                            <Button size="small" variant="outlined" color="error" startIcon={<CancelOutlinedIcon />} onClick={() => openReject(p)}>
                              Reject
                            </Button>
                          </>
                        )}
                      </Stack>
                    </Stack>
                  </Box>
                </Card>
              </Grid>
            ))}
          </Grid>
        )}
      </Grid>

      <Dialog open={Boolean(detail)} onClose={() => setDetail(null)} maxWidth="md" fullWidth>
        <DialogTitle>Detail Pembayaran</DialogTitle>
        <DialogContent dividers>
          {detail && (
            <Stack spacing={2}>
              <Grid container spacing={2}>
                {[
                  ['User', detail.user_email],
                  ['Akun MT5', detail.account_label],
                  ['Durasi', `${detail.months} bulan`],
                  ['Nominal', `Rp ${fmt(detail.amount)}`],
                  ['Status', detail.status],
                  ['Dibuat', formatDate(detail.created_at)],
                  ['Reviewed', formatDate(detail.reviewed_at)],
                  ['Catatan Admin', detail.admin_note || '-']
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
              <Typography variant="subtitle2">Bukti Pembayaran</Typography>
              <ProofViewer paymentId={detail.id} hasProof={detail.has_proof} />
            </Stack>
          )}
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setDetail(null)}>Tutup</Button>
          {detail?.status === 'pending' && (
            <>
              <Button color="error" variant="outlined" onClick={() => openReject(detail)}>
                Reject
              </Button>
              <Button color="success" variant="contained" disabled={busyId === detail.id} onClick={() => approve(detail)}>
                Approve
              </Button>
            </>
          )}
        </DialogActions>
      </Dialog>

      <Dialog open={Boolean(rejectTarget)} onClose={() => setRejectTarget(null)} maxWidth="sm" fullWidth>
        <DialogTitle>Tolak Pembayaran</DialogTitle>
        <DialogContent dividers>
          <Stack spacing={2}>
            {rejectTarget && (
              <Typography variant="body2">
                Tolak pembayaran dari <strong>{rejectTarget.user_email}</strong> untuk akun{' '}
                <strong>{rejectTarget.account_label}</strong> ({rejectTarget.months} bulan)?
              </Typography>
            )}
            {rejectError && <Alert severity="error">{rejectError}</Alert>}
            <TextField
              autoFocus
              fullWidth
              multiline
              minRows={3}
              label="Alasan reject"
              value={rejectReason}
              onChange={(e) => setRejectReason(e.target.value)}
            />
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setRejectTarget(null)}>Batal</Button>
          <Button color="error" variant="contained" disabled={rejecting} onClick={submitReject}>
            {rejecting ? 'Memproses...' : 'Tolak'}
          </Button>
        </DialogActions>
      </Dialog>
    </Grid>
  );
}
