import type { components } from '@/platform/api/schema';

type Me = components['schemas']['Me'];

// The account enums come from the OpenAPI schema, which the Go struct tags
// define. `satisfies` makes a constant that the schema lacks, or a missing one,
// a type error.
export type AuthMethod = Me['authMethod'];
export type UserRole = Me['role'];
export type AccountStatus = Me['status'];
export type TotpStatus = Me['totpStatus'];

export const AuthMethod = {
  CREDENTIALS: 'CREDENTIALS',
  GOOGLE: 'GOOGLE',
} as const satisfies Record<AuthMethod, AuthMethod>;

export const UserRole = {
  ADMIN: 'ADMIN',
  TENANT: 'TENANT',
} as const satisfies Record<UserRole, UserRole>;

export const AccountStatus = {
  PENDING: 'PENDING',
  APPROVED: 'APPROVED',
  REJECTED: 'REJECTED',
} as const satisfies Record<AccountStatus, AccountStatus>;

export const TotpStatus = {
  DISABLED: 'DISABLED',
  PENDING: 'PENDING',
  ENABLED: 'ENABLED',
} as const satisfies Record<TotpStatus, TotpStatus>;
