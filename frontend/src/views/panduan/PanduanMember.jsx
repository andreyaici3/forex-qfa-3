import { Link } from 'react-router-dom';

import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Divider from '@mui/material/Divider';
import Grid from '@mui/material/Grid';
import Stack from '@mui/material/Stack';
import Table from '@mui/material/Table';
import TableBody from '@mui/material/TableBody';
import TableCell from '@mui/material/TableCell';
import TableContainer from '@mui/material/TableContainer';
import TableHead from '@mui/material/TableHead';
import TableRow from '@mui/material/TableRow';
import Typography from '@mui/material/Typography';

import MainCard from 'ui-component/cards/MainCard';
import { Row, Section } from './PanduanShared';

const strategyRows = [
  ['Symbol Signal', 'Symbol yang dikirim bot signal, mis. XAUUSD / NASDAQ / XAUSCALP (tidak peka huruf besar/kecil).'],
  ['Broker Symbol', 'Symbol versi broker di akun MT5 Anda, mis. XAUUSDm / NAS100. Order dikirim memakai symbol ini.'],
  ['Enabled', 'ON = signal untuk symbol ini dieksekusi. OFF = dilewati tanpa order.'],
  ['Direction', 'Long = hanya signal buy/long. Short = hanya signal sell/short. Both = keduanya.'],
  ['Lot', 'Volume order ke MT5. Harus lebih dari 0 dan sesuai ukuran akun.'],
  ['Entry Mode', 'Market = order BUY/SELL di harga pasar. Pending = BUY_LIMIT/SELL_LIMIT di harga zona signal.'],
  ['Entry Price (pending)', 'zone_low = harga terbaik otomatis (BUY ambil Low, SELL ambil High), zone_high = sisi berlawanan (BUY High, SELL Low), zone_mid = tengah zona.'],
  ['Max Slippage (market)', 'Batas pergeseran harga dalam points. Kosong = pakai default server. Slip melebihi batas membuat order gagal.'],
  ['Exit Mode', 'TP/SL = target tetap. Trailing = SL bergerak otomatis mengikuti harga.'],
  ['TP Mode', 'pips = jarak pips (1 pip = 10 points), percentage = persen dari harga entry, index_tp = target TP ke-N dari signal.'],
  ['SL Mode', 'pips atau percentage dari harga entry. Boleh kosong jika tidak memakai SL.'],
  ['Trail Unit', 'Satuan parameter trailing: points atau pips.'],
  ['Trail Mode', 'distance = SL menjaga jarak; step = SL digeser bertahap; bep = SL dipindah ke break-even setelah target profit.'],
  ['Trail Distance / Step / Activation / Floor', 'Distance (> 0) jarak SL; Step minimal pergerakan sebelum SL digeser; Activation ambang profit awal; Floor lantai profit minimal.'],
  ['BE Target / BE Offset', 'Pada mode bep: profit minimal untuk memicu (BE Target) dan offset SL dari harga entry (0 = persis BEP).'],
  ['Opposite Close', 'ON = order/posisi lama di symbol yang sama ditutup saat signal berlawanan masuk. OFF = dibiarkan (hedging bila broker mengizinkan).']
];

export default function PanduanMember() {
  return (
    <Stack spacing={2}>
      <MainCard
        title="Panduan Member — QFA Autotrade"
        secondary={
          <Stack direction="row" spacing={1} flexWrap="wrap" useFlexGap>
            <Button size="small" variant="contained" component={Link} to="/account/mt5">
              Akun MT5
            </Button>
            <Button size="small" variant="outlined" component={Link} to="/account/positions">
              Riwayat Posisi
            </Button>
          </Stack>
        }
      >
        <Stack spacing={2}>
          <Alert severity="info">
            Panduan ini khusus untuk <strong>member</strong>: akun MT5, lisensi, strategy per symbol, cara signal dieksekusi,
            dan cara membaca pertumbuhan akun. Konfigurasi bridge/VPS adalah kewenangan admin dan tidak ditampilkan ke member.
          </Alert>

          <Divider>1. Alur Pemakaian Member</Divider>
          <Grid container spacing={2}>
            <Grid size={{ xs: 12, md: 6 }}>
              <Section title="Langkah Singkat">
                <Typography variant="body2">1. Login/register, lalu buka menu <strong>Akun → Akun MT5</strong>.</Typography>
                <Typography variant="body2">2. Tambahkan akun MT5 (Demo/Live), isi nama, login, password, server, broker, dan jenis mata uang (USD/IDR/USC).</Typography>
                <Typography variant="body2">3. Admin memasang bridge dan mengaktifkan lisensi akun. Tanpa lisensi aktif, akun tidak dieksekusi meskipun bridge sehat.</Typography>
                <Typography variant="body2">4. Tambahkan <strong>Strategy per Symbol</strong> di kartu akun: pilih symbol signal, broker symbol, arah, lot, mode entry, TP/SL atau trailing, dan opposite close.</Typography>
                <Typography variant="body2">5. Signal masuk otomatis dari webhook. Jika symbol, arah, strategy, dan lisensi cocok, sistem mengirim order ke bridge MT5.</Typography>
                <Typography variant="body2">6. Pantau <strong>Signal Live</strong> untuk progres TP signal dan <strong>Riwayat Posisi</strong> untuk hasil nyata akun.</Typography>
              </Section>
            </Grid>
            <Grid size={{ xs: 12, md: 6 }}>
              <Section title="Status Akun & Lisensi">
                <Row label="Aktif">Tanggal kedaluwarsa ada dan belum lewat. Hanya akun aktif yang dieksekusi.</Row>
                <Row label="Expired">Tanggal kedaluwarsa sudah lewat.</Row>
                <Row label="Nonaktif">Belum ada lisensi (tanggal kosong). Akun bisa disiapkan, tetapi belum dieksekusi.</Row>
                <Alert severity="warning">
                  Tombol <strong>Perpanjang</strong> di halaman Akun MT5 membuka halaman Billing dengan akun terpilih. Setelah
                  pembayaran disetujui admin, lisensi diperpanjang.
                </Alert>
              </Section>
            </Grid>
          </Grid>

          <Divider>2. Strategy per Symbol — Semua Parameter</Divider>
          <Alert severity="info">
            Setiap akun MT5 memiliki daftar strategy per symbol. Satu symbol hanya punya satu strategy pada akun yang sama.
            Semua parameter di bawah dipakai saat signal masuk.
          </Alert>
          <TableContainer>
            <Table size="small">
              <TableHead>
                <TableRow sx={{ '& th': { fontWeight: 700, bgcolor: 'action.hover' } }}>
                  <TableCell>Parameter</TableCell>
                  <TableCell>Penjelasan</TableCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {strategyRows.map(([name, desc]) => (
                  <TableRow key={name}>
                    <TableCell sx={{ fontWeight: 600, width: 230 }}>{name}</TableCell>
                    <TableCell>{desc}</TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </TableContainer>

          <Grid container spacing={2}>
            <Grid size={{ xs: 12, md: 6 }}>
              <Section title="Mode Entry: Market vs Pending">
                <Row label="Market">Order `BUY`/`SELL` dieksekusi di harga pasar. Harga acuan TP/SL memakai harga pasar saat itu; jika tidak tersedia, memakai tengah zona signal.</Row>
                <Row label="Risiko market">Harga bisa slip dalam batas `max_slippage`. Jika slip melebihi batas, order gagal. TP/SL dihitung dari harga acuan, bukan harga fill aktual.</Row>
                <Row label="Pending">Order `BUY_LIMIT`/`SELL_LIMIT` dipasang di harga zona. Pilihan Harga Terbaik otomatis memakai harga low untuk buy dan harga high untuk sell. Limit fill di harga diminta atau lebih baik, tetapi bisa tidak tereksekusi jika harga tidak menyentuh zona.</Row>
              </Section>
            </Grid>
            <Grid size={{ xs: 12, md: 6 }}>
              <Section title="Trailing Stop">
                <Row label="Distance">SL mengikuti harga dengan jarak `trail_distance` (&gt; 0). `trail_step` menentukan minimal pergerakan sebelum SL digeser; `trail_activation` ambang profit awal; `trail_floor` lantai profit.</Row>
                <Row label="Step">SL awal yang sudah terpasang digeser per `trail_step` (&gt; 0). Wajib ada SL awal dari strategy.</Row>
                <Row label="BEP">SL awal dibiarkan sampai profit mencapai `trail_be_target` (&gt; 0), lalu dipindah ke `entry ± trail_be_offset` dan dikunci.</Row>
                <Row label="TP/SL awal">Pada mode trailing, TP/SL tetap bisa diisi sebagai TP/SL awal order (dibutuhkan mode step/BEP dan berguna sebagai target tambahan).</Row>
              </Section>
            </Grid>
          </Grid>

          <Divider>3. Cara Signal Dieksekusi</Divider>
          <Grid container spacing={2}>
            <Grid size={{ xs: 12, md: 6 }}>
              <Section title="Siklus Signal">
                <Row label="Entry">Signal buy/long atau sell/short menyimpan symbol, zona, dan daftar target TP. Arah berlawanan untuk symbol yang sama menutup signal lama lalu membuka signal baru.</Row>
                <Row label="Hit TP">Setiap notifikasi TP mencatat index TP dan pips. Duplikat (index/pips sama) diabaikan. Jika urutan TP lompat, profit signal mengikuti pips TP index terbesar.</Row>
                <Row label="Full TP">Jika TP terakhir tercapai, signal ditutup dengan alasan `full_tp` dan semua eksekusi aktif signal itu ditutup/dibatalkan.</Row>
                <Row label="Duplikat entry">Signal arah sama yang masuk berulang tidak membuat posisi baru; order pending/open yang ada disesuaikan.</Row>
              </Section>
            </Grid>
            <Grid size={{ xs: 12, md: 6 }}>
              <Section title="Opposite Close & Pending">
                <Row label="Opposite Close ON">Saat signal berlawanan masuk, order pending dibatalkan dan posisi open di symbol tersebut ditutup dulu, lalu signal baru dieksekusi.</Row>
                <Row label="Opposite Close OFF">Posisi lama dibiarkan terbuka; signal baru menjadi order terpisah bila broker mengizinkan hedging.</Row>
                <Row label="Pending → Open">Order pending dipantau otomatis. Setelah filled, status menjadi open dan trailing dimulai (jika mode trailing). Jika expired/dibatalkan, status menjadi cancelled.</Row>
                <Row label="Posisi closed">Saat posisi ditutup TP/SL/opposite/full_tp, sistem menyinkronkan harga close dan profit bersih dari bridge.</Row>
              </Section>
            </Grid>
          </Grid>

          <Divider>4. Riwayat Posisi & Pertumbuhan Akun</Divider>
          <Grid container spacing={2}>
            <Grid size={{ xs: 12, md: 6 }}>
              <Section title="Cara Membaca Ringkasan">
                <Row label="Signal TP">Menunjukkan progres sinyal (mis. TP 2/3 dan total pips signal). Ini pergerakan harga sinyal, bukan uang akun.</Row>
                <Row label="Profit Akun">Hasil nyata posisi di akun: untuk closed memakai profit bersih dari broker (setelah swap/komisi); untuk open memakai running/floating profit.</Row>
                <Row label="Balance / Equity">Diambil live dari bridge jika terhubung. Balance = saldo setelah posisi closed; Equity = balance ± floating P/L.</Row>
                <Row label="Realized P/L">Total hasil bersih posisi yang sudah closed di riwayat ini.</Row>
                <Row label="Growth (Estimasi)">Realized P/L dibanding estimasi saldo awal (balance saat ini − realized P/L). Estimasi dapat berbeda jika ada deposit/withdrawal atau transaksi di luar sistem.</Row>
              </Section>
            </Grid>
            <Grid size={{ xs: 12, md: 6 }}>
              <Section title="Kenapa Signal Bisa Sering TP tapi Akun Minus?">
                <Typography variant="body2">
                  Kartu <strong>Sinyal TP tapi Akun Minus</strong> menghitung posisi closed yang signal-nya sudah hit TP minimal
                  sekali tetapi hasil bersih akun negatif. Penyebab umum:
                </Typography>
                <Box component="ul" sx={{ pl: 2.5, m: 0, '& li': { mb: 0.5 } }}>
                  <Typography component="li" variant="body2">Lot terlalu besar dibanding jarak SL/TP strategy.</Typography>
                  <Typography component="li" variant="body2">Entry market slippage, spread lebar, atau fill jauh dari zona.</Typography>
                  <Typography component="li" variant="body2">TP strategy terlalu dekat (mis. TP pips/percentage) sehingga close sebelum sinyal mencapai target penuh.</Typography>
                  <Typography component="li" variant="body2">Trailing step/BEP mengunci profit kecil lalu harga berbalik atau kena SL awal.</Typography>
                  <Typography component="li" variant="body2">Swap, komisi, atau opposite close menutup posisi sebelum sinyal full TP.</Typography>
                </Box>
                <Alert severity="info">
                  Gunakan tombol <strong>Reconcile dari Bridge</strong> jika profit bersih posisi closed belum muncul. Posisi open
                  dan order pending disinkronkan otomatis setiap beberapa detik.
                </Alert>
              </Section>
            </Grid>
          </Grid>

          <Divider>5. Check Health & Check Akun</Divider>
          <Section title="Fitur Diagnostik Member">
            <Row label="Check Health">Mengecek koneksi bridge dan MT5, serta menampilkan peringatan seperti Algo Trading masih mati.</Row>
            <Row label="Check Akun">Menampilkan data akun dari MT5 (login, balance, equity, leverage, izin trading) tanpa membuka alamat/IP bridge asli.</Row>
            <Row label="Informasi di-mask">Host, port, path, terminal path, dan endpoint sensitif disamarkan. Member tidak dapat mengubah setting bridge.</Row>
            <Alert severity="warning">
              Jika Check Health menunjukkan warning <strong>Algo Trading belum aktif</strong>, minta admin mengaktifkan Allow Algo
              Trading di MT5 VPS. Order bisa gagal meskipun bridge merespons.
            </Alert>
          </Section>

          <Divider>6. Troubleshooting Member</Divider>
          <Section title="Kemungkinan Kendala">
            <Row label="Tidak ada order masuk">Cek status akun Aktif, strategy Enabled, direction cocok dengan signal, symbol signal sama persis, dan broker symbol ada di MT5.</Row>
            <Row label="Check Health gagal">Bridge belum diatur admin atau sedang offline. Hubungi admin dengan menyebut nama akun MT5.</Row>
            <Row label="Pending tidak tereksekusi">Harga tidak menyentuh zona pending. Order akan tetap pending sampai filled atau cancelled/expired.</Row>
            <Row label="Order market gagal">Harga bergeser melebihi max slippage atau margin tidak cukup. Perbesar batas slippage atau kecilkan lot.</Row>
            <Row label="Trailing step/BEP gagal">Pastikan SL awal terisi di strategy; mode step/BEP membutuhkan SL awal.</Row>
            <Row label="Profit closed belum muncul">Klik Reconcile dari Bridge. Jika masih kosong, bridge belum memiliki history deal/status closed untuk ticket tersebut.</Row>
          </Section>

          <Alert severity="success">
            Semua eksekusi strategy dan hasil profit tercatat per akun di Riwayat Posisi, sehingga Anda bisa menilai performa sinyal
            dan performa akun secara terpisah.
          </Alert>
        </Stack>
      </MainCard>
    </Stack>
  );
}
