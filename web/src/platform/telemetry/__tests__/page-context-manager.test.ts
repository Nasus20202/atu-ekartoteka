import { createContextKey, ROOT_CONTEXT } from '@opentelemetry/api';
import { describe, expect, it } from 'vitest';

import { PageContextManager } from '@/platform/telemetry/page-context-manager';

const KEY = createContextKey('test');

describe('PageContextManager', () => {
  it('answers the page context outside of any other', async () => {
    const manager = new PageContextManager().enable();
    const page = ROOT_CONTEXT.setValue(KEY, 'page');
    manager.setPage(page);

    await Promise.resolve();

    expect(manager.active()).toBe(page);
  });

  it('lets an explicit context win inside with()', () => {
    const manager = new PageContextManager().enable();
    manager.setPage(ROOT_CONTEXT.setValue(KEY, 'page'));
    const inner = ROOT_CONTEXT.setValue(KEY, 'inner');

    expect(manager.with(inner, () => manager.active().getValue(KEY))).toBe(
      'inner'
    );
  });
});
