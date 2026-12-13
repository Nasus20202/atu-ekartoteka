import type { ApartmentSummaryDto } from '@/lib/apartments/dto/apartment-dto';
import type { AccountStatus, UserRole } from '@/lib/auth/types/account';

/** A user as the server sends it (`users.Dto`); dates are ISO strings. */
export interface UserDto {
  id: string;
  email: string;
  name: string | null;
  role: UserRole;
  status: AccountStatus;
  emailVerified: boolean;
  mustChangePassword: boolean;
  createdAt: string;
  updatedAt: string;
  apartments?: ApartmentSummaryDto[];
}
