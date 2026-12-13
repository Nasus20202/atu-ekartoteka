import { beforeEach, describe, expect, it } from 'vitest';

import { apiKey, invalidateApiQueries } from '@/platform/api/api-keys';
import {
  createQueryClient,
  getQueryClient,
  setQueryClient,
} from '@/platform/api/query-client';

describe('invalidateApiQueries', () => {
  beforeEach(() => {
    setQueryClient(createQueryClient());
    const client = getQueryClient();
    client.setQueryData(apiKey('/api/admin/votings'), { list: [] });
    client.setQueryData(apiKey('/api/admin/votings/123'), { id: '123' });
    client.setQueryData(apiKey('/api/votings'), { list: [] });
    client.setQueryData(apiKey('/api/charges/apartments'), { list: [] });
    client.setQueryData(['unrelated'], { x: 1 });
  });

  const invalidatedPaths = () =>
    getQueryClient()
      .getQueryCache()
      .getAll()
      .filter((query) => query.state.isInvalidated)
      .map((query) => (query.queryKey as string[]).join('/'))
      .sort();

  it('invalidates only the mutated collection', async () => {
    await invalidateApiQueries('/api/admin/votings/123/status');
    expect(invalidatedPaths()).toEqual([
      'api//api/admin/votings',
      'api//api/admin/votings/123',
    ]);
  });

  it('leaves a non-API read alone when an API path mutates', async () => {
    getQueryClient().setQueryData(apiKey('/other/thing'), { x: 1 });

    await invalidateApiQueries('/api/votings');

    expect(invalidatedPaths()).not.toContain('api//other/thing');
    expect(invalidatedPaths()).toContain('api//api/votings');
  });

  it('invalidates every read for a non-API mutation path', async () => {
    await invalidateApiQueries('/register');
    expect(invalidatedPaths()).toContain('api//api/admin/votings');
    expect(invalidatedPaths()).toContain('api//api/charges/apartments');
    expect(invalidatedPaths()).not.toContain('unrelated');
  });
});
