import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { ApiError, isApiNotFound } from '@/platform/api/api-error';
import { apiFetch } from '@/platform/api/api-fetch';
import {
  handleUnauthorized,
  setUnauthorizedHandler,
} from '@/platform/api/unauthorized';

describe('apiFetch', () => {
  beforeEach(() => {
    global.fetch = vi.fn();
  });

  afterEach(() => setUnauthorizedHandler(null));

  it('returns the parsed body', async () => {
    vi.mocked(fetch).mockResolvedValue(Response.json({ total: 3 }));

    await expect(apiFetch('/api/x')).resolves.toEqual({ total: 3 });
    expect(fetch).toHaveBeenCalledWith('/api/x', {
      headers: { Accept: 'application/json' },
    });
  });

  it('throws an ApiError carrying the status', async () => {
    vi.mocked(fetch).mockResolvedValue(new Response(null, { status: 404 }));

    const error = await apiFetch('/api/x').catch((e: unknown) => e);

    expect(error).toBeInstanceOf(ApiError);
    expect((error as ApiError).status).toBe(404);
    expect((error as ApiError).message).toBe(
      'Request to /api/x failed with status 404'
    );
    expect(isApiNotFound(error)).toBe(true);
    expect(isApiNotFound(new Error('x'))).toBe(false);
    expect(isApiNotFound(new ApiError('/api/x', 500))).toBe(false);
  });

  it('runs the unauthorized handler before failing on a 401', async () => {
    const handler = vi.fn().mockResolvedValue(undefined);
    setUnauthorizedHandler(handler);
    vi.mocked(fetch).mockResolvedValue(new Response(null, { status: 401 }));

    await expect(apiFetch('/api/x')).rejects.toBeInstanceOf(ApiError);
    expect(handler).toHaveBeenCalledTimes(1);
  });

  it('fails on a 401 when no handler is registered', async () => {
    vi.mocked(fetch).mockResolvedValue(new Response(null, { status: 401 }));

    await expect(apiFetch('/api/x')).rejects.toBeInstanceOf(ApiError);
  });
});

describe('handleUnauthorized', () => {
  afterEach(() => setUnauthorizedHandler(null));

  it('runs once for reads refused together and again afterwards', async () => {
    let finish: () => void = () => {};
    const handler = vi.fn(
      () => new Promise<void>((resolve) => (finish = resolve))
    );
    setUnauthorizedHandler(handler);

    const first = handleUnauthorized();
    const second = handleUnauthorized();
    finish();
    await Promise.all([first, second]);

    expect(handler).toHaveBeenCalledTimes(1);

    const third = handleUnauthorized();
    finish();
    await third;

    expect(handler).toHaveBeenCalledTimes(2);
  });
});
