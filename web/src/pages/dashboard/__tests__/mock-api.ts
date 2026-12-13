import { vi } from 'vitest';

interface MockRoute {
  body?: unknown;
  status?: number;
}

export const APPROVED_ACCOUNT = {
  id: 'user-1',
  email: 'jan@example.com',
  name: 'Jan Kowalski',
  role: 'TENANT',
  status: 'APPROVED',
  emailVerified: true,
  mustChangePassword: false,
  authMethod: 'CREDENTIALS',
};

/** Answers `fetch` from a path -> response table; unknown paths answer 404. */
export function mockApiFetch(routes: Record<string, MockRoute>) {
  const fetchMock = vi.fn(async (url: string) => {
    const route = routes[url];
    if (!route) {
      return new Response(JSON.stringify({ error: 'Nie znaleziono' }), {
        status: 404,
        headers: { 'Content-Type': 'application/json' },
      });
    }
    return new Response(JSON.stringify(route.body ?? {}), {
      status: route.status ?? 200,
      headers: { 'Content-Type': 'application/json' },
    });
  });
  global.fetch = fetchMock as typeof fetch;
  return fetchMock;
}

export const DASHBOARD_USER = {
  id: 'user-1',
  name: 'Jan Kowalski',
  email: 'jan@example.com',
  apartments: [
    {
      id: 'apt-1',
      number: '10',
      address: 'Testowa',
      building: '1',
      postalCode: '00-001',
      city: 'Warszawa',
      owner: 'Jan Kowalski',
      shareRatio: 0.5,
      chargeNotifications: [
        {
          id: 'n1',
          lineNo: 1,
          apartmentId: 'apt-1',
          description: 'Woda',
          quantity: '2',
          unit: 'm3',
          unitPrice: '12.5',
          totalAmount: '25',
          createdAt: '2025-01-01T00:00:00.000Z',
          updatedAt: '2025-01-01T00:00:00.000Z',
        },
      ],
      payments: [],
      homeownersAssociation: {
        id: 'hoa-1',
        name: 'Wspólnota 1',
        header: null,
        footer: null,
      },
    },
  ],
};

export const DASHBOARD_CONTEXT = {
  userId: 'user-1',
  startYear: 2024,
  currentPeriod: '202506',
  previousPeriod: '202505',
  cutoffPeriod: '202506',
};

import { Component, createElement, type ReactNode } from 'react';

/** Test boundary: renders a marker instead of the section when it throws. */
export class SectionBoundary extends Component<
  { children: ReactNode },
  { failed: boolean }
> {
  state = { failed: false };

  static getDerivedStateFromError() {
    return { failed: true };
  }

  render() {
    return this.state.failed
      ? createElement('p', null, 'Błąd sekcji')
      : this.props.children;
  }
}
