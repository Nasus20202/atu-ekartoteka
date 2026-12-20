import type { ReactNode } from 'react';

interface Props {
  children: ReactNode;
}

export function Page({ children }: Props) {
  return (
    <main className="min-h-0 flex-1 overflow-y-auto">
      <div className="mx-auto grid max-w-7xl gap-6 p-4">{children}</div>
    </main>
  );
}
