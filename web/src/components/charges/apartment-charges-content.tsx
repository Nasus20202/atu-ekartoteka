import { Building2 } from 'lucide-react';

import { ChargesDisplay } from '@/components/charges/charges-display';
import { REVEAL_CLASS } from '@/components/layout/reveal';
import { CardListSkeleton } from '@/components/skeletons/card-list-skeleton';
import { Card, CardContent } from '@/components/ui/card';
import { formatApartmentLabel } from '@/lib/shared/utils/apartment-label';
import {
  type ApartmentWithCharges,
  getSortedPeriods,
  groupChargesByPeriod,
  toActivePeriod,
} from '@/pages/dashboard/charges/charges-by-period';
import {
  isApiForbidden,
  isApiNotFoundError,
  throwNotFound,
  useApiData,
} from '@/pages/dashboard/use-api-data';
import { Navigate } from '@/platform/router';
import { useParams, useSearchParams } from '@/platform/router/hooks';

const DASHBOARD_PATH = '/dashboard';

export function ApartmentChargesContent() {
  const { apartmentId } = useParams<{ apartmentId: string }>();
  const month = useSearchParams().get('month') ?? undefined;
  const {
    data: apartment,
    error,
    isLoading,
  } = useApiData<ApartmentWithCharges>(
    `/api/charges/apartments/${apartmentId}`
  );

  if (isLoading) return <CardListSkeleton cards={1} />;
  if (error) {
    if (isApiForbidden(error)) {
      return <Navigate to={DASHBOARD_PATH} replace />;
    }
    if (isApiNotFoundError(error)) throwNotFound();
    throw error;
  }
  if (!apartment) return <CardListSkeleton cards={1} />;

  const chargesByPeriod = groupChargesByPeriod(apartment.charges);
  const periods = getSortedPeriods(chargesByPeriod);

  return (
    <div key={month} className={REVEAL_CLASS}>
      {periods.length === 0 ? (
        <Card>
          <CardContent className="flex min-h-50 items-center justify-center">
            <div className="text-center">
              <Building2 className="mx-auto mb-4 h-12 w-12 text-muted-foreground" />
              <p className="text-lg font-medium">Brak naliczeń</p>
              <p className="text-sm text-muted-foreground">
                Nie znaleziono żadnych naliczeń dla tego mieszkania.
              </p>
            </div>
          </CardContent>
        </Card>
      ) : (
        <ChargesDisplay
          periods={periods}
          chargesByPeriod={chargesByPeriod}
          activeMonth={toActivePeriod(month)}
          apartmentLabel={formatApartmentLabel(apartment)}
          hoaName={apartment.homeownersAssociation?.name ?? ''}
        />
      )}
    </div>
  );
}
