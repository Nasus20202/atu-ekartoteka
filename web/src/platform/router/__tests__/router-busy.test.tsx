import { render } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { RouterBusy } from '@/platform/router/router-busy';

const state = vi.hoisted(() => ({ status: 'idle' }));

vi.mock('@tanstack/react-router', () => ({
  useRouterState: ({ select }: { select: (s: typeof state) => boolean }) =>
    select(state),
}));

describe('RouterBusy', () => {
  beforeEach(() => {
    state.status = 'idle';
  });

  it('renders the busy marker while the router is pending', () => {
    state.status = 'pending';
    const { container } = render(<RouterBusy />);
    expect(container.querySelector('[data-app-busy="guard"]')).not.toBeNull();
  });

  it('renders nothing once the router is idle', () => {
    const { container } = render(<RouterBusy />);
    expect(container.querySelector('[data-app-busy]')).toBeNull();
  });
});
