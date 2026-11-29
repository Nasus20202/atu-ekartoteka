import type { UserFilter } from '@/components/users/user-filters';
import type { ApartmentSummaryDto } from '@/lib/apartments/dto/apartment-dto';
import type { SortState, UserSortKey } from '@/lib/shared/utils/sort';
import type { UserDto } from '@/lib/users/dto/user-dto';

export function buildUsersQuery(
  filter: UserFilter,
  page: number,
  search: string,
  sort: SortState<UserSortKey> | null = null
): string {
  const params = new URLSearchParams();

  if (filter === 'ADMINS') {
    params.append('role', 'ADMIN');
  } else if (filter !== 'ALL') {
    params.append('status', filter);
  }

  params.append('page', String(page));

  if (search) {
    params.append('search', search);
  }

  if (sort) {
    params.append('sort', sort.key);
    params.append('order', sort.direction);
  }

  return params.toString();
}

export function isApartmentMatchingUser(
  apartment: ApartmentSummaryDto,
  user: UserDto | null
): boolean {
  if (!user) {
    return false;
  }

  const userName = user.name?.toLowerCase() || '';
  const userEmail = user.email?.toLowerCase() || '';
  const apartmentOwner = apartment.owner?.toLowerCase() || '';
  const apartmentEmail = apartment.email?.toLowerCase() || '';

  return (
    (userName !== '' &&
      apartmentOwner !== '' &&
      apartmentOwner.includes(userName)) ||
    (userName !== '' &&
      apartmentOwner !== '' &&
      userName.includes(apartmentOwner)) ||
    (userEmail !== '' && apartmentEmail !== '' && userEmail === apartmentEmail)
  );
}

/** Keeps the database order, moving selected, then user-matching apartments to the top. */
export function pinSelectedAndMatching(
  apartments: ApartmentSummaryDto[],
  selectedApartmentIds: string[],
  selectedUser: UserDto | null
): ApartmentSummaryDto[] {
  const selected = new Set(selectedApartmentIds);
  const rank = (apartment: ApartmentSummaryDto) =>
    selected.has(apartment.id)
      ? 0
      : isApartmentMatchingUser(apartment, selectedUser)
        ? 1
        : 2;

  return [0, 1, 2].flatMap((group) =>
    apartments.filter((apartment) => rank(apartment) === group)
  );
}

export const NO_PENDING_ACCOUNTS = 'Brak kont oczekujących na zatwierdzenie';

/** The header line always shows, so the page does not shift when the count drops to zero. */
export function getPendingDescription(pendingCount: number): string {
  if (pendingCount <= 0) {
    return NO_PENDING_ACCOUNTS;
  }

  if (pendingCount === 1) {
    return '1 konto oczekuje na zatwierdzenie';
  }

  if (pendingCount < 5) {
    return `${pendingCount} konta oczekują na zatwierdzenie`;
  }

  return `${pendingCount} kont oczekuje na zatwierdzenie`;
}
