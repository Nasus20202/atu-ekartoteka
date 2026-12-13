import { notFound } from '@tanstack/react-router';

import { validateSettlementSearch } from '@/components/settlements/settlement-search-params';
import AuthGroupLayout from '@/pages/(auth)/layout';
import AdminApartmentNotFound from '@/pages/admin/apartments/[hoaId]/[apartmentId]/not-found';
import AdminHoaNotFound from '@/pages/admin/apartments/[hoaId]/not-found';
import AdminLayout from '@/pages/admin/layout';
import ChargesError from '@/pages/dashboard/charges/[apartmentId]/error';
import ChargesNotFound from '@/pages/dashboard/charges/[apartmentId]/not-found';
import DashboardLayout from '@/pages/dashboard/layout';
import PaymentsNotFound from '@/pages/dashboard/payments/[apartmentId]/[year]/not-found';
import SettlementsNotFound from '@/pages/dashboard/settlements/not-found';
import { warmDashboard } from '@/pages/dashboard/warm-dashboard';
import ErrorPage from '@/pages/error';
import NotFound from '@/pages/not-found';
import PrivacyLayout from '@/pages/privacy/layout';
import type { Segment } from '@/platform/router/segment';

function UnknownPage(): never {
  throw notFound();
}

const AUTH: Segment = {
  id: 'auth',
  Layout: AuthGroupLayout,
  children: [
    { path: 'login', page: () => import('@/pages/(auth)/login/page') },
    { path: 'register', page: () => import('@/pages/(auth)/register/page') },
    {
      path: 'forgot-password',
      page: () => import('@/pages/(auth)/forgot-password/page'),
    },
    {
      path: 'reset-password',
      page: () => import('@/pages/(auth)/reset-password/page'),
    },
    {
      path: 'verify-email',
      page: () => import('@/pages/(auth)/verify-email/page'),
    },
    {
      path: 'change-password',
      page: () => import('@/pages/(auth)/change-password/page'),
    },
  ],
};

const DASHBOARD: Segment = {
  path: 'dashboard',
  Layout: DashboardLayout,
  page: () => import('@/pages/dashboard/page'),
  loader: warmDashboard,
  children: [
    { path: 'profile', page: () => import('@/pages/dashboard/profile/page') },
    {
      path: 'charges',
      page: () => import('@/pages/dashboard/charges/page'),
      children: [
        {
          path: ':apartmentId',
          NotFound: ChargesNotFound,
          ErrorPage: ChargesError,
          page: () => import('@/pages/dashboard/charges/[apartmentId]/page'),
        },
      ],
    },
    {
      path: 'payments',
      page: () => import('@/pages/dashboard/payments/page'),
      children: [
        {
          path: ':apartmentId/:year',
          NotFound: PaymentsNotFound,
          page: () =>
            import('@/pages/dashboard/payments/[apartmentId]/[year]/page'),
        },
      ],
    },
    {
      path: 'settlements',
      NotFound: SettlementsNotFound,
      page: () => import('@/pages/dashboard/settlements/page'),
      validateSearch: validateSettlementSearch,
      children: [
        {
          path: ':apartmentId',
          page: () =>
            import('@/pages/dashboard/settlements/[apartmentId]/page'),
        },
      ],
    },
    {
      path: 'votings',
      page: () => import('@/pages/dashboard/votings/page'),
      children: [
        {
          path: 'confirm/:token',
          page: () => import('@/pages/dashboard/votings/confirm/[token]/page'),
        },
        {
          path: ':votingId',
          page: () => import('@/pages/dashboard/votings/[votingId]/page'),
        },
      ],
    },
  ],
};

const ADMIN: Segment = {
  path: 'admin',
  Layout: AdminLayout,
  page: () => import('@/pages/admin/page'),
  children: [
    {
      path: 'apartments',
      page: () => import('@/pages/admin/apartments/page'),
      children: [
        {
          path: ':hoaId',
          NotFound: AdminHoaNotFound,
          page: () => import('@/pages/admin/apartments/[hoaId]/page'),
          children: [
            {
              path: ':apartmentId',
              NotFound: AdminApartmentNotFound,
              validateSearch: validateSettlementSearch,
              page: () =>
                import('@/pages/admin/apartments/[hoaId]/[apartmentId]/page'),
            },
          ],
        },
      ],
    },
    { path: 'import', page: () => import('@/pages/admin/import/page') },
    { path: 'settings', page: () => import('@/pages/admin/settings/page') },
    {
      path: 'users',
      page: () => import('@/pages/admin/users/page'),
      children: [
        {
          path: 'management',
          page: () => import('@/pages/admin/users/management/page'),
        },
      ],
    },
    {
      path: 'votings',
      page: () => import('@/pages/admin/votings/page'),
      children: [
        { path: 'new', page: () => import('@/pages/admin/votings/new/page') },
        {
          path: ':votingId',
          page: () => import('@/pages/admin/votings/[votingId]/page'),
          children: [
            {
              path: 'edit',
              page: () => import('@/pages/admin/votings/[votingId]/edit/page'),
            },
          ],
        },
      ],
    },
  ],
};

/** The pages of the application: one segment per folder of the old `src/app`. */
export const APP_PAGES: Segment = {
  id: 'pages',
  page: () => import('@/pages/page'),
  children: [
    AUTH,
    {
      path: 'privacy',
      Layout: PrivacyLayout,
      page: () => import('@/pages/privacy/page'),
    },
    DASHBOARD,
    ADMIN,
  ],
};

/** The route tree below the root layout: its boundaries, the pages, then the 404 of any other address. */
export const APP_TREE: Segment = {
  id: 'app',
  NotFound,
  ErrorPage,
  children: [
    APP_PAGES,
    { path: '*', page: async () => ({ default: UnknownPage }) },
  ],
};
