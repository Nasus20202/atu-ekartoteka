import { AlertCircle } from 'lucide-react';

import { Card, CardContent } from '@/components/ui/card';
import type { UserFilter } from '@/components/users/user-filters';
import { NO_PENDING_ACCOUNTS } from '@/components/users/utils';
import { AccountStatus } from '@/lib/auth/types/account';

function getEmptyMessage(search: string, filter: UserFilter): string {
  if (search) return 'Nie znaleziono użytkowników pasujących do wyszukiwania';
  if (filter === AccountStatus.PENDING) return NO_PENDING_ACCOUNTS;
  return 'Nie znaleziono użytkowników';
}

export function UsersEmptyState({
  search,
  filter,
}: {
  search: string;
  filter: UserFilter;
}) {
  return (
    <Card>
      <CardContent className="flex flex-col items-center justify-center py-12">
        <AlertCircle className="mb-4 h-12 w-12 text-muted-foreground" />
        <p className="text-lg font-medium">Brak użytkowników</p>
        <p className="text-sm text-muted-foreground">
          {getEmptyMessage(search, filter)}
        </p>
      </CardContent>
    </Card>
  );
}
