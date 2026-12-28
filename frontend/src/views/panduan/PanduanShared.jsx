import Card from '@mui/material/Card';
import Grid from '@mui/material/Grid';
import Stack from '@mui/material/Stack';
import Typography from '@mui/material/Typography';

export function Section({ title, children }) {
  return (
    <Card variant="outlined" sx={{ p: 2.5, height: '100%' }}>
      <Typography variant="h5" sx={{ mb: 1.5 }}>
        {title}
      </Typography>
      <Stack spacing={1.25}>{children}</Stack>
    </Card>
  );
}

export function Row({ label, children }) {
  return (
    <Stack direction={{ xs: 'column', sm: 'row' }} spacing={0.5} sx={{ alignItems: { sm: 'flex-start' } }}>
      <Typography variant="body2" fontWeight={700} sx={{ minWidth: { sm: 190 } }}>
        {label}
      </Typography>
      <Typography variant="body2" color="text.secondary" component="div" sx={{ flex: 1 }}>
        {children}
      </Typography>
    </Stack>
  );
}

export function TwoCol({ children }) {
  return (
    <Grid container spacing={2}>
      {children}
    </Grid>
  );
}
