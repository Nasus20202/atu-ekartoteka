// Generated from internal/platform/webshell/routes.json by scripts/generate-route-types.mjs. Do not edit.

const ROUTE_GUARDS = [
  'admin',
  'approvedTenant',
  'public',
  'root',
  'user',
] as const;

const ROUTE_PATTERNS = [
  '/',
  '/login',
  '/register',
  '/forgot-password',
  '/reset-password',
  '/verify-email',
  '/change-password',
  '/privacy',
  '/dashboard',
  '/dashboard/profile',
  '/dashboard/charges',
  '/dashboard/charges/:apartmentId',
  '/dashboard/payments',
  '/dashboard/payments/:apartmentId/:year',
  '/dashboard/settlements',
  '/dashboard/settlements/:apartmentId',
  '/dashboard/votings',
  '/dashboard/votings/confirm/:token',
  '/dashboard/votings/:votingId',
  '/admin',
  '/admin/apartments',
  '/admin/apartments/:hoaId',
  '/admin/apartments/:hoaId/:apartmentId',
  '/admin/import',
  '/admin/settings',
  '/admin/users',
  '/admin/users/management',
  '/admin/votings',
  '/admin/votings/new',
  '/admin/votings/:votingId',
  '/admin/votings/:votingId/edit',
] as const;

export type RouteGuardName = (typeof ROUTE_GUARDS)[number];
export type RoutePattern = (typeof ROUTE_PATTERNS)[number];
