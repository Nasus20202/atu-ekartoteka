export const AuthMethod = {
  CREDENTIALS: 'CREDENTIALS',
  GOOGLE: 'GOOGLE',
} as const;

export type AuthMethod = (typeof AuthMethod)[keyof typeof AuthMethod];

export const UserRole = {
  ADMIN: 'ADMIN',
  TENANT: 'TENANT',
} as const;

export type UserRole = (typeof UserRole)[keyof typeof UserRole];

export const AccountStatus = {
  PENDING: 'PENDING',
  APPROVED: 'APPROVED',
  REJECTED: 'REJECTED',
} as const;

export type AccountStatus = (typeof AccountStatus)[keyof typeof AccountStatus];
