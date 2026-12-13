import { sleep } from 'k6';

import { ensureLoggedIn } from '../lib/auth.ts';
import { ADMIN, THINK_TIME_SECONDS } from '../lib/config.ts';
import { getJson } from '../lib/requests.ts';
import {
  hoaIdOfApartment,
  randomApartmentId,
  randomApartmentsPage,
  randomHoaId,
  randomOwnerSearch,
  randomUnassignedHoasPage,
} from '../lib/targets.ts';

// An admin journey: the JSON reads behind the apartments, users and import
// pages (the pages themselves are the static shell).
export function adminScenario() {
  ensureLoggedIn(ADMIN);

  const reads: Array<[string, string]> = [
    ['/api/admin/stats', '/api/admin/stats'],
    ['/api/admin/hoa', '/api/admin/hoa'],
    [
      `/api/admin/apartments?page=${randomApartmentsPage()}&limit=20`,
      '/api/admin/apartments',
    ],
    ['/api/admin/users?page=1&limit=50', '/api/admin/users'],
    [
      `/api/admin/unassigned-apartments?page=${randomUnassignedHoasPage()}`,
      '/api/admin/unassigned-apartments',
    ],
    [
      `/api/admin/apartments?search=${encodeURIComponent(randomOwnerSearch())}`,
      'admin apartment search',
    ],
    ['/api/admin/settings', '/api/admin/settings'],
  ];
  for (const [path, name] of reads) {
    getJson(path, name);
    sleep(THINK_TIME_SECONDS);
  }

  const hoaId = randomHoaId();
  getJson(
    `/api/admin/apartments?hoaId=${hoaId}&page=1&limit=20`,
    'admin hoa apartments'
  );
  sleep(THINK_TIME_SECONDS);

  const apartmentId = randomApartmentId();
  getJson(
    `/api/admin/apartments/${hoaIdOfApartment(apartmentId)}/${apartmentId}`,
    'admin apartment page'
  );
  sleep(THINK_TIME_SECONDS);
}
