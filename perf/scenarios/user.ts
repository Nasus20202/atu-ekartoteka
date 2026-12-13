import { sleep } from 'k6';

import { ensureLoggedIn } from '../lib/auth.ts';
import { THINK_TIME_SECONDS } from '../lib/config.ts';
import { getJson } from '../lib/requests.ts';
import {
  apartmentIdOfTenant,
  randomPaymentYear,
  tenantForVu,
} from '../lib/targets.ts';

// The SPA is a shell plus JSON reads: a tenant journey is the API calls the
// dashboard, charges, payments and settlements pages make, in page order.
export function userScenario() {
  const tenant = tenantForVu();
  ensureLoggedIn(tenant);
  const apartmentId = apartmentIdOfTenant(tenant.email);

  const reads: Array<[string, string]> = [
    ['/api/dashboard/context', 'dashboard context'],
    ['/api/dashboard/user', 'dashboard user'],
    ['/api/dashboard/charge-totals', 'dashboard charge totals'],
    ['/api/dashboard/monthly-charges', 'dashboard monthly charges'],
    ['/api/dashboard/votings', 'dashboard votings'],
    ['/api/votings/awaiting', 'votings awaiting'],
    ['/api/charges/overview', 'charges overview'],
    [`/api/charges/apartments/${apartmentId}`, 'apartment charges'],
    ['/api/payments/overview', 'payments overview'],
    [
      `/api/payments/apartments/${apartmentId}/${randomPaymentYear()}`,
      'payment details',
    ],
    ['/api/settlements/default-apartment', 'settlements default apartment'],
    [`/api/settlements/apartments/${apartmentId}`, 'tenant settlements'],
    ['/api/account/me', '/api/account/me'],
  ];
  for (const [path, name] of reads) {
    getJson(path, name);
    sleep(THINK_TIME_SECONDS);
  }
}
