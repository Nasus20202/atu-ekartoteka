import { toLocalPath } from '@/lib/shared/local-path';

/** Thrown by `notFound()`; the nearest route boundary with a not-found page shows it. */
export class NotFoundSignal extends Error {
  constructor() {
    super('NOT_FOUND');
    this.name = 'NotFoundSignal';
  }
}

/** Thrown by `redirect()`; the nearest route boundary replaces the address. */
export class RedirectSignal extends Error {
  readonly path: string;

  constructor(path: string) {
    // A target is always a path of this application, never another origin
    const localPath = toLocalPath(path);
    super(`REDIRECT ${localPath}`);
    this.name = 'RedirectSignal';
    this.path = localPath;
  }
}

/** Stops rendering and shows the nearest not-found page, as `next/navigation` did. */
export function notFound(): never {
  throw new NotFoundSignal();
}

/** Stops rendering and replaces the current address with `path`. */
export function redirect(path: string): never {
  throw new RedirectSignal(path);
}
