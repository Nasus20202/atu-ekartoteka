import { PdfDownloadButton } from '@/components/pdf/pdf-download-button';
import {
  PAYMENT_AMOUNT_ARRAY_KEYS,
  PAYMENT_AMOUNT_FIELD_KEYS,
  type PaymentPdfDto,
} from '@/lib/payments/dto/payment-dto';
import type { Payment } from '@/lib/payments/types/payment';
import { toDecimal } from '@/lib/shared/utils/decimal';
import { toLocalIsoDate } from '@/lib/shared/utils/local-date';

interface DownloadPaymentPdfButtonProps {
  apartmentLabel: string;
  hoaName: string;
  payment: PaymentPdfDto;
  compact?: boolean;
}

export function DownloadPaymentPdfButton({
  apartmentLabel,
  hoaName,
  payment,
  compact,
}: DownloadPaymentPdfButtonProps) {
  const createPdf = async () => {
    const { pdf } = await import('@react-pdf/renderer');
    const { PaymentPdfDocument } =
      await import('@/components/pdf/payment-pdf-document');

    const hydratedAmounts = Object.fromEntries(
      PAYMENT_AMOUNT_FIELD_KEYS.map((key) => [key, toDecimal(payment[key])])
    );
    const hydratedMonths = Object.fromEntries(
      PAYMENT_AMOUNT_ARRAY_KEYS.map((key) => [
        key,
        payment[key].map((value) => toDecimal(value)),
      ])
    );

    const hydratedPayment = {
      ...payment,
      ...hydratedAmounts,
      ...hydratedMonths,
      dateFrom: new Date(payment.dateFrom),
      dateTo: new Date(payment.dateTo),
      createdAt: new Date(payment.createdAt),
      updatedAt: new Date(payment.updatedAt),
    } as unknown as Payment;

    const blob = await pdf(
      <PaymentPdfDocument
        apartmentLabel={apartmentLabel}
        hoaName={hoaName}
        payment={hydratedPayment}
        generatedDate={toLocalIsoDate(new Date())}
      />
    ).toBlob();

    return { blob, fileName: `wplaty-${apartmentLabel}-${payment.year}.pdf` };
  };

  return (
    <PdfDownloadButton
      label={`Pobierz PDF wpłat: rok ${payment.year}`}
      compact={compact}
      createPdf={createPdf}
    />
  );
}
