import { ListChecks } from 'lucide-react';

import { REVEAL_CLASS } from '@/components/layout/reveal';
import { CardListSkeleton } from '@/components/skeletons/card-list-skeleton';
import { Card, CardContent } from '@/components/ui/card';
import { TenantVotingCard } from '@/components/votings/tenant-voting-card';
import type { TenantVotingDto } from '@/lib/voting/dto/tenant-voting-dto';
import { VotingStatus } from '@/lib/voting/types/voting';
import { isApiForbidden, useApiData } from '@/pages/dashboard/use-api-data';
import { Navigate } from '@/platform/router';

const VOTINGS_PATH = '/api/votings';
const DASHBOARD_PATH = '/dashboard';

const SECTIONS = [
  { status: VotingStatus.ACTIVE, title: 'Aktywne głosowania' },
  { status: VotingStatus.CLOSED, title: 'Zakończone głosowania' },
] as const;

export function TenantVotingsList() {
  const { data, error, isLoading } =
    useApiData<TenantVotingDto[]>(VOTINGS_PATH);

  if (error) {
    if (isApiForbidden(error)) {
      return <Navigate to={DASHBOARD_PATH} replace />;
    }
    throw error;
  }
  if (isLoading || !data) return <CardListSkeleton cards={2} rows={2} />;

  const sections = SECTIONS.map(({ status, title }) => ({
    title,
    votings: data.filter((voting) => voting.status === status),
  }));

  if (sections.every((section) => section.votings.length === 0)) {
    return (
      <Card className={REVEAL_CLASS}>
        <CardContent className="flex flex-col items-center justify-center py-12">
          <ListChecks className="mb-4 h-12 w-12 text-muted-foreground" />
          <p className="text-lg font-medium">Brak głosowań</p>
          <p className="text-sm text-muted-foreground">
            Gdy administrator uruchomi głosowanie w Twojej wspólnocie, zobaczysz
            je tutaj.
          </p>
        </CardContent>
      </Card>
    );
  }

  return (
    <div className={`space-y-8 ${REVEAL_CLASS}`}>
      {sections.map(
        ({ title, votings }) =>
          votings.length > 0 && (
            <section key={title} className="space-y-3">
              <h2 className="text-xl font-semibold">{title}</h2>
              <div className="grid gap-4 md:grid-cols-2">
                {votings.map((voting) => (
                  <TenantVotingCard key={voting.id} voting={voting} />
                ))}
              </div>
            </section>
          )
      )}
    </div>
  );
}
