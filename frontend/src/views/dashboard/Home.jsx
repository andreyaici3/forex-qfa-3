import { Link } from 'react-router-dom';

import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import Grid from '@mui/material/Grid';
import Stack from '@mui/material/Stack';
import Typography from '@mui/material/Typography';

import MainCard from 'ui-component/cards/MainCard';
import { useAuth } from 'contexts/AuthContext';

export default function Home() {
  const { user } = useAuth();

  return (
    <Grid container spacing={2}>
      <Grid size={{ xs: 12 }}>
        <MainCard title="Dashboard">
          <Stack spacing={1}>
            <Typography variant="h4">Halo, {user?.name || user?.email}</Typography>
            <Typography variant="body2" color="text.secondary">
              Anda login sebagai <strong>{user?.role}</strong>.
            </Typography>
          </Stack>
        </MainCard>
      </Grid>

      <Grid size={{ xs: 12 }}>
        <MainCard
          title="Panduan Strategy per Symbol"
          secondary={
            <Stack direction="row" spacing={1}>
              <Button size="small" variant="outlined" component={Link} to="/panduan">
                Panduan Lengkap
              </Button>
              <Button size="small" variant="contained" component={Link} to="/account/mt5">
                Buka Akun MT5
              </Button>
            </Stack>
          }
        >
          <Stack spacing={2}>
            <Typography variant="body2" color="text.secondary">
              Setiap akun MT5 memiliki daftar strategy per symbol. Satu symbol hanya bisa punya satu strategy pada akun yang
              sama, jadi pengaturan langsung melekat pada symbol tersebut tanpa perlu membuat strategy terpisah.
            </Typography>

            <Grid container spacing={2}>
              <Grid size={{ xs: 12, md: 6 }}>
                <Card variant="outlined" sx={{ p: 2, height: '100%' }}>
                  <Typography variant="h6" sx={{ mb: 1 }}>
                    Langkah membuat strategy
                  </Typography>
                  <Box component="ol" sx={{ pl: 2.5, m: 0, '& li': { mb: 0.75 } }}>
                    <Typography component="li" variant="body2">
                      Buka menu <strong>Akun → Akun MT5</strong>, lalu tambahkan akun MT5 (Demo/Live) bila belum ada.
                    </Typography>
                    <Typography component="li" variant="body2">
                      Pada kartu akun, klik <strong>Strategy</strong> lalu tombol <strong>Tambah Symbol Strategy</strong>.
                    </Typography>
                    <Typography component="li" variant="body2">
                      Isi <strong>Symbol Signal</strong> (contoh: XAUUSD) dan <strong>Broker Symbol</strong> (contoh: XAUUSDm).
                    </Typography>
                    <Typography component="li" variant="body2">
                      Atur <strong>Arah</strong> (Long/Buy, Short/Sell, atau Both), <strong>Lot</strong>, dan status aktif.
                    </Typography>
                    <Typography component="li" variant="body2">
                      Pilih <strong>Mode Exit</strong>: TP/SL atau Trailing, lalu isi parameter yang sesuai.
                    </Typography>
                    <Typography component="li" variant="body2">
                      Atur switch <strong>Opposite Close</strong>, lalu klik <strong>Simpan</strong>.
                    </Typography>
                  </Box>
                </Card>
              </Grid>

              <Grid size={{ xs: 12, md: 6 }}>
                <Card variant="outlined" sx={{ p: 2, height: '100%' }}>
                  <Typography variant="h6" sx={{ mb: 1 }}>
                    Mode Exit: TP/SL
                  </Typography>
                  <Stack spacing={1}>
                    <Typography variant="body2">
                      Posisi ditutup saat Take Profit atau Stop Loss tercapai.
                    </Typography>
                    <Typography variant="body2">
                      <strong>TP Mode</strong>: <strong>Pips</strong> (jarak dalam pips), <strong>Percentage</strong> (persentase
                      dari harga entry), atau <strong>Index TP</strong> (kelipatan integer). Isi <strong>TP Value</strong> sesuai
                      mode.
                    </Typography>
                    <Typography variant="body2">
                      <strong>SL Mode</strong>: <strong>Pips</strong> atau <strong>Percentage</strong>. Isi <strong>SL Value</strong>{' '}
                      lebih besar dari 0. Kosongkan TP/SL jika tidak ingin memasang target tersebut.
                    </Typography>
                  </Stack>
                </Card>
              </Grid>

              <Grid size={{ xs: 12, md: 6 }}>
                <Card variant="outlined" sx={{ p: 2, height: '100%' }}>
                  <Typography variant="h6" sx={{ mb: 1 }}>
                    Mode Exit: Trailing
                  </Typography>
                  <Stack spacing={1}>
                    <Typography variant="body2">
                      Stop Loss digeser otomatis mengikuti arah profit. Pilih <strong>Satuan</strong> <strong>Points</strong> atau{' '}
                      <strong>Pips</strong>, lalu pilih jenis trailing:
                    </Typography>
                    <Typography variant="body2">
                      <strong>Distance</strong> — SL menjaga jarak <strong>Trail Distance</strong> dari harga. Isi <strong>Trail Distance</strong>{' '}
                      (&gt; 0), <strong>Trail Step</strong> (minimal pergerakan sebelum SL digeser), <strong>Trail Activation</strong>{' '}
                      (ambang profit sebelum trailing mulai; 0 = langsung aktif), dan <strong>Trail Floor</strong> (lantai profit
                      minimal; 0 = tanpa lantai).
                    </Typography>
                    <Typography variant="body2">
                      <strong>Step</strong> — SL yang sudah terpasang menjadi acuan, lalu digeser per <strong>Trail Step</strong>{' '}
                      (&gt; 0). Posisi wajib sudah memiliki SL.
                    </Typography>
                    <Typography variant="body2">
                      <strong>BEP (Break-Even)</strong> — saat profit mencapai <strong>BE Target</strong>, SL dipindahkan ke titik
                      entry (ditambah/dikurangi <strong>BE Offset</strong>) lalu dikunci.
                    </Typography>
                  </Stack>
                </Card>
              </Grid>

              <Grid size={{ xs: 12, md: 6 }}>
                <Card variant="outlined" sx={{ p: 2, height: '100%' }}>
                  <Typography variant="h6" sx={{ mb: 1 }}>
                    Opposite Close
                  </Typography>
                  <Stack spacing={1}>
                    <Typography variant="body2">
                      <strong>ON</strong> — jika muncul signal berlawanan untuk symbol yang sama, posisi sebelumnya akan ditutup
                      paksa sebelum mengeksekusi signal baru.
                    </Typography>
                    <Typography variant="body2">
                      <strong>OFF</strong> — posisi sebelumnya dibiarkan terbuka; signal berlawanan tidak memaksa penutupan.
                    </Typography>
                    <Alert severity="info" sx={{ mt: 1 }}>
                      Pastikan <strong>Symbol Signal</strong> sama dengan symbol yang dikirim oleh signal, dan{' '}
                      <strong>Broker Symbol</strong> sama dengan symbol di akun MT5 Anda.
                    </Alert>
                  </Stack>
                </Card>
              </Grid>
            </Grid>
          </Stack>
        </MainCard>
      </Grid>
    </Grid>
  );
}
