import { useCallback, useEffect, useRef, useState } from 'react';

import type { Summary } from '../../summary';

const REFRESH_INTERVAL_MS = 2000;
const SUMMARY_URL = '/summary';

async function fetchJson<T>(url: string): Promise<T> {
  const response = await fetch(url, { cache: 'no-store' });
  if (!response.ok) throw new Error(`HTTP ${response.status}`);
  return (await response.json()) as T;
}

/** Runs the task now and every two seconds; `online` is whether it last succeeded. */
function usePolling(task: () => Promise<void>) {
  const [online, setOnline] = useState(true);
  const refresh = useCallback(
    () =>
      task().then(
        () => setOnline(true),
        () => setOnline(false)
      ),
    [task]
  );
  useEffect(() => {
    void refresh();
    const timer = setInterval(() => void refresh(), REFRESH_INTERVAL_MS);
    return () => clearInterval(timer);
  }, [refresh]);
  return { online, refresh };
}

export function useSummary() {
  const [summary, setSummary] = useState<Summary>();
  const task = useCallback(
    async () => setSummary(await fetchJson<Summary>(SUMMARY_URL)),
    []
  );
  return { summary, ...usePolling(task) };
}

/** Keeps the data of a store up to date, loading it only when the store changed. */
export function useLive<T>(store: keyof Summary, url: string) {
  const [data, setData] = useState<T>();
  const loaded = useRef<number>(undefined);
  const task = useCallback(async () => {
    const { revision } = (await fetchJson<Summary>(SUMMARY_URL))[store];
    if (loaded.current === revision) return;
    setData(await fetchJson<T>(url));
    loaded.current = revision;
  }, [store, url]);
  return { data, ...usePolling(task) };
}
