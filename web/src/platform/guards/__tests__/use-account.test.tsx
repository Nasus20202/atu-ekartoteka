import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { ADMIN, setAccount } from '@/platform/guards/__tests__/guard-fixtures';
import { useHomePath } from '@/platform/guards/use-account';

describe('useHomePath', () => {
  const Home = ({ enabled }: { enabled: boolean }) => (
    <p>home: {String(useHomePath(enabled))}</p>
  );

  it('is unknown until the account is read, then the home of the role', async () => {
    setAccount(ADMIN);
    render(<Home enabled />);

    expect(screen.getByText('home: null')).toBeInTheDocument();
    expect(
      await screen.findByText('home: /admin/apartments')
    ).toBeInTheDocument();
  });

  it('asks nothing while disabled', () => {
    setAccount(ADMIN);
    render(<Home enabled={false} />);

    expect(screen.getByText('home: null')).toBeInTheDocument();
    expect(fetch).not.toHaveBeenCalled();
  });

  it('falls back to the dashboard when the account cannot be read', async () => {
    setAccount(null, 500);
    render(<Home enabled />);

    expect(await screen.findByText('home: /dashboard')).toBeInTheDocument();
  });
});
