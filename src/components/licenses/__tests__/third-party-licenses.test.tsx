import { render, screen } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { ThirdPartyLicenses } from '@/components/licenses/third-party-licenses';
import { useThirdPartyPackages } from '@/components/licenses/use-third-party-packages';

vi.mock('@/components/licenses/use-third-party-packages', () => ({
  useThirdPartyPackages: vi.fn(),
}));

const mockPackages = vi.mocked(useThirdPartyPackages);

const PACKAGES = [
  {
    name: 'react',
    version: '19.3.1',
    license: 'MIT',
    author: 'Meta',
    homepage: 'https://react.dev',
  },
  {
    name: 'pino',
    version: '10.4.0',
    license: 'MIT',
    author: null,
    homepage: null,
  },
  {
    name: 'tslib',
    version: '2.8.1',
    license: 'Apache-2.0',
    author: null,
    homepage: null,
  },
];

beforeEach(() => {
  mockPackages.mockReset();
});

describe('ThirdPartyLicenses', () => {
  it('shows a loading message and no count until the list arrives', () => {
    mockPackages.mockReturnValue({
      packages: undefined,
      failed: false,
      loading: true,
    });

    render(<ThirdPartyLicenses />);

    expect(screen.getByText('Wczytywanie listy pakietów…')).toBeInTheDocument();
    expect(
      screen.getByRole('heading', { name: 'Biblioteki innych autorów' })
    ).toBeInTheDocument();
  });

  it('groups the packages by licence, largest group first, with the count', () => {
    mockPackages.mockReturnValue({
      packages: PACKAGES,
      failed: false,
      loading: false,
    });

    const { container } = render(<ThirdPartyLicenses />);

    expect(
      screen.getByRole('heading', { name: 'Biblioteki innych autorów (3)' })
    ).toBeInTheDocument();
    const summaries = [...container.querySelectorAll('summary')].map(
      (el) => el.textContent
    );
    expect(summaries).toEqual(['MIT (2)', 'Apache-2.0 (1)']);
    expect(screen.getByRole('link', { name: 'strona' })).toHaveAttribute(
      'href',
      'https://react.dev'
    );
  });

  it('tells the reader when the list cannot be loaded', () => {
    mockPackages.mockReturnValue({
      packages: undefined,
      failed: true,
      loading: false,
    });

    render(<ThirdPartyLicenses />);

    expect(screen.getByRole('alert')).toHaveTextContent(
      'Nie udało się wczytać listy pakietów'
    );
  });
});
