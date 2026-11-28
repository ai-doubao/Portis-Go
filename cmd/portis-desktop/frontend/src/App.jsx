import { Badge, Button, IconButton, Select, Spinner, Theme, Tooltip } from '@radix-ui/themes';
import { ArrowUpRight, CircleAlert, Moon, SquareTerminal, Sun, Terminal } from 'lucide-react';
import React, { useEffect, useState } from 'react';
import { Adapters } from './Adapters.jsx';
import { copy } from './copy.js';
import { ErrorMessage } from './controls.jsx';
import { callDesktop, useDesktopState } from './desktop.js';
import { Hosts } from './Hosts.jsx';

function readPreference(name) {
  try {
    return window.localStorage.getItem(`portis.${name}`);
  } catch {
    return null;
  }
}

function savePreference(name, value) {
  try {
    window.localStorage.setItem(`portis.${name}`, value);
  } catch {
    // Keep the chosen preference for this window if storage is unavailable.
  }
}

function Header({ locale, setLocale, appearance, setAppearance, text }) {
  const isDark = appearance === 'dark';
  const themeLabel = isDark ? text.light : text.dark;
  const ThemeIcon = isDark ? Sun : Moon;

  return (
    <header className="topbar">
      <div className="shell topbar-content">
        <div className="wordmark">
          <span className="brand-mark"><SquareTerminal size={22} aria-hidden="true" /></span>
          <span>Portis</span>
        </div>
        <div className="preferences">
          <Select.Root value={locale} onValueChange={setLocale}>
            <Select.Trigger variant="soft" aria-label={text.language} />
            <Select.Content position="popper" align="end">
              <Select.Item value="en"><span lang="en">English</span></Select.Item>
              <Select.Item value="zh-CN"><span lang="zh-CN">简体中文</span></Select.Item>
            </Select.Content>
          </Select.Root>
          <Tooltip content={themeLabel}>
            <IconButton variant="soft" aria-label={themeLabel} onClick={() => setAppearance(isDark ? 'light' : 'dark')}>
              <ThemeIcon size={17} aria-hidden="true" />
            </IconButton>
          </Tooltip>
        </div>
      </div>
    </header>
  );
}

function RequestDetails({ request, connected, text }) {
  const [action, setAction] = useState('');
  const [error, setError] = useState('');
  const disabled = !connected || Boolean(action);

  async function decide(decision) {
    if (disabled) return;
    setAction(decision);
    setError('');
    try {
      await callDesktop(decision === 'approve' ? 'Approve' : 'Dismiss', request.id);
      // Wait for the next snapshot to reflect the transition before allowing another action.
    } catch {
      setAction('');
      setError(`${decision}Failed`);
    }
  }

  return (
    <div className="review-card request-details">
      <div className="request-status">
        <Badge variant="soft" highContrast role="status" className="request-badge">
          <span className="status-dot" aria-hidden="true" />
          {request.running ? text.running : text.pending}
        </Badge>
      </div>
      <dl className="request-meta">
        <div><dt>{text.adapter}</dt><dd>{request.pairingName}</dd></div>
        <div><dt>{text.host}</dt><dd>{request.host}</dd></div>
        <div><dt>{text.destination}</dt><dd dir="ltr" className="mono">{request.destination}</dd></div>
      </dl>
      <figure className="command-block">
        <figcaption>{text.command}</figcaption>
        <pre tabIndex={0} aria-label={text.command} dir="ltr"><code>{request.command}</code></pre>
      </figure>
      {error && <ErrorMessage>{text[error]}</ErrorMessage>}
      <div className="request-actions">
        {request.running ? (
          <Button variant="soft" disabled={disabled} onClick={() => decide('stop')}>
            {action === 'stop' ? text.stopping : text.stop}
          </Button>
        ) : (
          <>
            <Button variant="soft" disabled={disabled} onClick={() => decide('dismiss')}>
              {action === 'dismiss' ? text.dismissing : text.dismiss}
            </Button>
            <Button highContrast disabled={disabled} onClick={() => decide('approve')}>
              {action === 'approve' ? text.approving : text.approve}
              <ArrowUpRight size={16} aria-hidden="true" />
            </Button>
          </>
        )}
      </div>
    </div>
  );
}

function Review({ request, connection, text }) {
  const ready = connection === 'connected';
  return (
    <section aria-labelledby="review-title" className="review-section">
      <h1 id="review-title">{text.title}</h1>
      {request ? (
        <RequestDetails key={JSON.stringify([request.id, request.running])} request={request} connected={ready} text={text} />
      ) : (
        <div className="review-card empty-review" role="status">
          <div className="empty-icon" aria-hidden="true">
            {ready ? <Terminal size={23} /> : connection === 'loading' ? <Spinner /> : <CircleAlert size={21} />}
          </div>
          <p>{ready ? text.empty : connection === 'loading' ? text.checking : text.unavailable}</p>
          {ready && <span>{text.waiting}</span>}
        </div>
      )}
    </section>
  );
}

export function App() {
  const { state, connection } = useDesktopState();
  const [locale, setLocale] = useState(() => readPreference('locale') === 'zh-CN' ? 'zh-CN' : 'en');
  const [appearancePreference, setAppearance] = useState(() => readPreference('appearance'));
  const [systemDark, setSystemDark] = useState(() => window.matchMedia('(prefers-color-scheme: dark)').matches);
  const appearance = appearancePreference === 'light' || appearancePreference === 'dark'
    ? appearancePreference
    : systemDark ? 'dark' : 'light';
  const text = copy[locale];
  const connected = connection === 'connected';
  const hosts = state?.hosts ?? [];

  useEffect(() => {
    const preference = window.matchMedia('(prefers-color-scheme: dark)');
    const update = (event) => setSystemDark(event.matches);
    preference.addEventListener('change', update);
    return () => preference.removeEventListener('change', update);
  }, []);

  useEffect(() => {
    document.documentElement.lang = locale;
    savePreference('locale', locale);
  }, [locale]);

  useEffect(() => {
    document.documentElement.style.colorScheme = appearance;
    if (appearancePreference) savePreference('appearance', appearancePreference);
  }, [appearance, appearancePreference]);

  return (
    <Theme appearance={appearance} accentColor="gray" grayColor="gray" radius="small" panelBackground="solid" className="app">
      <Header locale={locale} setLocale={setLocale} appearance={appearance} setAppearance={setAppearance} text={text} />
      <main className="shell workspace">
        {connection === 'offline' && <ErrorMessage>{text.offline}</ErrorMessage>}
        <Review request={state?.pending} connection={connection} text={text.review} />
        <div className="collection-grid">
          <Hosts hosts={hosts} text={text} connected={connected} />
          <Adapters hosts={hosts} pairings={state?.pairings ?? []} text={text} connected={connected} />
        </div>
      </main>
      <footer className="shell app-footer">
        <span>HarmonyOS Sans · Huawei</span>
        {state?.version && <span>{text.version(state.version)}</span>}
      </footer>
    </Theme>
  );
}
