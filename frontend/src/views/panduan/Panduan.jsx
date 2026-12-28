import { Suspense, lazy, useState } from 'react';

import CircularProgress from '@mui/material/CircularProgress';
import Stack from '@mui/material/Stack';
import Tab from '@mui/material/Tab';
import Tabs from '@mui/material/Tabs';

import { useAuth } from 'contexts/AuthContext';
import PanduanMember from './PanduanMember';

const PanduanAdmin = lazy(() => import('./PanduanAdmin'));

export default function Panduan() {
  const { isAdmin } = useAuth();
  const [tab, setTab] = useState(0);

  if (!isAdmin) {
    return <PanduanMember />;
  }

  return (
    <Stack spacing={2}>
      <Tabs value={tab} onChange={(_, value) => setTab(value)} sx={{ borderBottom: 1, borderColor: 'divider' }}>
        <Tab label="Panduan Admin" />
        <Tab label="Panduan Member" />
      </Tabs>
      {tab === 0 ? (
        <Suspense fallback={<CircularProgress sx={{ alignSelf: 'center', mt: 3 }} />}>
          <PanduanAdmin />
        </Suspense>
      ) : (
        <PanduanMember />
      )}
    </Stack>
  );
}
