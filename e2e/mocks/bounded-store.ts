// About an hour of metric exports at the two-second interval of the E2E suite
export const STORE_LIMIT = 2000;

export interface StoreSummary {
  count: number;
  /** Grows on every change, so a page reloads the items only when it has to */
  revision: number;
}

/** Keeps the newest items, in arrival order. */
export class BoundedStore<T> {
  #items: T[] = [];
  #revision = 0;

  add(item: T): void {
    this.#items.push(item);
    if (this.#items.length > STORE_LIMIT) this.#items.shift();
    this.#revision += 1;
  }

  list(): readonly T[] {
    return this.#items;
  }

  newestFirst(): T[] {
    return [...this.#items].reverse();
  }

  remove(matches: (item: T) => boolean = () => true): void {
    this.#items = this.#items.filter((item) => !matches(item));
    this.#revision += 1;
  }

  /** Reports a change of state kept next to the items. */
  touch(): void {
    this.#revision += 1;
  }

  summary(): StoreSummary {
    return { count: this.#items.length, revision: this.#revision };
  }
}
