import {
  IconShieldCheck,
  IconChartCandle,
  IconBrandTelegram,
  IconReceipt,
  IconPlugConnected,
  IconFileSearch,
  IconActivityHeartbeat
} from '@tabler/icons-react';

const admin = {
  id: 'admin',
  title: 'Admin',
  type: 'group',
  roles: ['admin'],
  children: [
    {
      id: 'admin-mt5-accounts',
      title: 'Akun MT5',
      type: 'item',
      url: '/admin/mt5-accounts',
      icon: IconShieldCheck,
      breadcrumbs: false
    },
    {
      id: 'admin-signals',
      title: 'Signal',
      type: 'item',
      url: '/admin/signals',
      icon: IconChartCandle,
      breadcrumbs: false
    },
    {
      id: 'admin-payments',
      title: 'Pembayaran',
      type: 'item',
      url: '/admin/payments',
      icon: IconReceipt,
      breadcrumbs: false
    },
    {
      id: 'admin-bridge',
      title: 'Bridge',
      type: 'item',
      url: '/admin/bridge',
      icon: IconPlugConnected,
      breadcrumbs: false
    },
    {
      id: 'admin-telegram',
      title: 'Telegram',
      type: 'item',
      url: '/admin/telegram',
      icon: IconBrandTelegram,
      breadcrumbs: false
    },
    {
      id: 'admin-audit',
      title: 'Audit Log',
      type: 'item',
      url: '/admin/audit',
      icon: IconFileSearch,
      breadcrumbs: false
    },
    {
      id: 'admin-runtime',
      title: 'Runtime',
      type: 'item',
      url: '/admin/runtime',
      icon: IconActivityHeartbeat,
      breadcrumbs: false
    }
  ]
};

export default admin;
