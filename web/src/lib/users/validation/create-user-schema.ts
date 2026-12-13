import { z } from 'zod';

import { CREDENTIALS_REQUIRED_MESSAGE } from '@/lib/auth/rules/credential-validation';
import { AccountStatus, UserRole } from '@/lib/auth/types/account';

export const createUserSchema = z.object({
  email: z.string().min(1, CREDENTIALS_REQUIRED_MESSAGE),
  password: z.string().min(1, CREDENTIALS_REQUIRED_MESSAGE),
  name: z.string(),
  role: z.enum(UserRole),
  status: z.enum(AccountStatus),
});
