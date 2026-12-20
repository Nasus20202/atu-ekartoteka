import type { ReactNode } from 'react';

import { Button } from './button';
import { INPUT_CLASS } from './field';

interface Props {
  title: string;
  online: boolean;
  children?: ReactNode;
  filter?: {
    label: string;
    placeholder: string;
    value: string;
    onChange: (value: string) => void;
  };
  clear?: { url: string; question: string; onCleared: () => void };
}

export function Toolbar({ title, online, children, filter, clear }: Props) {
  const clearAll = async () => {
    if (!clear || !window.confirm(clear.question)) return;
    await fetch(clear.url, { method: 'DELETE' }).catch(() => undefined);
    clear.onCleared();
  };
  return (
    <header className="flex flex-wrap items-center gap-3 border-b px-4 py-3">
      <h1 className="text-lg font-semibold tracking-tight">{title}</h1>
      {children}
      {filter && (
        <span className="min-w-56 flex-1">
          <input
            className={INPUT_CLASS}
            type="search"
            aria-label={filter.label}
            placeholder={filter.placeholder}
            value={filter.value}
            onChange={(event) => filter.onChange(event.target.value)}
          />
        </span>
      )}
      {clear && (
        <Button variant="danger" onClick={clearAll}>
          Clear all
        </Button>
      )}
      <span role="status" className="text-failed">
        {online ? '' : 'Cannot reach the mock server.'}
      </span>
    </header>
  );
}
