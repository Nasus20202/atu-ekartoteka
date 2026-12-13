import { screen } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { renderRouted } from '@/__tests__/render-routed';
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

async function answer(result: Partial<ReturnType<typeof useAccount>>) {
  vi.mocked(useAccount).mockReturnValue({
    account: undefined,
    error: undefined,
    isLoading: false,
    ...result,
  } as ReturnType<typeof useAccount>);
}

async function renderAt() {
  return renderRouted(<ProfileContent />, {
    path: '/dashboard/profile',
    routes: { '/login': <div>login</div> },
  });
}

describe('ProfileContent', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('renders the profile form for the signed-in user', async () => {
    await answer({
      account: {
        name: 'Jan',
        authMethod: AuthMethod.GOOGLE,
      } as ReturnType<typeof useAccount>['account'],
    });

    await renderAt();

    expect(screen.getByText('Edytuj profil')).toBeInTheDocument();
    expect(form).toHaveBeenCalledWith({
      initialName: 'Jan',
      authMethod: AuthMethod.GOOGLE,
    });
  });

  it('shows the form skeleton while the account loads', async () => {
    await answer({ isLoading: true });

    await renderAt();

    expect(screen.queryByText('Edytuj profil')).not.toBeInTheDocument();
    expect(form).not.toHaveBeenCalled();
  });

  it('opens the login page when the user no longer exists', async () => {
    await answer({ account: null });

    const { router } = await renderAt();

    expect(screen.getByText('login')).toBeInTheDocument();
    expect(router.state.location.pathname).toBe('/login');
  });
});
