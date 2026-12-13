import { render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import { PrivacyPolicySection } from '@/components/privacy/privacy-policy-section';

const NOT_PUBLISHED_MESSAGE =
  'Polityka prywatności nie została jeszcze opublikowana.';
import {
  mockApiFetch,
  SectionBoundary,
} from '@/pages/dashboard/__tests__/mock-api';

const PRIVACY_PATH = '/api/privacy';

vi.mock('@/platform/router', () => ({
  useRouter: () => ({ back: vi.fn(), push: vi.fn() }),
}));

describe('PrivacyPolicySection', () => {
  it('renders the saved policy without any session check', async () => {
    const fetchMock = mockApiFetch({
      [PRIVACY_PATH]: {
        body: { privacyPolicy: '# Polityka\n\nTekst **ważny**.' },
      },
    });
    render(<PrivacyPolicySection />);

    expect(
      await screen.findByRole('heading', { level: 1, name: 'Polityka' })
    ).toBeInTheDocument();
    expect(screen.getByText('ważny')).toBeInTheDocument();
    expect(
      fetchMock.mock.calls.filter(([url]) => url === PRIVACY_PATH)
    ).toHaveLength(1);
  });

  it('fades the policy in once it replaces the fallback', async () => {
    mockApiFetch({ [PRIVACY_PATH]: { body: { privacyPolicy: 'Tekst' } } });
    const { container } = render(<PrivacyPolicySection />);

    expect(await screen.findByText('Tekst')).toBeInTheDocument();
    expect(container.firstChild).toHaveClass('motion-safe:animate-fade-in');
  });

  it('says the policy is not published when none is saved', async () => {
    mockApiFetch({ [PRIVACY_PATH]: { body: { privacyPolicy: null } } });
    render(<PrivacyPolicySection />);

    expect(await screen.findByText(NOT_PUBLISHED_MESSAGE)).toBeInTheDocument();
  });

  it('renders a plain-string policy body', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () =>
        Response.json('# Polityka\n\nTekst polityki.', { status: 200 })
      )
    );
    render(<PrivacyPolicySection />);

    expect(
      await screen.findByRole('heading', { level: 1, name: 'Polityka' })
    ).toBeInTheDocument();
    vi.unstubAllGlobals();
  });

  it('renders the policy field shape', async () => {
    mockApiFetch({
      [PRIVACY_PATH]: { body: { policy: 'Tekst z pola policy.' } },
    });
    render(<PrivacyPolicySection />);

    expect(await screen.findByText('Tekst z pola policy.')).toBeInTheDocument();
  });

  it('says the policy is not published for an empty string body', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => Response.json('', { status: 200 }))
    );
    render(<PrivacyPolicySection />);

    expect(await screen.findByText(NOT_PUBLISHED_MESSAGE)).toBeInTheDocument();
    vi.unstubAllGlobals();
  });

  it('says the policy is not published for a null body', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => Response.json(null, { status: 200 }))
    );
    render(<PrivacyPolicySection />);

    expect(await screen.findByText(NOT_PUBLISHED_MESSAGE)).toBeInTheDocument();
    vi.unstubAllGlobals();
  });

  it('shows the boundary when the policy read fails', async () => {
    mockApiFetch({
      [PRIVACY_PATH]: { status: 500, body: { message: 'boom' } },
    });
    render(
      <SectionBoundary>
        <PrivacyPolicySection />
      </SectionBoundary>
    );

    expect(await screen.findByText('Błąd sekcji')).toBeInTheDocument();
  });

  it('shows the fallback while loading', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(() => new Promise(() => undefined))
    );
    const { container } = render(<PrivacyPolicySection />);

    expect(container.querySelector('[aria-hidden="true"]')).not.toBeNull();
    expect(screen.queryByText(NOT_PUBLISHED_MESSAGE)).not.toBeInTheDocument();
    vi.unstubAllGlobals();
  });
});
