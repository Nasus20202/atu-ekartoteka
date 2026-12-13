import { render, screen } from '@testing-library/react';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { ProfileContent } from '@/components/account/profile-content';
import { AuthMethod } from '@/lib/auth/types/account';
import { useAccount } from '@/platform/guards/use-account';

const form = vi.hoisted(() => vi.fn());

vi.mock('@/platform/guards/use-account', () => ({ useAccount: vi.fn() }));
vi.mock('@/components/account/profile-form', () => ({
  ProfileForm: (props: unknown) => {
    form(props);
    return <div>form</div>;
  },
}));

function answer(result: Partial<ReturnType<typeof useAccount>>) {
  vi.mocked(useAccount).mockReturnValue({
    account: undefined,
    error: undefined,
    isLoading: false,
    ...result,
  } as ReturnType<typeof useAccount>);
}

function renderAt() {
  const router = createMemoryRouter(
    [
      { path: '/dashboard/profile', element: <ProfileContent /> },
      { path: '/login', element: <div>login</div> },
    ],
    { initialEntries: ['/dashboard/profile'] }
  );
  render(<RouterProvider router={router} />);
  return router;
}

describe('ProfileContent', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('renders the profile form for the signed-in user', () => {
    answer({
      account: {
        name: 'Jan',
        authMethod: AuthMethod.GOOGLE,
      } as ReturnType<typeof useAccount>['account'],
    });

    renderAt();

    expect(screen.getByText('Edytuj profil')).toBeInTheDocument();
    expect(form).toHaveBeenCalledWith({
      initialName: 'Jan',
      authMethod: AuthMethod.GOOGLE,
    });
  });

  it('shows the form skeleton while the account loads', () => {
    answer({ isLoading: true });

    renderAt();

    expect(screen.queryByText('Edytuj profil')).not.toBeInTheDocument();
    expect(form).not.toHaveBeenCalled();
  });

  it('opens the login page when the user no longer exists', () => {
    answer({ account: null });

    const router = renderAt();

    expect(screen.getByText('login')).toBeInTheDocument();
    expect(router.state.location.pathname).toBe('/login');
  });
});
