import { useCallback, useEffect, useState } from 'react';

import Alert from '@mui/material/Alert';
import Grid from '@mui/material/Grid';

import MainCard from 'ui-component/cards/MainCard';
import OrchestratorPanel from './OrchestratorPanel';
import { mt5Api } from 'api/client';

export default function AdminBridge() {
  const [accounts, setAccounts] = useState([]);
  const [error, setError] = useState('');

  const loadAccounts = useCallback(async () => {
    setError('');
    try {
      const data = await mt5Api.adminList();
      setAccounts(data?.accounts || []);
    } catch (err) {
      setError(err.message || 'Gagal memuat akun MT5');
    }
  }, []);

  useEffect(() => {
    loadAccounts();
  }, [loadAccounts]);

  return (
    <Grid container spacing={2}>
      {error && (
        <Grid size={{ xs: 12 }}>
          <Alert severity="error">{error}</Alert>
        </Grid>
      )}
      <Grid size={{ xs: 12 }}>
        <OrchestratorPanel accounts={accounts} />
      </Grid>
      <Grid size={{ xs: 12 }}>
        <MainCard title="Catatan Bridge">
          <Alert severity="info">
            Pengaturan konfigurasi bridge per akun (host, port, notifikasi, rotate API key, download .env) ada di menu{' '}
            <strong>Admin → Akun MT5</strong>. Upload file .env ke Windows VPS dilakukan dari panel Orkestrator di atas; isi .env
            disusun server-side dari akun MT5 yang dipilih.
          </Alert>
        </MainCard>
      </Grid>
    </Grid>
  );
}
