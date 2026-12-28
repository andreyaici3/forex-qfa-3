import { IconUser, IconWallet, IconChartCandle, IconHistory, IconReceipt, IconBook } from '@tabler/icons-react';

const icons = {
  IconUser,
  IconWallet,
  IconChartCandle,
  IconHistory,
  IconReceipt,
  IconBook
};

const account = {
  id: 'account',
  title: 'Akun',
  type: 'group',
  children: [
    {
      id: 'profile',
      title: 'Profil',
      type: 'item',
      url: '/account/profile',
      icon: icons.IconUser,
      breadcrumbs: false
    },
    {
      id: 'mt5-accounts',
      title: 'Akun MT5',
      type: 'item',
      url: '/account/mt5',
      icon: icons.IconWallet,
      breadcrumbs: false
    },
    {
      id: 'member-signals',
      title: 'Signal Live',
      type: 'item',
      url: '/account/signals',
      icon: icons.IconChartCandle,
      breadcrumbs: false
    },
    {
      id: 'member-positions',
      title: 'Riwayat Posisi',
      type: 'item',
      url: '/account/positions',
      icon: icons.IconHistory,
      breadcrumbs: false
    },
    {
      id: 'panduan',
      title: 'Panduan',
      type: 'item',
      url: '/panduan',
      icon: icons.IconBook,
      breadcrumbs: false
    },
    {
      id: 'member-billing',
      title: 'Langganan & Billing',
      type: 'item',
      url: '/account/billing',
      icon: icons.IconReceipt,
      breadcrumbs: false
    }
  ]
};

export default account;
