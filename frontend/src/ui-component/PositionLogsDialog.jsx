import PropTypes from 'prop-types';

import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Chip from '@mui/material/Chip';
import CircularProgress from '@mui/material/CircularProgress';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogTitle from '@mui/material/DialogTitle';
import Button from '@mui/material/Button';
import Divider from '@mui/material/Divider';
import Stack from '@mui/material/Stack';
import Typography from '@mui/material/Typography';

const statusColors = {
  done: 'success',
  success: 'success',
  sent: 'info',
  queued: 'warning',
  retry: 'warning',
  failed: 'error',
  cancelled: 'warning'
};

function formatDate(v) {
  return v ? new Date(v).toLocaleString('id-ID') : '-';
}

function prettyBody(body) {
  if (!body) return '';
  try {
    return JSON.stringify(JSON.parse(body), null, 2);
  } catch {
    return body;
  }
}

function parseErrorBody(body) {
  if (!body) return null;
  try {
    const parsed = JSON.parse(body);
    if (parsed && typeof parsed === 'object' && (parsed.error || parsed.message)) {
      return { error: parsed.error || '', message: parsed.message || '' };
    }
  } catch {
    // bukan JSON, tampilkan raw body
  }
  return null;
}

export default function PositionLogsDialog({ open, onClose, title, logs, loading, error, simple = false }) {
  const ordered = [...(logs || [])].reverse();
  return (
    <Dialog open={open} onClose={onClose} maxWidth="md" fullWidth>
      <DialogTitle>
        <Stack spacing={0.5}>
          <Typography variant="h4">Log Bridge Posisi</Typography>
          {title && (
            <Typography variant="body2" color="text.secondary">
              {title}
            </Typography>
          )}
        </Stack>
      </DialogTitle>
      <DialogContent dividers>
        {loading && (
          <Box sx={{ display: 'flex', justifyContent: 'center', py: 4 }}>
            <CircularProgress />
          </Box>
        )}
        {error && <Alert severity="error">{error}</Alert>}
        {!loading && !error && ordered.length === 0 && (
          <Typography color="text.secondary">Belum ada log bridge untuk posisi ini.</Typography>
        )}
        {!loading && ordered.length > 0 && simple && (
          <Stack spacing={0} divider={<Divider flexItem />}>
            {ordered.map((log) => (
              <Box key={log.id} sx={{ py: 1.5 }}>
                <Stack direction="row" spacing={1} alignItems="center" justifyContent="space-between" flexWrap="wrap" useFlexGap>
                  <Stack direction="row" spacing={0.75} alignItems="center" flexWrap="wrap" useFlexGap>
                    <Typography variant="body2" fontWeight={700}>
                      {log.label || log.event}
                    </Typography>
                    <Chip size="small" label={log.status || 'info'} color={statusColors[log.status] || 'default'} />
                  </Stack>
                  <Typography variant="caption" color="text.secondary">
                    {formatDate(log.created_at)}
                  </Typography>
                </Stack>
                {log.message && (
                  <Typography variant="caption" color="text.secondary" display="block" sx={{ mt: 0.5 }}>
                    {log.message}
                  </Typography>
                )}
                {(log.http_status || log.response_body) && (
                  <Box sx={{ mt: 1 }}>
                    {(() => {
                      const errBody = parseErrorBody(log.response_body);
                      if (errBody) {
                        return (
                          <Typography variant="caption" color="text.secondary" display="block" sx={{ wordBreak: 'break-word' }}>
                            HTTP {log.http_status || '-'} - {errBody.error}
                            <Box component="span" display="block">
                              Message: {errBody.message || '-'}
                            </Box>
                          </Typography>
                        );
                      }
                      return (
                        <>
                          <Typography variant="caption" color="text.secondary" display="block" mb={0.5}>
                            HTTP {log.http_status || '-'} — Response body
                          </Typography>
                          <Box
                            component="pre"
                            sx={{
                              m: 0,
                              p: 1,
                              bgcolor: 'action.hover',
                              borderRadius: 1,
                              overflow: 'auto',
                              fontSize: 11,
                              maxHeight: 220,
                              whiteSpace: 'pre-wrap',
                              wordBreak: 'break-word'
                            }}
                          >
                            {prettyBody(log.response_body)}
                          </Box>
                        </>
                      );
                    })()}
                  </Box>
                )}
              </Box>
            ))}
          </Stack>
        )}
        {!loading && ordered.length > 0 && !simple && (
          <Stack spacing={0} divider={<Divider flexItem />}>
            {ordered.map((log) => (
              <Stack key={log.id} direction={{ xs: 'column', sm: 'row' }} spacing={1.5} sx={{ py: 1.5 }}>
                <Box sx={{ width: { xs: '100%', sm: 145 }, flexShrink: 0 }}>
                  <Typography variant="caption" color="text.secondary" display="block">
                    {formatDate(log.created_at)}
                  </Typography>
                </Box>
                <Box sx={{ minWidth: 0, flex: 1 }}>
                  <Stack direction="row" spacing={0.75} alignItems="center" flexWrap="wrap" useFlexGap mb={0.5}>
                    <Chip size="small" label={log.status || 'info'} color={statusColors[log.status] || 'default'} />
                    <Chip size="small" label={log.event} variant="outlined" />
                    {log.action && <Chip size="small" label={log.action} variant="outlined" color="primary" />}
                  </Stack>
                  {log.message && (
                    <Typography variant="body2" sx={{ wordBreak: 'break-word' }}>
                      {log.message}
                    </Typography>
                  )}
                  {log.payload && Object.keys(log.payload).length > 0 && (
                    <Box
                      component="pre"
                      sx={{
                        mt: 1,
                        mb: 0,
                        p: 1,
                        bgcolor: 'action.hover',
                        borderRadius: 1,
                        overflow: 'auto',
                        fontSize: 11,
                        maxHeight: 180
                      }}
                    >
                      {JSON.stringify(log.payload, null, 2)}
                    </Box>
                  )}
                </Box>
              </Stack>
            ))}
          </Stack>
        )}
      </DialogContent>
      <DialogActions>
        <Button onClick={onClose}>Tutup</Button>
      </DialogActions>
    </Dialog>
  );
}

PositionLogsDialog.propTypes = {
  open: PropTypes.bool,
  onClose: PropTypes.func,
  title: PropTypes.string,
  logs: PropTypes.array,
  loading: PropTypes.bool,
  error: PropTypes.string,
  simple: PropTypes.bool
};
