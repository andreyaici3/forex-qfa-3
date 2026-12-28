import { useCallback, useEffect, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';

import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import Chip from '@mui/material/Chip';
import CircularProgress from '@mui/material/CircularProgress';
import Dialog from '@mui/material/Dialog';
import DialogContent from '@mui/material/DialogContent';
import Divider from '@mui/material/Divider';
import Grid from '@mui/material/Grid';
import Stack from '@mui/material/Stack';
import Typography from '@mui/material/Typography';

import ArrowBackIcon from '@mui/icons-material/ArrowBack';
import CancelOutlinedIcon from '@mui/icons-material/CancelOutlined';
import RefreshOutlinedIcon from '@mui/icons-material/RefreshOutlined';

import MainCard from 'ui-component/cards/MainCard';
import AuthImage from 'ui-component/AuthImage';
import { mediaURL, signalApi } from 'api/client';
import { formatDate, formatPips, formatPrice, outcomeChip, signalStatusChip } from './Signals';

function Field({ label, value }) {
  return (
    <Grid size={{ xs: 6, sm: 4, md: 3 }}>
      <Typography variant="caption" color="text.secondary" sx={{ textTransform: 'uppercase', letterSpacing: 0.4 }}>
        {label}
      </Typography>
      <Typography variant="body2" fontWeight={600} sx={{ wordBreak: 'break-word' }}>
        {value === undefined || value === null || value === '' ? '-' : value}
      </Typography>
    </Grid>
  );
}

export default function AdminSignalDetail() {
  const { id } = useParams();
  const navigate = useNavigate();
  const [data, setData] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const [preview, setPreview] = useState('');

  const load = useCallback(async () => {
    if (!id) return;
    setError('');
    try {
      const res = await signalApi.adminDetail(id);
      setData(res);
    } catch (err) {
      setError(err.message || 'Gagal memuat detail signal');
    } finally {
      setLoading(false);
    }
  }, [id]);

  useEffect(() => {
    load();
  }, [load]);

  const handleCancel = async () => {
    if (!data?.signal) return;
    if (!window.confirm(`Cancel signal ${data.signal.code}?`)) return;
    setBusy(true);
    setError('');
    try {
      await signalApi.adminCancel(data.signal.id);
      await load();
    } catch (err) {
      setError(err.message || 'Gagal cancel signal');
    } finally {
      setBusy(false);
    }
  };

  if (loading) {
    return (
      <Box sx={{ display: 'flex', justifyContent: 'center', py: 6 }}>
        <CircularProgress />
      </Box>
    );
  }
  if (error && !data) {
    return (
      <MainCard title="Detail Signal">
        <Alert severity="error">{error}</Alert>
      </MainCard>
    );
  }

  const sig = data?.signal;
  const revisions = data?.revisions || [];
  const results = data?.results || [];
  if (!sig) return null;
  const latestSource = revisions.length ? revisions[revisions.length - 1].image_path : '';

  return (
    <Grid container spacing={2}>
      <Grid size={{ xs: 12 }}>
        <MainCard
          title={
            <Stack direction="row" spacing={1.5} alignItems="center" flexWrap="wrap">
              <Typography variant="h3">{sig.code}</Typography>
              {signalStatusChip(sig.status)}
              {outcomeChip(sig)}
              <Chip size="small" label={`v${sig.version}`} variant="outlined" />
            </Stack>
          }
          secondary={
            <Stack direction="row" spacing={1}>
              <Button size="small" variant="outlined" startIcon={<ArrowBackIcon />} onClick={() => navigate('/admin/signals')}>
                Kembali
              </Button>
              <Button size="small" variant="outlined" startIcon={<RefreshOutlinedIcon />} onClick={load}>
                Refresh
              </Button>
              {(sig.status === 'draft' || sig.status === 'active') && (
                <Button size="small" color="error" variant="outlined" startIcon={<CancelOutlinedIcon />} disabled={busy} onClick={handleCancel}>
                  Cancel
                </Button>
              )}
            </Stack>
          }
        >
          <Stack spacing={2}>
            {error && <Alert severity="error">{error}</Alert>}
            {sig.result_status && (
              <Alert severity={sig.result_status === 'win' ? 'success' : 'error'}>
                Outcome: <strong>{(sig.outcome || '').toUpperCase()}</strong> — result status: <strong>{sig.result_status}</strong>
                {sig.exit_price !== undefined && sig.exit_price !== null && (
                  <>
                    {' '}
                    · Exit: <strong>{formatPrice(sig.exit_price)}</strong>
                  </>
                )}
                {sig.pips !== undefined && sig.pips !== null && (
                  <>
                    {' '}
                    · Pips: <strong>{formatPips(sig.pips)}</strong>
                  </>
                )}
              </Alert>
            )}
            <Grid container spacing={2}>
              <Field label="Symbol" value={sig.symbol} />
              <Field label="Direction" value={sig.direction?.toUpperCase()} />
              <Field label="Order Type" value={sig.order_type} />
              <Field label="Timeframe" value={sig.timeframe} />
              <Field label="Entry" value={formatPrice(sig.price)} />
              <Field label="Take Profit" value={formatPrice(sig.tp)} />
              <Field label="Stop Loss" value={formatPrice(sig.sl)} />
              <Field label="RR" value={Number(sig.rr).toFixed(2)} />
              <Field label="Exit Price" value={sig.exit_price !== undefined && sig.exit_price !== null ? formatPrice(sig.exit_price) : '-'} />
              <Field label="Pips" value={sig.pips !== undefined && sig.pips !== null ? formatPips(sig.pips) : '-'} />
              <Field label="Expiry" value={formatDate(sig.expiry_at)} />
              <Field label="Published" value={formatDate(sig.published_at)} />
              <Field label="Closed" value={formatDate(sig.closed_at)} />
              <Field label="Cancelled" value={formatDate(sig.cancelled_at)} />
              <Field label="Result Analyzed" value={formatDate(sig.result_analyzed_at)} />
              <Field label="Created" value={formatDate(sig.created_at)} />
              <Field label="Updated" value={formatDate(sig.updated_at)} />
              <Field label="Created By TG" value={sig.created_by_telegram_id} />
              <Grid size={{ xs: 12 }}>
                <Typography variant="caption" color="text.secondary">
                  Note
                </Typography>
                <Typography variant="body2">{sig.note || '-'}</Typography>
              </Grid>
            </Grid>
          </Stack>
        </MainCard>
      </Grid>

      <Grid size={{ xs: 12, md: 5 }}>
        <MainCard title="Gambar Sumber (Revisi Terbaru)">
          {latestSource ? (
            <Stack spacing={1}>
              <AuthImage src={mediaURL(sig.id, latestSource)} alt={`${sig.code} sumber`} onClick={setPreview} />
              <Typography variant="caption" color="text.secondary">
                Klik gambar untuk memperbesar.
              </Typography>
            </Stack>
          ) : (
            <Typography color="text.secondary">Belum ada gambar sumber.</Typography>
          )}
        </MainCard>
      </Grid>

      <Grid size={{ xs: 12, md: 7 }}>
        <MainCard title={`Riwayat Revisi (${revisions.length})`}>
          {revisions.length === 0 ? (
            <Typography color="text.secondary">Tidak ada revisi tercatat.</Typography>
          ) : (
            <Stack spacing={2} divider={<Divider flexItem />}>
              {[...revisions].reverse().map((rev) => (
                <Stack key={rev.id} direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                  <Box sx={{ width: { xs: '100%', sm: 160 }, flexShrink: 0 }}>
                    <AuthImage src={mediaURL(sig.id, rev.image_path)} alt={`revisi ${rev.version}`} onClick={setPreview} sx={{ maxHeight: 140 }} />
                  </Box>
                  <Box sx={{ minWidth: 0, flex: 1 }}>
                    <Stack direction="row" spacing={1} alignItems="center" mb={1}>
                      <Chip size="small" label={`v${rev.version}`} color="primary" />
                      <Chip size="small" label={rev.action} variant="outlined" />
                      <Typography variant="caption" color="text.secondary">
                        {formatDate(rev.created_at)}
                      </Typography>
                    </Stack>
                    {rev.parsed_fields && (
                      <Grid container spacing={1}>
                        {['symbol', 'direction', 'order_type', 'price', 'tp', 'sl', 'rr', 'timeframe', 'note'].map(
                          (k) =>
                            rev.parsed_fields[k] !== undefined && (
                              <Grid key={k} size={{ xs: 4, sm: 3 }}>
                                <Typography variant="caption" color="text.secondary" display="block">
                                  {k}
                                </Typography>
                                <Typography variant="body2" fontWeight={600}>
                                  {rev.parsed_fields[k]}
                                </Typography>
                              </Grid>
                            )
                        )}
                      </Grid>
                    )}
                  </Box>
                </Stack>
              ))}
            </Stack>
          )}
        </MainCard>
      </Grid>

      <Grid size={{ xs: 12 }}>
        <MainCard title={`Hasil / Outcome (${results.length})`}>
          {!sig.result_status && results.length === 0 ? (
            <Typography color="text.secondary">Belum ada hasil. Signal masih berjalan atau belum dikirim /result.</Typography>
          ) : (
            <Stack spacing={2} divider={<Divider flexItem />}>
              {results.length === 0 && sig.result_image_path && (
                <Box sx={{ maxWidth: 520 }}>
                  <AuthImage src={mediaURL(sig.id, sig.result_image_path)} alt="hasil signal" onClick={setPreview} />
                </Box>
              )}
              {results.map((res) => (
                <Stack key={res.id} direction={{ xs: 'column', md: 'row' }} spacing={2}>
                  <Box sx={{ width: { xs: '100%', md: 380 }, flexShrink: 0 }}>
                    <AuthImage src={mediaURL(sig.id, res.image_path)} alt="gambar hasil" onClick={setPreview} />
                  </Box>
                  <Box sx={{ minWidth: 0, flex: 1 }}>
                    <Stack direction="row" spacing={1} alignItems="center" mb={1}>
                      <Chip
                        size="small"
                        label={`${(res.parsed_outcome || '').toUpperCase()} / ${res.result_status}`}
                        color={res.result_status === 'win' ? 'success' : 'error'}
                      />
                      <Typography variant="caption" color="text.secondary">
                        {formatDate(res.created_at)}
                      </Typography>
                    </Stack>
                    <Typography variant="caption" color="text.secondary">
                      Parsed Outcome: {res.parsed_outcome} · Result Status: {res.result_status}
                    </Typography>
                    {res.llm_response && (
                      <Box component="pre" sx={{ mt: 1, p: 1.5, bgcolor: 'action.hover', borderRadius: 1, overflow: 'auto', fontSize: 12 }}>
                        {JSON.stringify(res.llm_response, null, 2)}
                      </Box>
                    )}
                  </Box>
                </Stack>
              ))}
            </Stack>
          )}
        </MainCard>
      </Grid>

      <Dialog open={Boolean(preview)} onClose={() => setPreview('')} maxWidth="lg" fullWidth>
        <DialogContent sx={{ p: 1 }}>
          {preview && <Box component="img" src={preview} alt="preview" sx={{ width: '100%', maxHeight: '80vh', objectFit: 'contain' }} />}
        </DialogContent>
      </Dialog>
    </Grid>
  );
}
