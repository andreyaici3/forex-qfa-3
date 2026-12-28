import { useCallback, useEffect, useState } from 'react';
import { useLocation } from 'react-router-dom';

import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import Chip from '@mui/material/Chip';
import CircularProgress from '@mui/material/CircularProgress';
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

import ContentCopyOutlinedIcon from '@mui/icons-material/ContentCopyOutlined';
import CreditCardOutlinedIcon from '@mui/icons-material/CreditCardOutlined';
import OpenInNewOutlinedIcon from '@mui/icons-material/OpenInNewOutlined';
import UploadFileOutlinedIcon from '@mui/icons-material/UploadFileOutlined';

import MainCard from 'ui-component/cards/MainCard';
import { billingApi, mt5Api } from 'api/client';

const paymentStatusColors = { pending: 'warning', approved: 'success', rejected: 'error' };

function fmt(v) {
  if (v === undefined || v === null) return '-';
  const n = Number(v);
  return Number.isNaN(n) ? String(v) : n.toLocaleString('id-ID');
}
function formatDate(v) {
  return v ? new Date(v).toLocaleString('id-ID') : '-';
}

function SummaryTile({ label, value, color, sub }) {
  return (
    <Card variant="outlined" sx={{ height: '100%' }}>
      <Box sx={{ p: 2 }}>
        <Typography variant="caption" color="text.secondary" sx={{ textTransform: 'uppercase', letterSpacing: 0.6 }}>
          {label}
        </Typography>
        <Typography variant="h3" sx={{ mt: 0.5, color }}>
          {value}
        </Typography>
        {sub && (
          <Typography variant="caption" color="text.secondary">
            {sub}
          </Typography>
        )}
      </Box>
    </Card>
  );
}

export default function Billing() {
  const location = useLocation();
  const requestedAccountId = location.state?.accountId || '';
  const [accounts, setAccounts] = useState([]);
  const [summary, setSummary] = useState(null);
  const [payments, setPayments] = useState([]);
  const [invite, setInvite] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');
  const [copied, setCopied] = useState(false);

  const [accountId, setAccountId] = useState('');
  const [months, setMonths] = useState('1');
  const [amount, setAmount] = useState('');
  const [proofFile, setProofFile] = useState(null);
  const [formError, setFormError] = useState('');
  const [submitting, setSubmitting] = useState(false);

  const load = useCallback(async () => {
    setError('');
    try {
      const [accData, sumData, payData, inviteData] = await Promise.all([
        mt5Api.list(),
        mt5Api.licenseSummary(),
        billingApi.listMine(),
        billingApi.inviteInfo()
      ]);
      const list = Array.isArray(accData) ? accData : accData?.accounts || [];
      setAccounts(list);
      setSummary(sumData);
      setPayments(payData?.payments || []);
      setInvite(inviteData);
      if (list.length && !accountId) {
        const exists = requestedAccountId && list.some((a) => a.id === requestedAccountId);
        setAccountId(exists ? requestedAccountId : list[0].id);
      }
    } catch (err) {
      setError(err.message || 'Gagal memuat data langganan');
    } finally {
      setLoading(false);
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  const handleSubmit = async (event) => {
    event.preventDefault();
    setFormError('');
    setSuccess('');
    if (!accountId) {
      setFormError('Pilih akun MT5 terlebih dahulu.');
      return;
    }
    const m = Number(months);
    const a = Number(amount);
    if (!Number.isInteger(m) || m < 1 || m > 120) {
      setFormError('Jumlah bulan harus 1-120.');
      return;
    }
    if (!Number.isFinite(a) || a <= 0) {
      setFormError('Nominal harus lebih dari 0.');
      return;
    }
    const fd = new FormData();
    fd.append('mt5_account_id', accountId);
    fd.append('months', String(m));
    fd.append('amount', String(a));
    if (proofFile) fd.append('proof', proofFile);
    setSubmitting(true);
    try {
      await billingApi.create(fd);
      setSuccess('Permintaan pembayaran terkirim. Menunggu review admin.');
      setAmount('');
      setProofFile(null);
      await load();
    } catch (err) {
      setFormError(err.message || 'Gagal mengirim pembayaran');
    } finally {
      setSubmitting(false);
    }
  };

  const copyInvite = async () => {
    if (!invite?.invite_link) return;
    try {
      await navigator.clipboard.writeText(invite.invite_link);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 2000);
    } catch {
      setCopied(false);
    }
  };

  if (loading) {
    return (
      <Box sx={{ display: 'flex', justifyContent: 'center', py: 6 }}>
        <CircularProgress />
      </Box>
    );
  }

  const activeAccounts = summary?.accounts || [];

  return (
    <Grid container spacing={2}>
      <Grid size={{ xs: 12 }}>
        <MainCard title="Langganan & Billing">
          <Stack spacing={2}>
            {error && <Alert severity="error">{error}</Alert>}
            {success && <Alert severity="success">{success}</Alert>}
            <Grid container spacing={2}>
              <Grid size={{ xs: 12, sm: 6, md: 3 }}>
                <SummaryTile
                  label="Status Langganan"
                  value={summary?.is_subscriber_active ? 'Aktif' : 'Tidak Aktif'}
                  color={summary?.is_subscriber_active ? 'success.main' : 'warning.main'}
                  sub={summary?.is_subscriber_active ? 'Akses signal penuh' : 'Signal di-mask'}
                />
              </Grid>
              <Grid size={{ xs: 12, sm: 6, md: 3 }}>
                <SummaryTile label="Akun MT5" value={summary?.total_accounts ?? accounts.length} />
              </Grid>
              <Grid size={{ xs: 12, sm: 6, md: 3 }}>
                <SummaryTile label="Akun Aktif" value={summary?.active_accounts ?? 0} color="success.main" />
              </Grid>
              <Grid size={{ xs: 12, sm: 6, md: 3 }}>
                <SummaryTile label="Expired" value={summary?.expired_accounts ?? 0} color="warning.main" />
              </Grid>
            </Grid>
          </Stack>
        </MainCard>
      </Grid>

      <Grid size={{ xs: 12, md: 5 }}>
        <MainCard title="Status Lisensi per Akun">
          {activeAccounts.length === 0 ? (
            <Typography color="text.secondary">Belum ada akun MT5.</Typography>
          ) : (
            <TableContainer>
              <Table size="small">
                <TableHead>
                  <TableRow>
                    <TableCell>Akun</TableCell>
                    <TableCell>Status</TableCell>
                    <TableCell>Expiry</TableCell>
                  </TableRow>
                </TableHead>
                <TableBody>
                  {activeAccounts.map((a) => (
                    <TableRow key={a.id}>
                      <TableCell>{a.name || a.label || a.id}</TableCell>
                      <TableCell>
                        <Chip
                          size="small"
                          label={a.status}
                          color={a.status === 'active' ? 'success' : a.status === 'expired' ? 'warning' : 'default'}
                        />
                      </TableCell>
                      <TableCell>{formatDate(a.license_expires_at)}</TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </TableContainer>
          )}
        </MainCard>
      </Grid>

      <Grid size={{ xs: 12, md: 7 }}>
        <MainCard title="Channel Telegram Private">
          <Stack spacing={1.5}>
            <Alert severity={invite?.is_subscriber_active ? 'success' : 'info'}>
              {invite?.is_subscriber_active
                ? 'Langganan aktif. Gunakan link invite di bawah (sekali pakai) untuk join channel private.'
                : 'Link invite channel diberikan setelah pembayaran disetujui admin dan lisensi aktif.'}
            </Alert>
            {invite?.invite_link ? (
              <>
                <Stack direction={{ xs: 'column', sm: 'row' }} spacing={1}>
                  <TextField size="small" fullWidth value={invite.invite_link} InputProps={{ readOnly: true }} label="Invite Link" />
                  <Button variant="outlined" startIcon={<ContentCopyOutlinedIcon />} onClick={copyInvite}>
                    {copied ? 'Tersalin' : 'Salin'}
                  </Button>
                  <Button
                    variant="contained"
                    startIcon={<OpenInNewOutlinedIcon />}
                    component="a"
                    href={invite.invite_link}
                    target="_blank"
                    rel="noreferrer"
                  >
                    Join
                  </Button>
                </Stack>
                <Typography variant="caption" color="text.secondary">
                  Berlaku sampai {formatDate(invite.expires_at)}
                </Typography>
              </>
            ) : (
              <Typography variant="body2" color="text.secondary">
                Belum ada invite link aktif. Link juga dikirim via chat pribadi Telegram bila akun Telegram sudah terhubung.
              </Typography>
            )}
          </Stack>
        </MainCard>
      </Grid>

      <Grid size={{ xs: 12 }}>
        <MainCard title="Buat Permintaan Pembayaran">
          <Box component="form" onSubmit={handleSubmit}>
            <Stack spacing={2}>
              {formError && <Alert severity="error">{formError}</Alert>}
              {accounts.length === 0 ? (
                <Alert severity="warning">Tambahkan akun MT5 terlebih dahulu sebelum membuat pembayaran.</Alert>
              ) : (
                <>
                  <Grid container spacing={2}>
                    <Grid size={{ xs: 12, md: 4 }}>
                      <FormControl fullWidth size="small">
                        <InputLabel id="pay-account">Akun MT5</InputLabel>
                        <Select labelId="pay-account" label="Akun MT5" value={accountId} onChange={(e) => setAccountId(e.target.value)}>
                          {accounts.map((a) => (
                            <MenuItem key={a.id} value={a.id}>
                              {a.name || a.label || a.login} — {a.login}
                            </MenuItem>
                          ))}
                        </Select>
                      </FormControl>
                    </Grid>
                    <Grid size={{ xs: 6, md: 2 }}>
                      <TextField
                        size="small"
                        fullWidth
                        type="number"
                        label="Bulan"
                        value={months}
                        onChange={(e) => setMonths(e.target.value)}
                        inputProps={{ min: 1, max: 120 }}
                      />
                    </Grid>
                    <Grid size={{ xs: 6, md: 3 }}>
                      <TextField
                        size="small"
                        fullWidth
                        type="number"
                        label="Nominal (Rp)"
                        value={amount}
                        onChange={(e) => setAmount(e.target.value)}
                        inputProps={{ min: 0 }}
                      />
                    </Grid>
                    <Grid size={{ xs: 12, md: 3 }}>
                      <Button variant="outlined" component="label" fullWidth startIcon={<UploadFileOutlinedIcon />}>
                        {proofFile ? proofFile.name : 'Upload Bukti Bayar'}
                        <input
                          type="file"
                          hidden
                          accept="image/png,image/jpeg,image/webp,application/pdf"
                          onChange={(e) => setProofFile(e.target.files?.[0] || null)}
                        />
                      </Button>
                    </Grid>
                  </Grid>
                  <Typography variant="caption" color="text.secondary">
                    Bukti bayar opsional (png/jpeg/webp/pdf, maks 5MB). Admin akan mereview dan memperpanjang lisensi akun.
                  </Typography>
                  <Button type="submit" variant="contained" startIcon={<CreditCardOutlinedIcon />} disabled={submitting} sx={{ alignSelf: 'flex-start' }}>
                    {submitting ? 'Mengirim...' : 'Kirim Permintaan'}
                  </Button>
                </>
              )}
            </Stack>
          </Box>
        </MainCard>
      </Grid>

      <Grid size={{ xs: 12 }}>
        <MainCard title="Riwayat Pembayaran">
          {payments.length === 0 ? (
            <Typography color="text.secondary">Belum ada pembayaran.</Typography>
          ) : (
            <TableContainer>
              <Table size="small">
                <TableHead>
                  <TableRow>
                    <TableCell>Tanggal</TableCell>
                    <TableCell>Akun</TableCell>
                    <TableCell align="right">Bulan</TableCell>
                    <TableCell align="right">Nominal</TableCell>
                    <TableCell>Status</TableCell>
                    <TableCell>Bukti</TableCell>
                    <TableCell>Catatan Admin</TableCell>
                  </TableRow>
                </TableHead>
                <TableBody>
                  {payments.map((p) => (
                    <TableRow key={p.id} hover>
                      <TableCell>{formatDate(p.created_at)}</TableCell>
                      <TableCell>{p.account_label || '-'}</TableCell>
                      <TableCell align="right">{p.months}</TableCell>
                      <TableCell align="right">{fmt(p.amount)}</TableCell>
                      <TableCell>
                        <Chip size="small" label={p.status} color={paymentStatusColors[p.status] || 'default'} />
                      </TableCell>
                      <TableCell>{p.has_proof ? 'Ada' : '-'}</TableCell>
                      <TableCell>{p.admin_note || '-'}</TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </TableContainer>
          )}
        </MainCard>
      </Grid>
    </Grid>
  );
}
