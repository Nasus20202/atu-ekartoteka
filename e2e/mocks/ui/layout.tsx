import { Link, Outlet } from '@tanstack/react-router';

const PAGES = [
  { to: '/', label: 'Overview' },
  { to: '/inbox/{-$id}', label: 'Inbox' },
  { to: '/google', label: 'Google' },
  { to: '/turnstile', label: 'Turnstile' },
  { to: '/telemetry', label: 'Telemetry' },
] as const;

/** The page scrolls inside its main element, below the navigation and toolbar. */
export function Layout() {
  return (
    <div className="flex h-dvh flex-col">
      <nav
        className="flex flex-wrap items-center gap-1 border-b px-4 py-2"
        aria-label="Mock services"
      >
        <span className="bg-primary text-primary-foreground mr-3 rounded-md px-2 py-1 text-xs font-semibold">
          Mock services
        </span>
        {PAGES.map(({ to, label }) => (
          <Link
            key={to}
            to={to}
            params={{ id: undefined }}
            activeOptions={{ exact: to === '/' }}
            className="text-muted-foreground hover:bg-muted hover:text-foreground aria-[current=page]:bg-muted aria-[current=page]:text-foreground rounded-md px-3 py-1.5 font-medium"
          >
            {label}
          </Link>
        ))}
      </nav>
      <Outlet />
    </div>
  );
}
