import { useCallback, useEffect, useState } from 'react';
import { Link } from 'react-router-dom';

import Alert from '@mui/material/Alert';
import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Card from '@mui/material/Card';
import CircularProgress from '@mui/material/CircularProgress';
import Grid from '@mui/material/Grid';
import Stack from '@mui/material/Stack';
import Typography from '@mui/material/Typography';
import { useTheme } from '@mui/material/styles';

import RefreshOutlinedIcon from '@mui/icons-material/RefreshOutlined';
import Chart from 'react-apexcharts';

import MainCard from 'ui-component/cards/MainCard';
import { useAuth } from 'contexts/AuthContext';
import { signalApi } from 'api/client';

function fmtPips(v) {
  if (v === undefined || v === null) return '-';
  const n = Number(v);
  if (Number.isNaN(n)) return '-';
  return `${n > 0 ? '+' : ''}${n.toLocaleString('id-ID', { maximumFractionDigits: 2 })}`;
}

function StatTile({ label, value, sub, color }) {
  return (
    <Card variant="outlined" sx={{ height: '100%' }}>
      <Box sx={{ p: 2 }}>
        <Typography variant="caption" color="text.secondary" sx={{ textTransform: 'uppercase', letterSpacing: 0.6 }}>
          {label}
        </Typography>
        <Typography variant="h4" sx={{ mt: 0.5, color: color || 'text.primary', wordBreak: 'break-word' }}>
          {value}
        </Typography>
        {sub && (
          <Typography variant="caption" color="text.secondary" sx={{ display: 'block', mt: 0.5 }}>
            {sub}
          </Typography>
        )}
      </Box>
    </Card>
  );
}

export default function Home() {
  const { user } = useAuth();
  const theme = useTheme();
  const [stats, setStats] = useState(null);
  const [chart, setChart] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const loadStats = useCallback(async () => {
    setLoading(true);
    try {
      const data = await signalApi.memberStats({});
      setStats(data?.stats || null);
      setChart(data?.chart || null);
      setError('');
    } catch (err) {
      setError(err.message || 'Gagal memuat statistik signal');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    loadStats();
  }, [loadStats]);

  const wins = Number(stats?.wins || 0);
  const losses = Number(stats?.losses || 0);
  const totalResult = wins + losses;
  const winRate = totalResult > 0 ? `${((wins / totalResult) * 100).toLocaleString('id-ID', { maximumFractionDigits: 1 })}%` : '-';
  const currentWin = Number(stats?.current_win_streak || 0);
  const currentLoss = Number(stats?.current_loss_streak || 0);
  const maxWin = Number(stats?.max_win_streak || 0);
  const maxLoss = Number(stats?.max_loss_streak || 0);

  const chartMonths = chart?.months || [];
  const categories = chartMonths.map((m) => m.month);
  const textColor = theme.palette.text.secondary;
  const gridColor = theme.palette.divider;
  const winSeries = [
    { name: 'Profit (Win)', data: chartMonths.map((m) => Number(m.wins || 0)) },
    { name: 'Lose', data: chartMonths.map((m) => Number(m.losses || 0)) }
  ];
  const pipsValues = chartMonths.map((m) => Number(m.pips || 0));
  const cumulativeValues = chartMonths.map((m, i) => {
    if (m.cumulative_pips !== undefined && m.cumulative_pips !== null) return Number(m.cumulative_pips);
    return pipsValues.slice(0, i + 1).reduce((acc, v) => acc + v, 0);
  });
  const profitSeries = [{ name: 'Akumulasi Profit (pips)', data: cumulativeValues }];
  const baseChartOptions = {
    chart: {
      type: 'bar',
      toolbar: { show: false },
      fontFamily: 'inherit',
      background: 'transparent',
      animations: { enabled: false }
    },
    dataLabels: { enabled: false },
    grid: { borderColor: gridColor, strokeDashArray: 4 },
    tooltip: { theme: theme.palette.mode }
  };
  const winChartOptions = {
    ...baseChartOptions,
    colors: ['#2e7d32', '#d32f2f'],
    plotOptions: { bar: { columnWidth: '50%', borderRadius: 3 } },
    xaxis: {
      categories,
      labels: { style: { colors: textColor, fontSize: '11px' } },
      axisBorder: { show: false },
      axisTicks: { show: false }
    },
    yaxis: {
      min: 0,
      forceNiceScale: true,
      labels: { style: { colors: textColor } }
    },
    legend: {
      position: 'top',
      horizontalAlign: 'right',
      labels: { colors: theme.palette.text.primary }
    }
  };
  const profitChartOptions = {
    ...baseChartOptions,
    chart: { ...baseChartOptions.chart, type: 'line' },
    colors: [theme.palette.primary.main],
    stroke: { width: 3, curve: 'smooth' },
    markers: { size: 4, hover: { size: 6 } },
    xaxis: {
      categories,
      labels: { style: { colors: textColor, fontSize: '11px' } },
      axisBorder: { show: false },
      axisTicks: { show: false }
    },
    yaxis: {
      labels: {
        style: { colors: textColor },
        formatter: (v) => `${Number(v) > 0 ? '+' : ''}${Number(v).toLocaleString('id-ID', { maximumFractionDigits: 2 })}`
      }
    },
    annotations: {
      yaxis: [
        {
          y: 0,
          borderColor: gridColor,
          strokeDashArray: 4,
          label: { text: '0', style: { color: textColor, background: 'transparent' } }
        }
      ]
    },
    tooltip: {
      theme: theme.palette.mode,
      y: { formatter: (v) => `${fmtPips(v)} pips` }
    },
    legend: { show: false }
  };

  return (
    <Grid container spacing={2}>
      <Grid size={{ xs: 12 }}>
        <MainCard title="Dashboard">
          <Stack spacing={1}>
            <Typography variant="h4">Halo, {user?.email}</Typography>
            <Typography variant="body2" color="text.secondary">
              Anda login sebagai <strong>{user?.role}</strong>.
            </Typography>
          </Stack>
        </MainCard>
      </Grid>

      <Grid size={{ xs: 12 }}>
        <MainCard
          title="Kualitas Signal"
          secondary={
            <Button size="small" variant="outlined" startIcon={<RefreshOutlinedIcon />} onClick={loadStats} disabled={loading}>
              Refresh
            </Button>
          }
        >
          <Stack spacing={2}>
            {error && <Alert severity="error">{error}</Alert>}
            {loading && !stats && (
              <Box sx={{ display: 'flex', justifyContent: 'center', py: 3 }}>
                <CircularProgress size={28} />
              </Box>
            )}
            {!loading && !error && !stats && (
              <Typography variant="body2" color="text.secondary">
                Belum ada data signal selesai.
              </Typography>
            )}
            {stats && (
              <>
                <Alert severity={Number(stats.total_pips) >= 0 ? 'success' : 'error'}>
                  Pips bulan ini ({stats.month}): <strong>{fmtPips(stats.total_pips)} pips</strong> · {wins}W / {losses}L dari{' '}
                  {Number(stats.closed_signals || 0)} signal closed
                </Alert>
                <Grid container spacing={1.5}>
                  <Grid size={{ xs: 6, sm: 4, md: 2.4 }}>
                    <StatTile
                      label="Pips Bulan Ini"
                      value={`${fmtPips(stats.total_pips)} pips`}
                      sub={stats.month}
                      color={Number(stats.total_pips) >= 0 ? 'success.main' : 'error.main'}
                    />
                  </Grid>
                  <Grid size={{ xs: 6, sm: 4, md: 2.4 }}>
                    <StatTile label="Win Rate" value={winRate} sub={`${wins}W / ${losses}L bulan ini`} />
                  </Grid>
                  <Grid size={{ xs: 6, sm: 4, md: 2.4 }}>
                    <StatTile label="Cons Profit" value={`${currentWin}x`} sub={`All-time ${maxWin}x`} color="success.main" />
                  </Grid>
                  <Grid size={{ xs: 6, sm: 4, md: 2.4 }}>
                    <StatTile
                      label="Cons Lose"
                      value={`${currentLoss}x`}
                      sub={`All-time ${maxLoss}x`}
                      color={currentLoss > 0 ? 'error.main' : 'text.primary'}
                    />
                  </Grid>
                  <Grid size={{ xs: 6, sm: 4, md: 2.4 }}>
                    <StatTile label="Signal Closed" value={Number(stats.closed_signals || 0)} sub={`Bulan ${stats.month}`} />
                  </Grid>
                </Grid>
                <Typography variant="caption" color="text.secondary">
                  Cons Profit / Cons Lose adalah jumlah hasil signal closed yang sama secara beruntun dan reset saat hasil
                  berlawanan muncul. Angka All-time adalah rekor streak terpanjang sepanjang waktu.
                </Typography>
              </>
            )}
          </Stack>
        </MainCard>
      </Grid>

      <Grid size={{ xs: 12 }}>
        <MainCard title="Grafik Profit & Lose Semua Signal">
          <Stack spacing={2}>
            <Typography variant="body2" color="text.secondary">
              Grafik dihitung dari seluruh signal closed (TP/SL), bukan dari posisi MT5 akun yang diikuti member.
            </Typography>
            {!chart || chartMonths.length === 0 ? (
              <Typography variant="body2" color="text.secondary">
                Belum ada signal closed untuk ditampilkan di grafik.
              </Typography>
            ) : (
              <>
                <Stack direction="row" spacing={1} useFlexGap flexWrap="wrap" alignItems="center">
                  <Typography variant="body2">
                    Total all-time: <strong>{Number(chart.total_wins || 0)} Win</strong> /{' '}
                    <strong>{Number(chart.total_losses || 0)} Lose</strong> ·{' '}
                    <strong>{fmtPips(chart.total_pips)} pips</strong>
                  </Typography>
                </Stack>
                <Grid container spacing={2}>
                  <Grid size={{ xs: 12, lg: 6 }}>
                    <Typography variant="subtitle2" sx={{ mb: 0.5 }}>
                      Jumlah Signal Profit vs Lose per Bulan
                    </Typography>
                    <Chart options={winChartOptions} series={winSeries} type="bar" height={300} />
                  </Grid>
                  <Grid size={{ xs: 12, lg: 6 }}>
                    <Typography variant="subtitle2" sx={{ mb: 0.5 }}>
                      Perkembangan Profit (Akumulasi Pips)
                    </Typography>
                    <Chart options={profitChartOptions} series={profitSeries} type="line" height={300} />
                  </Grid>
                </Grid>
              </>
            )}
          </Stack>
        </MainCard>
      </Grid>

      <Grid size={{ xs: 12, md: 6 }}>
        <MainCard title="Akun">
          <Stack spacing={2}>
            <Typography variant="body2">Kelola profil dan lihat status akun Anda.</Typography>
            <Button component={Link} to="/account/profile" variant="outlined" sx={{ alignSelf: 'flex-start' }}>
              Buka Profil
            </Button>
          </Stack>
        </MainCard>
      </Grid>

      <Grid size={{ xs: 12, md: 6 }}>
        <MainCard title="Telegram">
          <Stack spacing={2}>
            <Typography variant="body2">
              {user?.telegram_user_id ? 'Telegram sudah terhubung.' : 'Hubungkan Telegram untuk login cepat dan notifikasi.'}
            </Typography>
            <Button component={Link} to="/account/telegram" variant="outlined" sx={{ alignSelf: 'flex-start' }}>
              Atur Telegram
            </Button>
          </Stack>
        </MainCard>
      </Grid>
    </Grid>
  );
}
