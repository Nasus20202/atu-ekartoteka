import { REVEAL_CLASS } from '@/components/layout/reveal';
import { PaymentSummarySkeleton } from '@/components/payments/payment-summary-skeleton';
import { usePaymentDetails } from '@/components/payments/use-payment-details';
import { DownloadPaymentPdfButton } from '@/components/pdf/download-payment-pdf-button';
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card';
import { formatCurrency, formatDate } from '@/lib/shared/utils';
import { formatApartmentLabel } from '@/lib/shared/utils/apartment-label';
import {
  getBalanceStatusClass,
  getSignedBalanceClass,
} from '@/lib/shared/utils/balance-class';
import { getPaymentSummary } from '@/pages/dashboard/payments/[apartmentId]/[year]/payment-summary';
import { isApiForbidden } from '@/pages/dashboard/use-api-data';
import { Navigate } from '@/platform/router';

const DASHBOARD_PATH = '/dashboard';

export function PaymentSummarySection() {
  const { data, error, isLoading } = usePaymentDetails();

  if (isLoading) return <PaymentSummarySkeleton />;
  if (error && isApiForbidden(error)) {
    return <Navigate to={DASHBOARD_PATH} replace />;
  }
  if (!data) return <PaymentSummarySkeleton />;

  const { apartment, payment } = data;
  const { totalPayments, totalCharges, openingBalance, closingBalance } =
    getPaymentSummary(payment);

  return (
    <Card className={REVEAL_CLASS}>
      <CardHeader>
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div>
            <CardTitle>Podsumowanie roku {payment.year}</CardTitle>
            <CardDescription>
              Okres: {formatDate(new Date(payment.dateFrom))} -{' '}
              {formatDate(new Date(payment.dateTo))}
            </CardDescription>
          </div>
          <div className="shrink-0">
            <DownloadPaymentPdfButton
              apartmentLabel={formatApartmentLabel(apartment)}
              hoaName={apartment.homeownersAssociation?.name ?? ''}
              payment={payment}
            />
          </div>
        </div>
      </CardHeader>
      <CardContent>
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <div className="rounded-lg bg-muted p-4">
            <div className="text-sm text-muted-foreground">
              Saldo początkowe
            </div>
            <div
              className={`text-2xl font-bold ${getSignedBalanceClass(openingBalance)}`}
            >
              {formatCurrency(openingBalance)}
            </div>
          </div>
          <div className="rounded-lg bg-muted p-4">
            <div className="text-sm text-muted-foreground">Naliczenia</div>
            <div className="text-2xl font-bold">
              {formatCurrency(totalCharges)}
            </div>
          </div>
          <div className="rounded-lg bg-muted p-4">
            <div className="text-sm text-muted-foreground">Suma wpłat</div>
            <div className="text-2xl font-bold">
              {formatCurrency(totalPayments)}
            </div>
          </div>
          <div className="rounded-lg bg-muted p-4">
            <div className="text-sm text-muted-foreground">Saldo końcowe</div>
            <div
              className={`text-2xl font-bold ${getBalanceStatusClass(closingBalance)}`}
            >
              {formatCurrency(closingBalance)}
            </div>
          </div>
        </div>
      </CardContent>
    </Card>
  );
}
