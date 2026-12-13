import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { StrictMode } from 'react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { HoaListContent } from '@/components/apartments/hoa-list-content';
import type { HoaListItemDto } from '@/lib/hoa/dto/hoa-dto';

const actionMock = vi.hoisted(() => ({ renameHoa: vi.fn() }));

vi.mock('@/mutations/apartments/hoa', () => actionMock);

const hoa: HoaListItemDto = {
  id: 'hoa-1',
  externalId: 'W001',
  name: 'Wspólnota Testowa',
  apartmentCount: 3,
  apartmentsDataDate: null,
  chargesDataDate: null,
  notificationsDataDate: null,
  createdAt: '2024-01-01T00:00:00.000Z',
  updatedAt: '2024-01-01T00:00:00.000Z',
};

describe('HoaListContent', () => {
  const fetchMock = vi.fn();

  beforeEach(() => {
    fetchMock.mockReset();
    vi.stubGlobal('fetch', fetchMock);
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('renders the server-provided list without fetching', () => {
    render(<HoaListContent initialHoas={[hoa]} />);

    expect(screen.getByText('Wspólnota Testowa')).toBeInTheDocument();
    expect(screen.getByText(/Znaleziono 1/)).toBeInTheDocument();
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it('offers reordering for a fetched list without a search', async () => {
    fetchMock.mockResolvedValue({
      ok: true,
      json: () =>
        Promise.resolve({
          homeownersAssociations: [
            hoa,
            { ...hoa, id: 'hoa-2', externalId: 'W002', name: 'Druga' },
          ],
        }),
    });
    render(<HoaListContent />);

    expect(
      await screen.findByRole('button', { name: /Zmień kolejność/ })
    ).toBeInTheDocument();
  });

  it('shows the empty state for an empty list', () => {
    render(<HoaListContent initialHoas={[]} />);

    expect(
      screen.getByText('Nie znaleziono wspólnot mieszkaniowych')
    ).toBeInTheDocument();
  });

  it('searches through the API and shows a skeleton while loading', async () => {
    let resolve: (value: unknown) => void = () => {};
    fetchMock.mockReturnValue(new Promise((r) => (resolve = r)));
    const user = userEvent.setup();
    render(<HoaListContent initialHoas={[hoa]} />);

    await user.type(screen.getByPlaceholderText('Wyszukaj...'), 'W9');

    expect(await screen.findByTestId('hoa-grid-skeleton')).toBeInTheDocument();
    resolve({
      ok: true,
      json: () => Promise.resolve({ homeownersAssociations: [] }),
    });
    await waitFor(() =>
      expect(screen.queryByTestId('hoa-grid-skeleton')).not.toBeInTheDocument()
    );
    expect(fetchMock).toHaveBeenLastCalledWith('/api/admin/hoa?search=W9');
  });

  it('renames a HOA through the action and reloads the list', async () => {
    actionMock.renameHoa.mockResolvedValue({
      ok: true,
      data: { id: 'hoa-1', name: 'Nowa nazwa' },
    });
    fetchMock.mockResolvedValue({
      ok: true,
      json: () =>
        Promise.resolve({
          homeownersAssociations: [{ ...hoa, name: 'Nowa nazwa' }],
        }),
    });
    const user = userEvent.setup();
    render(<HoaListContent initialHoas={[hoa]} />);

    await user.click(
      screen.getByRole('button', { name: /zmień nazwę wspólnoty/i })
    );
    const input = screen.getByDisplayValue('Wspólnota Testowa');
    await user.clear(input);
    await user.type(input, 'Nowa nazwa');
    await user.click(screen.getByRole('button', { name: /zapisz/i }));

    expect(actionMock.renameHoa).toHaveBeenCalledWith('hoa-1', 'Nowa nazwa');
    expect(await screen.findByText('Nowa nazwa')).toBeInTheDocument();
  });

  it('keeps editing when the rename is rejected', async () => {
    actionMock.renameHoa.mockResolvedValue({
      ok: false,
      error: 'Brak uprawnień',
      code: 'forbidden',
    });
    const user = userEvent.setup();
    render(<HoaListContent initialHoas={[hoa]} />);

    await user.click(
      screen.getByRole('button', { name: /zmień nazwę wspólnoty/i })
    );
    await user.click(screen.getByRole('button', { name: /zapisz/i }));

    expect(screen.getByDisplayValue('Wspólnota Testowa')).toBeInTheDocument();
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it('searches again when the search form is submitted', async () => {
    fetchMock.mockResolvedValue({
      ok: true,
      json: () => Promise.resolve({ homeownersAssociations: [hoa] }),
    });
    const user = userEvent.setup();
    render(<HoaListContent initialHoas={[hoa]} />);

    await user.type(screen.getByPlaceholderText('Wyszukaj...'), 'W0{Enter}');

    await waitFor(() =>
      expect(fetchMock).toHaveBeenLastCalledWith('/api/admin/hoa?search=W0')
    );
  });

  it('leaves editing without saving on cancel', async () => {
    const user = userEvent.setup();
    render(<HoaListContent initialHoas={[hoa]} />);

    await user.click(
      screen.getByRole('button', { name: /zmień nazwę wspólnoty/i })
    );
    await user.click(screen.getByRole('button', { name: /anuluj/i }));

    expect(screen.queryByDisplayValue('Wspólnota Testowa')).toBeNull();
    expect(actionMock.renameHoa).not.toHaveBeenCalled();
  });

  it('keeps editing when the rename request throws', async () => {
    const consoleError = vi
      .spyOn(console, 'error')
      .mockImplementation(() => {});
    actionMock.renameHoa.mockRejectedValue(new Error('network'));
    const user = userEvent.setup();
    render(<HoaListContent initialHoas={[hoa]} />);

    await user.click(
      screen.getByRole('button', { name: /zmień nazwę wspólnoty/i })
    );
    await user.click(screen.getByRole('button', { name: /zapisz/i }));

    expect(screen.getByDisplayValue('Wspólnota Testowa')).toBeInTheDocument();
    expect(consoleError).toHaveBeenCalled();
    consoleError.mockRestore();
  });

  it('does not request the list again when effects run twice', () => {
    render(
      <StrictMode>
        <HoaListContent initialHoas={[hoa]} />
      </StrictMode>
    );

    expect(screen.getByText('Wspólnota Testowa')).toBeInTheDocument();
    expect(screen.queryByTestId('hoa-grid-skeleton')).not.toBeInTheDocument();
    expect(fetchMock).not.toHaveBeenCalled();
  });
});
