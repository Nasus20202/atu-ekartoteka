import { afterEach, describe, expect, it, vi } from 'vitest';

import { setApartmentActive } from '@/mutations/apartments/apartments';
import { renameHoa } from '@/mutations/apartments/hoa';

function stubFetch(status: number, body: unknown) {
  const fetchMock = vi.fn(
    async () =>
      new Response(JSON.stringify(body), {
        status,
        headers: { 'Content-Type': 'application/json' },
      })
  );
  vi.stubGlobal('fetch', fetchMock);
  return fetchMock;
}

describe('apartment and HOA actions', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('renames the HOA by PATCH', async () => {
    const fetchMock = stubFetch(200, { id: 'hoa-1', name: 'Nowa' });

    await expect(renameHoa('hoa-1', 'Nowa')).resolves.toEqual({
      ok: true,
      data: { id: 'hoa-1', name: 'Nowa' },
    });
    const request = (fetchMock.mock.calls[0] as unknown[])[0] as Request;
    expect(new URL(request.url).pathname).toBe('/api/admin/hoa');
    expect(request.method).toBe('PATCH');
    expect(JSON.parse(await request.clone().text())).toEqual({
      id: 'hoa-1',
      name: 'Nowa',
    });
  });

  it('changes the apartment status by PATCH', async () => {
    const fetchMock = stubFetch(200, { id: 'apt-1', isActive: false });

    await expect(setApartmentActive('apt-1', false)).resolves.toEqual({
      ok: true,
      data: { id: 'apt-1', isActive: false },
    });
    const request = (fetchMock.mock.calls[0] as unknown[])[0] as Request;
    expect(new URL(request.url).pathname).toBe('/api/admin/apartments');
    expect(JSON.parse(await request.clone().text())).toEqual({
      apartmentId: 'apt-1',
      isActive: false,
    });
  });

  it('translates a failure message to Polish', async () => {
    stubFetch(400, {
      message: 'Failed to change the apartment status',
      code: 'invalid',
    });

    await expect(setApartmentActive('apt-1', false)).resolves.toEqual({
      ok: false,
      error: 'Nie udało się zmienić statusu mieszkania',
      code: 'invalid',
    });
  });
});
