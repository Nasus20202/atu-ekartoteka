'use client';

import { REVEAL_CLASS } from '@/components/layout/reveal';
import { useThirdPartyPackages } from '@/components/licenses/use-third-party-packages';
import { groupByLicense } from '@/lib/licenses/rules/group-by-license';
import type { ThirdPartyPackage } from '@/lib/licenses/types/third-party-package';

function PackageItem({ pkg }: { pkg: ThirdPartyPackage }) {
  return (
    <li>
      <span className="font-medium">{pkg.name}</span>{' '}
      <span className="text-muted-foreground">{pkg.version}</span>
      {pkg.author && (
        <span className="text-muted-foreground"> · {pkg.author}</span>
      )}
      {pkg.homepage && (
        <>
          {' '}
          <a
            href={pkg.homepage}
            target="_blank"
            rel="noopener noreferrer"
            className="text-primary underline underline-offset-4 hover:no-underline"
          >
            strona
          </a>
        </>
      )}
    </li>
  );
}

/** Every installed package, grouped by licence, from the generated list. */
export function ThirdPartyLicenses() {
  const { packages, failed, loading } = useThirdPartyPackages();

  return (
    <section className="space-y-3">
      <h2 className="text-base font-semibold">
        Biblioteki innych autorów{packages && ` (${packages.length})`}
      </h2>
      <p className="text-sm text-muted-foreground">
        Lista obejmuje wszystkie pakiety zainstalowane podczas budowania
        aplikacji, także narzędzia programistyczne, które nie działają w
        programie.
      </p>
      {loading && (
        <p className="text-sm text-muted-foreground">
          Wczytywanie listy pakietów…
        </p>
      )}
      {failed && (
        <p role="alert" className="text-sm text-destructive">
          Nie udało się wczytać listy pakietów. Odśwież stronę, aby spróbować
          ponownie.
        </p>
      )}
      {packages && (
        <div className={REVEAL_CLASS}>
          {groupByLicense(packages).map(([license, items]) => (
            <details
              key={license}
              className="mb-3 rounded-md border p-3 text-sm"
            >
              <summary className="cursor-pointer font-medium">
                {license}{' '}
                <span className="text-muted-foreground">({items.length})</span>
              </summary>
              <ul className="mt-3 space-y-2">
                {items.map((pkg) => (
                  <PackageItem key={`${pkg.name}@${pkg.version}`} pkg={pkg} />
                ))}
              </ul>
            </details>
          ))}
        </div>
      )}
    </section>
  );
}
