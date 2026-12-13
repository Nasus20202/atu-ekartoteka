import { REVEAL_CLASS } from '@/components/layout/reveal';
import { PaymentYearRow } from '@/components/payments/payment-year-row';
import { CardListSkeleton } from '@/components/skeletons/card-list-skeleton';
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card';
import { formatApartmentLabel } from '@/lib/shared/utils/apartment-label';
import {
  type ApartmentWithPayments,
  toPaymentYearEntries,
} from '@/pages/dashboard/payments/payment-year-entries';
import { isApiForbidden, useApiData } from '@/pages/dashboard/use-api-data';
import { Navigate } from '@/platform/router';

const OVERVIEW_PATH = '/api/payments/overview';
const DASHBOARD_PATH = '/dashboard';

interface PaymentsOverviewResponse {
  apartments: ApartmentWithPayments[];
}

export function PaymentsOverview() {
  const { data, error, isLoading } =
    useApiData<PaymentsOverviewResponse>(OVERVIEW_PATH);

  if (isLoading) return <CardListSkeleton />;
  if (error) {
    if (isApiForbidden(error)) {
      return <Navigate to={DASHBOARD_PATH} replace />;
    }
    throw error;
  }
  if (!data) return <CardListSkeleton />;

  return (
    <div className={`space-y-6 ${REVEAL_CLASS}`}>
      {data.apartments.map((apartment) => {
        const entries = toPaymentYearEntries(apartment);
        return (
          <Card key={apartment.id}>
            <CardHeader>
              <CardTitle>{formatApartmentLabel(apartment)}</CardTitle>
              <CardDescription>
                {apartment.postalCode ?? ''} {apartment.city ?? ''}
              </CardDescription>
            </CardHeader>
            <CardContent>
              {apartment.payments.length === 0 ? (
                <p className="text-muted-foreground">Brak danych o wpłatach</p>
              ) : (
                <div className="space-y-2">
                  {entries.map((entry) => (
                    <PaymentYearRow
                      key={entry.payment.id}
                      apartmentId={entry.apartmentId}
                      apartmentLabel={entry.apartmentLabel}
                      hoaName={entry.hoaName}
                      payment={entry.payment}
                      dateFromLabel={entry.dateFromLabel}
                      dateToLabel={entry.dateToLabel}
                    />
                  ))}
                </div>
              )}
            </CardContent>
          </Card>
        );
      })}
    </div>
  );
}
