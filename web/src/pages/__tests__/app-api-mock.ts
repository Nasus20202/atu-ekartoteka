import { vi } from 'vitest';

/** The state of the mocked API, which each test sets before it renders. */
export const appApi = {
  session: null as unknown,
  account: null as object | null,
  signOutPosts: [] as string[],
};

export function mockAppApi() {
  global.fetch = vi.fn(async (input: RequestInfo | URL) => {
    const url = String(input);
    if (url === '/api/auth/session') return Response.json(appApi.session);
    if (url === '/api/auth/logout') {
      appApi.signOutPosts.push(url);
      appApi.session = null;
      return new Response(null, { status: 204 });
    }
    if (url === '/api/account/me') {
      return appApi.account
        ? Response.json(appApi.account)
        : new Response(null, { status: 401 });
    }
    if (url === '/api/votings/awaiting') return Response.json({ count: 0 });
    if (url === '/api/dashboard/context') {
      return Response.json({
        userId: 'u1',
        startYear: 2024,
        currentPeriod: '2026-12',
        previousPeriod: '2026-11',
        cutoffPeriod: '2026-12',
      });
    }
    if (url === '/api/dashboard/user') {
      return Response.json({
        id: 'u1',
        name: 'Admin',
        email: 'admin@example.com',
        role: 'ADMIN',
        status: 'APPROVED',
        apartments: [],
      });
    }
    if (url === '/api/dashboard/charge-totals') {
      return Response.json({
        current: { period: '2026-12', count: 0, total: '0' },
        previous: { period: '2026-11', count: 0, total: '0' },
      });
    }
    if (url === '/api/dashboard/monthly-charges') return Response.json([]);
    if (url === '/api/dashboard/votings') return Response.json([]);
    if (url === '/api/charges/overview')
      return Response.json({ apartments: [] });
    if (url === '/api/payments/overview') {
      return Response.json({ apartments: [] });
    }
    if (/^\/api\/(charges|payments)\/apartments\//.test(url)) {
      return Response.json(
        { error: 'Not found', code: 'not-found' },
        { status: 404 }
      );
    }
    if (/^\/api\/admin\/apartments\/[^/]+\/[^/]+$/.test(url)) {
      return Response.json({
        id: 'x1',
        externalOwnerId: 'own-1',
        externalApartmentId: 'apt-1',
        owner: 'Jan Kowalski',
        email: null,
        address: 'Lipowa',
        building: '5',
        number: '1',
        postalCode: '00-001',
        city: 'Warszawa',
        shareRatio: 0.5,
        isActive: true,
        homeownersAssociation: { id: 'x1', externalId: 'HOA', name: 'Lipowa' },
        user: null,
        charges: [],
        chargeNotifications: [],
        payments: [],
        validFrom: null,
        validTo: null,
        settlements: {
          utilityPeriods: [],
          utility: null,
          readings: [],
          readingMeters: [],
          readingsQuery: {
            meter: null,
            sort: { key: 'endDate', direction: 'desc' },
          },
          annualPeriods: [],
          annual: null,
        },
      });
    }
    if (url === '/api/expired') return new Response(null, { status: 401 });
    if (url === '/api/config/turnstile') {
      return Response.json({ enabled: false, siteKey: null });
    }
    if (url === '/api/privacy') {
      return Response.json({ privacyPolicy: '# Prywatność test' });
    }
    return Response.json({ enabled: false });
  }) as typeof fetch;
}
