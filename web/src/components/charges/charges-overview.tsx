import { FileText } from 'lucide-react';

import { MultiChargesDisplay } from '@/components/charges/multi-charges-display';
import { REVEAL_CLASS } from '@/components/layout/reveal';
import { CardListSkeleton } from '@/components/skeletons/card-list-skeleton';
import { Card, CardContent } from '@/components/ui/card';
import {
  type ApartmentWithCharges,
  getSortedPeriods,
  groupApartmentChargesByPeriod,
  toActivePeriod,
} from '@/pages/dashboard/charges/charges-by-period';
import { isApiForbidden, useApiData } from '@/pages/dashboard/use-api-data';
import { Navigate } from '@/platform/router';
import { useSearchParams } from '@/platform/router/hooks';

const OVERVIEW_PATH = '/api/charges/overview';
const DASHBOARD_PATH = '/dashboard';

interface ChargesOverviewResponse {
  apartments: ApartmentWithCharges[];
}

export function ChargesOverview() {
  const month = useSearchParams().get('month') ?? undefined;
  const { data, error, isLoading } =
    useApiData<ChargesOverviewResponse>(OVERVIEW_PATH);

  if (isLoading) return <CardListSkeleton />;
  if (error) {
    if (isApiForbidden(error)) {
      return <Navigate to={DASHBOARD_PATH} replace />;
    }
    throw error;
  }
  if (!data) return <CardListSkeleton />;

  const chargesByPeriod = groupApartmentChargesByPeriod(data.apartments);
  const periods = getSortedPeriods(chargesByPeriod);

  return (
    <div key={month} className={REVEAL_CLASS}>
      {periods.length === 0 ? (
        <Card>
          <CardContent className="flex min-h-50 items-center justify-center">
            <div className="text-center">
              <FileText className="mx-auto mb-4 h-12 w-12 text-muted-foreground" />
              <p className="text-lg font-medium">Brak naliczeń</p>
              <p className="text-sm text-muted-foreground">
                Nie znaleziono żadnych naliczeń dla Twoich mieszkań.
              </p>
            </div>
          </CardContent>
        </Card>
      ) : (
        <MultiChargesDisplay
          periods={periods}
          chargesByPeriod={chargesByPeriod}
          activeMonth={toActivePeriod(month)}
        />
      )}
    </div>
  );
}
