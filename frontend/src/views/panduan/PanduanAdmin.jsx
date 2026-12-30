import { Link } from 'react-router-dom';

import Alert from '@mui/material/Alert';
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

const mappingRows = [
  ['entry_mode=market + direction', 'POST /trading/orders type BUY / SELL', 'price null (harga pasar)'],
  ['entry_mode=pending + entry_price_ref', 'type BUY_LIMIT / SELL_LIMIT + price', 'zone_low = harga terbaik (buy low, sell high); zone_high = sisi kebalikan; zone_mid = tengah'],
  ['lot', 'volume', 'harus > 0'],
  ['max_slippage_points / default bridge', 'deviation', 'points'],
  ['default_magic / default_comment bridge', 'magic / comment', 'comment maks 31 karakter'],
  ['tp_mode pips/percentage/index_tp', 'tp (harga absolut)', 'pips = 10 × point; index_tp dari take_profit_targets'],
  ['sl_mode pips/percentage', 'sl (harga absolut)', 'arah buy/sell otomatis'],
  ['exit_mode=trailing + trail_*', 'POST /trading/trailing', 'distance/step/activation/floor/be_target/be_offset, mode points/pips'],
  ['opposite_close=ON', 'DELETE /trading/orders/{ticket} / POST /trading/positions/{ticket}/close + DELETE trailing', 'dijalankan sebelum order berlawanan'],
  ['pending → open', 'POST /account/orders/status (worker 10s)', 'filled/partial → open + trailing'],
  ['posisi selesai / profit', 'POST /account/positions/status + GET /account/history/deals', 'closed + close_price + net_profit'],
  ['signal full_tp', 'cancel/close semua eksekusi aktif signal', 'reason full_tp']
];

export default function PanduanAdmin() {
  return (
    <Stack spacing={2}>
      <MainCard
        title="Panduan Admin — QFA Autotrade"
        secondary={
          <Stack direction="row" spacing={1} flexWrap="wrap" useFlexGap>
            <Button size="small" variant="contained" component={Link} to="/admin/mt5-accounts">
              Admin Akun MT5
            </Button>
            <Button size="small" variant="outlined" component={Link} to="/admin/runtime">
              Runtime
            </Button>
          </Stack>
        }
      >
        <Stack spacing={2}>
          <Alert severity="info">
            Panduan ini khusus <strong>admin</strong>: lisensi akun, konfigurasi bridge, orkestrator VPS, upload/hapus bridge,
            webhook signal, monitoring eksekusi, dan masking data member. Panduan member dipisahkan agar member tidak melihat
            detail operasional admin.
          </Alert>

          <Divider>1. Tanggung Jawab & Menu Admin</Divider>
          <Grid container spacing={2}>
            <Grid size={{ xs: 12, md: 6 }}>
              <Section title="Menu Utama">
                <Row label="Admin → Akun MT5">Daftar semua akun member, lisensi, bridge, orkestrator VPS, install, Check Health/Check Akun, download .env, rotate key, hapus bridge.</Row>
                <Row label="Admin → Bridge">Ringkasan semua bridge dan panel orkestrator.</Row>
                <Row label="Admin → Sinyal">Riwayat signal, hit TP, revision, dan cancel manual.</Row>
                <Row label="Admin → Runtime">Status runtime dan statistik bridge.</Row>
                <Row label="Admin → Audit / Pembayaran">Audit trail aksi API dan review pembayaran lisensi.</Row>
              </Section>
            </Grid>
            <Grid size={{ xs: 12, md: 6 }}>
              <Section title="Status Akun & Lisensi">
                <Row label="Aktif">`expires_at` terisi dan belum lewat. Hanya akun ini yang ikut eksekusi signal.</Row>
                <Row label="Expired">`expires_at` sudah lewat.</Row>
                <Row label="Nonaktif">`expires_at` kosong/null.</Row>
                <Row label="Grant / Revoke">Tombol <strong>Lisensi</strong> di kartu akun: beri perpanjangan (bulan/hari/tanggal) atau cabut lisensi. Akun baru member default Nonaktif sampai admin memberi lisensi.</Row>
              </Section>
            </Grid>
          </Grid>

          <Divider>2. Setting Bridge per Akun</Divider>
          <Grid container spacing={2}>
            <Grid size={{ xs: 12, md: 6 }}>
              <Section title="Field Bridge">
                <Row label="Protocol">`http` atau `https` untuk request server Go → bridge.</Row>
                <Row label="Host / Bridge Port">IP/domain VPS dan port REST bridge. Host + port harus unik antar akun.</Row>
                <Row label="Path">Prefix URL API opsional, mis. `/bridge`.</Row>
                <Row label="MT5 Port (.env)">Nilai `MT5_PORT` yang ditulis ke file `.env` bridge.</Row>
                <Row label="Terminal Path">Path `terminal64.exe` di VPS; otomatis terisi saat install orkestrator.</Row>
                <Row label="Trading Defaults">`MT5_DEFAULT_MAGIC`, `MT5_DEFAULT_DEVIATION_POINTS`, `MT5_DEFAULT_COMMENT` dipakai jika strategy tidak override.</Row>
                <Row label="Notifikasi">`notify_enabled`, Telegram token/chat id, webhook URL/secret ke `.env`.</Row>
                <Row label="API Key Bridge">Digenerate sistem dan ditampilkan sekali saat create/rotate. Request ke bridge memakai header `X-API-Key`.</Row>
              </Section>
            </Grid>
            <Grid size={{ xs: 12, md: 6 }}>
              <Section title="Aksi Bridge">
                <Row label="Download .env">Menyusun `.env` lengkap server-side (password MT5, API key, notifikasi didekripsi).</Row>
                <Row label="Rotate Key">Mengganti API key bridge; key lama langsung tidak berlaku.</Row>
                <Row label="Check Health">Modal loading + hasil: status bridge, MT5 connected, Algo Trading, warnings (mis. algo mati), identity, supervisor, data akun.</Row>
                <Row label="Check Akun">Modal loading + hasil data akun MT5: login, balance, equity, leverage, izin trading.</Row>
                <Row label="Hapus Bridge (DB)">Menghapus konfigurasi bridge dari akun di aplikasi.</Row>
                <Alert severity="warning">
                  Member tidak pernah melihat IP/port/path asli bridge. Semua response member di-mask dengan `internal/masking`.
                  Jangan berikan detail bridge mentah ke member.
                </Alert>
              </Section>
            </Grid>
          </Grid>

          <Divider>3. Orkestrator VPS Windows</Divider>
          <Grid container spacing={2}>
            <Grid size={{ xs: 12, md: 6 }}>
              <Section title="VPS & Agent">
                <Row label="Daftar / Tambah VPS">Panel orkestrator di Admin → Akun MT5 menampilkan daftar VPS, status agent, dan job install.</Row>
                <Row label="Config Agent">Download config agent, rotate token, lihat port yang dipakai, dan artifact manifest/build.</Row>
                <Row label="Pasang ke VPS">Pilih akun MT5 lalu Pasang ke VPS. Folder root default `C:\mt5\acc-&lt;8char&gt;` berisi subfolder `mt5` (terminal MT5) dan `bridge`. Terminal path menjadi `&lt;root&gt;\mt5\terminal64.exe`.</Row>
                <Row label="API Key otomatis">Saat install, backend otomatis menyiapkan/menyinkronkan baris bridge akun (host/port/terminal path/API key) dan mengirimnya ke orkestrator.</Row>
                <Row label="Tracking Install">Lihat job install, events, env hasil install, dan artifacts. Pastikan job selesai sukses sebelum akun dieksekusi.</Row>
              </Section>
            </Grid>
            <Grid size={{ xs: 12, md: 6 }}>
              <Section title="Upload .env & Hapus Bridge di VPS">
                <Row label="Upload .env">Panel orkestrator mengirim `.env` yang disusun server ke folder `bridge` di VPS. Agent menulis `.env` + backup `.env.bak`; bridge tidak restart otomatis, restart manual jika perlu.</Row>
                <Row label="Hapus Bridge + MT5">Tombol Hapus Bridge + MT5 di baris MT5 terpasang membuat job `remove_bridge`. Agent menghapus folder akun penuh (`mt5.target_dir`, berisi `mt5` dan `bridge` termasuk `.venv` dan `.env`). Progres job (status/step/progress/pesan) tampil di baris tersebut dan auto-refresh selama berjalan. Hentikan proses MT5/bridge manual di VPS dulu.</Row>
                <Row label="Tanpa Agent">Tombol Tanpa Agent menandai install terhapus paksa (`force=true`, tanpa antrean job agent) untuk kasus folder sudah dihapus manual di VPS. Port dan folder akun langsung bebas dipakai lagi.</Row>
                <Row label="Hapus VPS">Hapus VPS hanya menghapus registrasi VPS + riwayat job di orkestrator; file di Windows VPS tidak ikut terhapus.</Row>
                <Row label="Konfigurasi">Pastikan `MT5_ORCHESTRATOR_URL`, `MT5_ORCHESTRATOR_API_KEY`, dan timeout `.env` backend benar.</Row>
                <Alert severity="warning">
                  Hapus Bridge + MT5 bersifat destruktif untuk folder akun di VPS (MT5 + bridge). Konfirmasi target VPS dan
                  folder akun sebelum menjalankan job.
                </Alert>
              </Section>
            </Grid>
          </Grid>

          <Divider>4. Signal Webhook & Environment Backend</Divider>
          <Grid container spacing={2}>
            <Grid size={{ xs: 12, md: 6 }}>
              <Section title="Environment Wajib">
                <Row label="SIGNAL_API_KEY">API key untuk header `X-API-KEY` pada `POST /api/v1/signals/ingest`.</Row>
                <Row label="SIGNAL_ALLOWED_CHAT_ID">Whitelist chat_id signal. Jika diisi dan chat_id payload berbeda, endpoint membalas 200 OK tetapi tidak memproses apa pun.</Row>
                <Row label="MT5_CREDENTIALS_KEY">Kunci enkripsi kredensial MT5 & secret bridge.</Row>
                <Row label="DB_* / JWT_SECRET">Database PostgreSQL dan penandatangan JWT. Migrasi otomatis mengikuti `DB_AUTO_MIGRATE`.</Row>
              </Section>
            </Grid>
            <Grid size={{ xs: 12, md: 6 }}>
              <Section title="Perilaku Ingestion Signal">
                <Row label="Entry">Payload berisi symbol, chat_id, direction, zone, take_profit. Arah dinormalisasi: buy/long dan sell/short.</Row>
                <Row label="Arah berlawanan">Signal aktif symbol+chat_id yang berlawanan ditutup lalu signal baru dibuat; signal lama tidak dieksekusi ulang.</Row>
                <Row label="Hit TP">Menyimpan tp_index dan pips. Duplikat index/pips diabaikan; urutan lompat tetap memakai pips TP index terbesar.</Row>
                <Row label="Full TP">Jika TP index mencapai jumlah target, signal closed reason `full_tp` dan eksekusi aktif ditutup/dibatalkan.</Row>
              </Section>
            </Grid>
          </Grid>

          <Divider>5. Pemetaan Strategy → MT5 Bridge</Divider>
          <TableContainer>
            <Table size="small">
              <TableHead>
                <TableRow sx={{ '& th': { fontWeight: 700, bgcolor: 'action.hover' } }}>
                  <TableCell>Strategy</TableCell>
                  <TableCell>Dikirim ke Bridge</TableCell>
                  <TableCell>Keterangan</TableCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {mappingRows.map(([a, b, c]) => (
                  <TableRow key={a}>
                    <TableCell sx={{ fontWeight: 600 }}>{a}</TableCell>
                    <TableCell sx={{ fontFamily: 'monospace', fontSize: 12 }}>{b}</TableCell>
                    <TableCell>{c}</TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </TableContainer>

          <Divider>6. Monitoring Eksekusi & Pertumbuhan Akun</Divider>
          <Grid container spacing={2}>
            <Grid size={{ xs: 12, md: 6 }}>
              <Section title="Data yang Disimpan per Eksekusi">
                <Row label="Order">Signal, akun, strategy, symbol/broker symbol, direction, entry mode, order type, volume, requested price, SL, TP, ticket, position ticket.</Row>
                <Row label="Status">`pending`, `open`, `closed`, `cancelled`, `failed`, close reason (`tp`/`sl`/`opposite`/`full_tp`/`broker`), trailing started, last error.</Row>
                <Row label="Profit">`open_price`, `close_price`, `profit`, `net_profit`, `running_profit`, `opened_at`, `closed_at`, `profit_synced_at`.</Row>
                <Row label="Audit">`request_payload` dan `response_payload` bridge tersimpan di `signal_executions`.</Row>
              </Section>
            </Grid>
            <Grid size={{ xs: 12, md: 6 }}>
              <Section title="End-point Riwayat Posisi">
                <Row label="Member">`GET /api/v1/me/mt5-accounts/{'{id}'}/positions` dan `POST .../positions/reconcile` (ownership dicek).</Row>
                <Row label="Admin">`GET /api/v1/admin/mt5-accounts/{'{id}'}/positions`.</Row>
                <Row label="Growth">Respons memuat ringkasan realized P/L, win/loss, jumlah posisi closed dengan signal TP, dan jumlah `signal_tp_but_loss_count` (sinyal TP tetapi akun minus), plus balance/equity live dan estimasi growth.</Row>
                <Row label="Worker">Sync setiap 10 detik: pending order → status order, open/closed → positions/status, fallback history deals untuk profit closed; reconcile manual melengkapi profit closed yang belum tersinkron.</Row>
              </Section>
            </Grid>
          </Grid>

          <Divider>7. Troubleshooting Admin</Divider>
          <Section title="Kemungkinan Kendala">
            <Row label="Member tidak ada order">Cek lisensi aktif, strategy enabled, direction/symbol cocok, bridge ada + Check Health OK, Algo Trading MT5 aktif.</Row>
            <Row label="Install job gagal">Cek koneksi orkestrator, agent token, port bentrok di VPS, dan event job install.</Row>
            <Row label="Bridge tidak bisa dihubungi">Cek host/port/path, firewall VPS, proses bridge berjalan, dan API key setelah rotate (upload ulang .env ke VPS).</Row>
            <Row label="Profit closed kosong">Jalankan reconcile akun; jika tetap kosong cek `/account/positions/status` dan `/account/history/deals` di bridge.</Row>
            <Row label="Trailing step/BEP ditolak bridge">Strategy belum memiliki SL awal; isi SL mode/value strategy.</Row>
            <Row label="Signal chat_id ditolak 200">`SIGNAL_ALLOWED_CHAT_ID` di backend tidak sama dengan chat_id payload; periksa konfigurasi env.</Row>
          </Section>

          <Alert severity="success">
            Semua perubahan strategy, bridge, dan hasil eksekusi bisa diaudit dari database dan log server. Jangan pernah membagikan
            API key, password MT5, atau isi `.env` bridge ke member.
          </Alert>
        </Stack>
      </MainCard>
    </Stack>
  );
}
