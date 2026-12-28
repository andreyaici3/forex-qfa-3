import { Link as RouterLink, Outlet } from 'react-router-dom';

import AppBar from '@mui/material/AppBar';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Container from '@mui/material/Container';
import Stack from '@mui/material/Stack';
import Toolbar from '@mui/material/Toolbar';
import Typography from '@mui/material/Typography';

import { getToken } from 'api/client';

export default function PublicLayout() {
  const loggedIn = Boolean(getToken());
  return (
    <Box sx={{ minHeight: '100vh', bgcolor: 'background.default' }}>
      <AppBar position="sticky" color="inherit" elevation={0} sx={{ borderBottom: '1px solid', borderColor: 'divider' }}>
        <Toolbar>
          <Typography
            component={RouterLink}
            to="/signals"
            variant="h5"
            sx={{ textDecoration: 'none', color: 'text.primary', fontWeight: 700, flexGrow: 1 }}
          >
            QFA - Autotrade
          </Typography>
          <Stack direction="row" spacing={1}>
            <Button component={RouterLink} to="/signals" color="inherit">
              Live Signal
            </Button>
            <Button component={RouterLink} to="/history" color="inherit">
              Riwayat
            </Button>
            {loggedIn ? (
              <Button component={RouterLink} to="/dashboard/default" variant="contained">
                Panel
              </Button>
            ) : (
              <>
                <Button component={RouterLink} to="/pages/login" variant="outlined">
                  Login
                </Button>
                <Button component={RouterLink} to="/pages/register" variant="contained">
                  Daftar
                </Button>
              </>
            )}
          </Stack>
        </Toolbar>
      </AppBar>
      <Container maxWidth="lg" sx={{ py: 3 }}>
        <Outlet />
      </Container>
    </Box>
  );
}
