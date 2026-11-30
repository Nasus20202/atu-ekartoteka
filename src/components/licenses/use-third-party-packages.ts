'use client';

import useSWR from 'swr';

import { THIRD_PARTY_PACKAGES_URL } from '@/lib/licenses/rules/third-party-packages-url';
import type { ThirdPartyPackage } from '@/lib/licenses/types/third-party-package';
import { fetchJson } from '@/lib/platform/swr/fetch-json';
import { SWR_OPTIONS } from '@/lib/platform/swr/swr-options';

export interface ThirdPartyPackages {
  packages: ThirdPartyPackage[] | undefined;
  failed: boolean;
  loading: boolean;
}

const fetchPackages = (url: string) => fetchJson<ThirdPartyPackage[]>(url);

/** The generated package list, loaded once per page view. */
export function useThirdPartyPackages(): ThirdPartyPackages {
  const { data, error, isLoading } = useSWR(
    THIRD_PARTY_PACKAGES_URL,
    fetchPackages,
    SWR_OPTIONS
  );

  return { packages: data, failed: error !== undefined, loading: isLoading };
}
