import { describe, expect, it } from 'vitest';

import { createMockPayment } from '@/__tests__/fixtures';
import {
  type ApartmentWithPayments,
  toPaymentYearEntries,
} from '@/pages/dashboard/payments/payment-year-entries';

describe('toPaymentYearEntries', () => {
  it('labels every payment year of the apartment', () => {
    const apartment = {
      id: 'apt-1',
      number: '10',
      address: 'Testowa',
      building: '1',
      owner: null,
      postalCode: null,
      city: null,
      shareRatio: null,
      homeownersAssociation: { id: 'hoa-1', name: 'Wspólnota 1' },
      payments: [
        createMockPayment({ year: 2025 }),
        createMockPayment({ id: 'pay-2', year: 2024 }),
      ],
    } as ApartmentWithPayments;

    const entries = toPaymentYearEntries(apartment);

    expect(entries).toHaveLength(2);
    expect(entries[0]).toMatchObject({
      apartmentId: 'apt-1',
      apartmentLabel: 'Testowa 1/10',
      hoaName: 'Wspólnota 1',
    });
    expect(entries[0].payment.year).toBe(2025);
    expect(entries[0].dateFromLabel).not.toBe('');
  });
});
