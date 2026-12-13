import { useQuery, useQueryClient } from '@tanstack/react-query';
import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { QueryScope } from '@/components/providers/query-scope';

const KEY = ['scoped-key'] as const;

function Value() {
  const { data } = useQuery({
    queryKey: KEY,
    queryFn: () => 'loaded',
    initialData: 'fallback',
    staleTime: Infinity,
  });
  return <p>{data}</p>;
}

function Writer() {
  const queryClient = useQueryClient();
  return (
    <button onClick={() => queryClient.setQueryData(KEY, 'left-by-a-visit')}>
      set
    </button>
  );
}

describe('QueryScope', () => {
  it('does not carry cached data over to the next mount', async () => {
    const first = render(
      <QueryScope>
        <Writer />
        <Value />
      </QueryScope>
    );
    fireEvent.click(first.getByText('set'));
    expect(await screen.findByText('left-by-a-visit')).toBeInTheDocument();
    first.unmount();

    render(
      <QueryScope>
        <Value />
      </QueryScope>
    );

    expect(screen.getByText('fallback')).toBeInTheDocument();
  });

  it('keeps the subtree sharing one cache', async () => {
    render(
      <QueryScope>
        <Writer />
        <Value />
        <Value />
      </QueryScope>
    );
    fireEvent.click(screen.getByText('set'));

    expect(await screen.findAllByText('left-by-a-visit')).toHaveLength(2);
  });
});
