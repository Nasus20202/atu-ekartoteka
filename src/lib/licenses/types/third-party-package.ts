/** One installed package on the licences page, as written by scripts/generate-licenses.mjs. */
export interface ThirdPartyPackage {
  name: string;
  version: string;
  license: string;
  author: string | null;
  homepage: string | null;
}
