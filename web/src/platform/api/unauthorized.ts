type UnauthorizedHandler = () => Promise<void>;

let handler: UnauthorizedHandler | null = null;
let running: Promise<void> | null = null;

/** The app registers what a refused read leads to (see `platform/guards`). */
export function setUnauthorizedHandler(next: UnauthorizedHandler | null) {
  handler = next;
}

/** Runs the registered handler once, however many reads were refused together. */
export function handleUnauthorized(): Promise<void> {
  if (!handler) return Promise.resolve();
  running ??= handler().finally(() => {
    running = null;
  });
  return running;
}
