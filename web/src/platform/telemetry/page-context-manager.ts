import { type Context, ROOT_CONTEXT } from '@opentelemetry/api';
import { StackContextManager } from '@opentelemetry/sdk-trace';

/**
 * A context manager whose default is the current page's span, so every fetch
 * a page makes, also after an await, joins that page's trace without zone.js.
 */
export class PageContextManager extends StackContextManager {
  private page: Context = ROOT_CONTEXT;

  setPage(page: Context): void {
    this.page = page;
  }

  override active(): Context {
    const current = super.active();
    return current === ROOT_CONTEXT ? this.page : current;
  }
}
