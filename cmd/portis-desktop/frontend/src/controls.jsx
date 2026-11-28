import { AlertDialog, Button, Callout, IconButton, Tooltip } from '@radix-ui/themes';
import { Check, CircleAlert, Copy } from 'lucide-react';
import React, { useState } from 'react';
import { callDesktop } from './desktop.js';

export function ErrorMessage({ children }) {
  return (
    <Callout.Root color="gray" role="alert" size="1" variant="surface">
      <Callout.Icon><CircleAlert size={16} /></Callout.Icon>
      <Callout.Text>{children}</Callout.Text>
    </Callout.Root>
  );
}

export function CopyButton({ text, label, copy, compact = false }) {
  const [result, setResult] = useState('');
  const busy = result === 'copying';
  const Icon = result === 'copied' ? Check : Copy;

  async function copyText() {
    if (busy) return;
    setResult('copying');
    try {
      await callDesktop('Copy', text);
      setResult('copied');
    } catch {
      setResult('failed');
    }
  }

  return (
    <>
      {compact ? (
        <Tooltip content={result === 'copied' ? copy.copied : label}>
          <IconButton type="button" size="2" variant="ghost" aria-label={label} disabled={busy} onClick={copyText}>
            <Icon size={16} aria-hidden="true" />
          </IconButton>
        </Tooltip>
      ) : (
        <Button type="button" variant="soft" disabled={busy} onClick={copyText}>
          <Icon size={16} aria-hidden="true" />
          {label}
        </Button>
      )}
      <span role="status" className="sr-only">{result === 'copied' ? copy.copied : ''}</span>
      {result === 'failed' && <ErrorMessage>{copy.copyFailed}</ErrorMessage>}
    </>
  );
}

export function ConfirmAction({ action, title, description, failed, progress, cancel, disabled, submit }) {
  const [open, setOpen] = useState(false);
  const [busy, setBusy] = useState(false);
  const [showError, setShowError] = useState(false);

  function changeOpen(next) {
    if (busy) return;
    setShowError(false);
    setOpen(next);
  }

  async function confirm(event) {
    event.preventDefault();
    if (busy || disabled) return;
    setBusy(true);
    setShowError(false);
    try {
      await submit();
      setOpen(false);
    } catch {
      setShowError(true);
    } finally {
      setBusy(false);
    }
  }

  return (
    <AlertDialog.Root open={open} onOpenChange={changeOpen}>
      <AlertDialog.Trigger>
        <Button size="2" variant="ghost" aria-label={title} disabled={disabled}>{action}</Button>
      </AlertDialog.Trigger>
      <AlertDialog.Content maxWidth="430px" onEscapeKeyDown={(event) => busy && event.preventDefault()}>
        <AlertDialog.Title>{title}</AlertDialog.Title>
        <AlertDialog.Description size="2" color="gray">{description}</AlertDialog.Description>
        <div className="dialog-actions">
          <AlertDialog.Cancel><Button variant="soft" disabled={busy}>{cancel}</Button></AlertDialog.Cancel>
          <AlertDialog.Action>
            <Button highContrast disabled={disabled || busy} onClick={confirm}>{busy ? progress : action}</Button>
          </AlertDialog.Action>
        </div>
        {showError && <ErrorMessage>{failed}</ErrorMessage>}
      </AlertDialog.Content>
    </AlertDialog.Root>
  );
}
