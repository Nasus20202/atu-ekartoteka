import { beforeEach, describe, expect, it, vi } from 'vitest';

import {
  type ChunkProbe,
  reloadOnceOnChunkError,
} from '@/platform/app/chunk-reload';

const CHUNK_URL = 'http://localhost/assets/gone.js';

function setup(isGone: ChunkProbe = async () => true) {
  const target = new EventTarget();
  const reload = vi.fn();
  reloadOnceOnChunkError(target as never, reload, isGone);
  const fire = (withHref = true) => {
    const event = new Event('vite:preloadError', { cancelable: true });
    if (withHref) {
      const link = document.createElement('link');
      link.href = CHUNK_URL;
      Object.defineProperty(event, 'payload', { value: link });
    }
    target.dispatchEvent(event);
    return event;
  };
  return { reload, fire };
}

describe('reloadOnceOnChunkError', () => {
  beforeEach(() => {
    sessionStorage.clear();
    vi.restoreAllMocks();
  });

  it('reloads on the first missing chunk and leaves the second to the boundary', async () => {
    const { reload, fire } = setup();

    const first = fire();
    await vi.waitFor(() => expect(reload).toHaveBeenCalledTimes(1));
    expect(first.defaultPrevented).toBe(true);

    const second = fire();
    await Promise.resolve();
    expect(second.defaultPrevented).toBe(false);
    expect(reload).toHaveBeenCalledTimes(1);
  });

  it('ignores a chunk that still exists (aborted by a navigation)', async () => {
    const { reload, fire } = setup(async () => false);

    const event = fire();
    await Promise.resolve();
    await Promise.resolve();

    expect(event.defaultPrevented).toBe(false);
    expect(reload).not.toHaveBeenCalled();
  });

  it('does not reload while the page is unloading', async () => {
    const target = new EventTarget();
    const reload = vi.fn();
    reloadOnceOnChunkError(target as never, reload, async () => true);

    target.dispatchEvent(new Event('pagehide'));
    const event = new Event('vite:preloadError', { cancelable: true });
    target.dispatchEvent(event);
    await Promise.resolve();
    await Promise.resolve();

    expect(event.defaultPrevented).toBe(false);
    expect(reload).not.toHaveBeenCalled();
  });

  it('keeps the one reload for a later genuinely missing chunk', async () => {
    let gone = false;
    const { reload, fire } = setup(async () => gone);

    fire();
    await Promise.resolve();
    await Promise.resolve();
    expect(reload).not.toHaveBeenCalled();

    gone = true;
    fire();
    await vi.waitFor(() => expect(reload).toHaveBeenCalledTimes(1));
  });

  it('does not reload when the attempt cannot be remembered', async () => {
    vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
      throw new Error('denied');
    });
    const { reload, fire } = setup();

    fire();
    await Promise.resolve();
    await Promise.resolve();

    expect(reload).not.toHaveBeenCalled();
  });

  it('probes the most recent failed entry and reloads when it is gone', async () => {
    const probed: string[] = [];
    const target = new EventTarget();
    const reload = vi.fn();
    reloadOnceOnChunkError(target as never, reload, async (href) => {
      probed.push(href);
      return true;
    });
    Object.defineProperty(performance, 'getEntriesByType', {
      configurable: true,
      value: () =>
        [
          { initiatorType: 'link', transferSize: 0, name: 'http://x/older.js' },
          { initiatorType: 'script', transferSize: 0, name: CHUNK_URL },
        ] as never,
    });
    const event = new Event('vite:preloadError', { cancelable: true });
    target.dispatchEvent(event);
    await vi.waitFor(() => expect(reload).toHaveBeenCalledTimes(1));
    expect(probed).toEqual([CHUNK_URL]);
  });

  it('reloads when no failed entry exists at all', async () => {
    const target = new EventTarget();
    const reload = vi.fn();
    reloadOnceOnChunkError(target as never, reload, async () => true);
    Object.defineProperty(performance, 'getEntriesByType', {
      configurable: true,
      value: () =>
        [
          { initiatorType: 'fetch', transferSize: 55, name: 'http://x/a.js' },
        ] as never,
    });
    target.dispatchEvent(new Event('vite:preloadError', { cancelable: true }));
    await vi.waitFor(() => expect(reload).toHaveBeenCalledTimes(1));
  });

  it('does not reload if the page starts unloading during the probe', async () => {
    const target = new EventTarget();
    const reload = vi.fn();
    reloadOnceOnChunkError(target as never, reload, async () => {
      target.dispatchEvent(new Event('pagehide'));
      return true;
    });
    const event = new Event('vite:preloadError', { cancelable: true });
    const link = document.createElement('link');
    link.href = CHUNK_URL;
    Object.defineProperty(event, 'payload', { value: link });
    target.dispatchEvent(event);
    await Promise.resolve();
    await Promise.resolve();
    expect(reload).not.toHaveBeenCalled();
  });

  it('does not reload when remembering the attempt fails on write', async () => {
    vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
      throw new Error('full');
    });
    const { reload, fire } = setup();
    const event = fire();
    await Promise.resolve();
    await Promise.resolve();
    expect(event.defaultPrevented).toBe(false);
    expect(reload).not.toHaveBeenCalled();
  });

  it('uses the default probe against the network', async () => {
    const target = new EventTarget();
    const reload = vi.fn();
    reloadOnceOnChunkError(target as never, reload);
    const event = new Event('vite:preloadError', { cancelable: true });
    const link = document.createElement('link');
    link.href = CHUNK_URL;
    Object.defineProperty(event, 'payload', { value: link });
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => new Response(null, { status: 404 }))
    );
    target.dispatchEvent(event);
    await vi.waitFor(() => expect(reload).toHaveBeenCalledTimes(1));
    vi.unstubAllGlobals();
  });

  it('keeps the page when the default probe finds the chunk alive', async () => {
    const target = new EventTarget();
    const reload = vi.fn();
    reloadOnceOnChunkError(target as never, reload);
    const event = new Event('vite:preloadError', { cancelable: true });
    const link = document.createElement('link');
    link.href = CHUNK_URL;
    Object.defineProperty(event, 'payload', { value: link });
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => new Response(null, { status: 200 }))
    );
    target.dispatchEvent(event);
    await Promise.resolve();
    await Promise.resolve();
    await Promise.resolve();
    expect(reload).not.toHaveBeenCalled();
    vi.unstubAllGlobals();
  });

  it('keeps the page when the default probe cannot reach the network', async () => {
    const target = new EventTarget();
    const reload = vi.fn();
    reloadOnceOnChunkError(target as never, reload);
    const event = new Event('vite:preloadError', { cancelable: true });
    const link = document.createElement('link');
    link.href = CHUNK_URL;
    Object.defineProperty(event, 'payload', { value: link });
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => {
        throw new Error('offline');
      })
    );
    target.dispatchEvent(event);
    await Promise.resolve();
    await Promise.resolve();
    await Promise.resolve();
    expect(reload).not.toHaveBeenCalled();
    vi.unstubAllGlobals();
  });

  it('listens on the window by default', () => {
    const add = vi.spyOn(window, 'addEventListener');

    reloadOnceOnChunkError();

    expect(add).toHaveBeenCalledWith('vite:preloadError', expect.any(Function));
  });
});
