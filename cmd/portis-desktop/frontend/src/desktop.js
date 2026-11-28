import { useEffect, useState } from 'react';

export function callDesktop(method, ...args) {
  return window.go.main.App[method](...args);
}

export function useDesktopState() {
  const [snapshot, setSnapshot] = useState({ state: null, connection: 'loading' });

  useEffect(() => {
    let stopped = false;
    let timer;

    async function poll() {
      try {
        const state = await callDesktop('GetState');
        if (!stopped) setSnapshot({ state, connection: 'connected' });
      } catch {
        if (!stopped) {
          setSnapshot((previous) => previous.connection === 'offline'
            ? previous
            : { ...previous, connection: 'offline' });
        }
      } finally {
        if (!stopped) timer = window.setTimeout(poll, 500);
      }
    }

    poll();
    return () => {
      stopped = true;
      window.clearTimeout(timer);
    };
  }, []);

  return snapshot;
}
