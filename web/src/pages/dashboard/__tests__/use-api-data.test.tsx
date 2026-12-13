import { render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import { mockApiFetch } from '@/pages/dashboard/__tests__/mock-api';
import {
  isApiForbidden,
  isApiNotFoundError,
  useApiData,
} from '@/pages/dashboard/use-api-data';

function Probe({ path }: { path: string }) {
  const { data, error, isLoading } = useApiData<{ total: number }>(path);

  if (isLoading) return <p>Wczytywanie</p>;
  if (error) {
    return (
      <p>
        Błąd{' '}
        {isApiForbidden(error)
          ? '403'
          : isApiNotFoundError(error)
            ? '404'
            : 'inny'}
      </p>
    );
  }
  return <p>Razem: {data?.total}</p>;
}

describe('useApiData', () => {
  it('loads the data without suspending', async () => {
    mockApiFetch({ '/api/total': { body: { total: 7 } } });

    render(<Probe path="/api/total" />);

    expect(await screen.findByText('Razem: 7')).toBeInTheDocument();
  });

  it('shares one request between two probes of the same path', async () => {
    const fetchMock = mockApiFetch({ '/api/total': { body: { total: 3 } } });

    render(
      <>
        <Probe path="/api/total" />
        <Probe path="/api/total" />
      </>
    );

    expect(await screen.findAllByText('Razem: 3')).toHaveLength(2);
    expect(
      fetchMock.mock.calls.filter(([url]) => url === '/api/total')
    ).toHaveLength(1);
  });

  it('keeps the status on the error', async () => {
    mockApiFetch({ '/api/secret': { status: 403, body: {} } });

    render(<Probe path="/api/secret" />);

    expect(await screen.findByText('Błąd 403')).toBeInTheDocument();
    vi.restoreAllMocks();
  });
});
