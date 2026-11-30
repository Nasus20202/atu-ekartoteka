import type { ThirdPartyPackage } from '@/lib/licenses/types/third-party-package';

/** Licence groups, the largest first, then by licence name. */
export function groupByLicense(
  packages: ThirdPartyPackage[]
): [string, ThirdPartyPackage[]][] {
  const groups = new Map<string, ThirdPartyPackage[]>();
  for (const pkg of packages) {
    const group = groups.get(pkg.license) ?? [];
    group.push(pkg);
    groups.set(pkg.license, group);
  }
  return [...groups.entries()].sort(
    ([a, itemsA], [b, itemsB]) =>
      itemsB.length - itemsA.length || a.localeCompare(b)
  );
}
