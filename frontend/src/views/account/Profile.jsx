import { useNavigate } from 'react-router-dom';

import Button from '@mui/material/Button';
import Chip from '@mui/material/Chip';
import Divider from '@mui/material/Divider';
import Stack from '@mui/material/Stack';
import Typography from '@mui/material/Typography';
import Box from '@mui/material/Box';

import MainCard from 'ui-component/cards/MainCard';
import { useAuth } from 'contexts/AuthContext';

function Row({ label, value }) {
  return (
    <Stack direction={{ xs: 'column', sm: 'row' }} spacing={1} sx={{ py: 1 }}>
      <Typography variant="subtitle2" sx={{ minWidth: 180 }}>
        {label}
      </Typography>
      <Typography variant="body2" sx={{ wordBreak: 'break-word' }}>
        {value}
      </Typography>
    </Stack>
  );
}

export default function Profile() {
  const { user, logout } = useAuth();
  const navigate = useNavigate();

  if (!user) return null;

  const handleLogout = () => {
    logout();
    navigate('/pages/login', { replace: true });
  };

  return (
    <MainCard title="Profil">
      <Stack divider={<Divider flexItem />}>
        <Row label="Nama" value={user.name || '-'} />
        <Row label="Email" value={user.email} />
        <Row
          label="Role"
          value={
            <Chip label={user.role} size="small" color={user.role === 'admin' ? 'secondary' : 'primary'} variant="outlined" />
          }
        />
        <Row label="Terdaftar" value={user.created_at ? new Date(user.created_at).toLocaleString('id-ID') : '-'} />
      </Stack>

      <Box sx={{ mt: 3 }}>
        <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
          <Button variant="contained" color="error" onClick={handleLogout}>
            Logout
          </Button>
        </Stack>
      </Box>
    </MainCard>
  );
}
