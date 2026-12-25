import type {
  AccountStatus,
  AuthMethod,
  TotpStatus,
  UserRole,
} from '@/lib/auth/types/account';

/** `GET /api/account/me`: the caller as the database sees them. */
export interface AccountMe {
  id: string;
  email: string;
  name: string | null;
  role: UserRole;
  status: AccountStatus;
  emailVerified: boolean;
  mustChangePassword: boolean;
  authMethod: AuthMethod;
  totpStatus: TotpStatus;
}
