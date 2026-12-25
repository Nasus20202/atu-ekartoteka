import { useState } from 'react';

import { RecoveryCodesDisplay } from '@/components/account/recovery-codes-display';
import { TwoFactorEnroll } from '@/components/account/two-factor-enroll';
import { useTwoFactor } from '@/components/account/use-two-factor';
import { TotpCodeField } from '@/components/auth/totp-code-field';
import { AnimatedAlert } from '@/components/ui/animated-alert';
import { Button } from '@/components/ui/button';
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card';

interface TwoFactorSectionProps {
  totpStatus: 'DISABLED' | 'PENDING' | 'ENABLED';
}

type View = 'idle' | 'confirm' | 'recovery-codes' | 'disable' | 'regenerate';

interface SetupData {
  secret: string;
  provisioningUri: string;
  recoveryCodes: string[];
}

/** Account settings section for managing TOTP 2FA. */
export function TwoFactorSection({ totpStatus }: TwoFactorSectionProps) {
  const [view, setView] = useState<View>('idle');
  const [error, setError] = useState('');
  const [code, setCode] = useState('');
  const [setupData, setSetupData] = useState<SetupData | null>(null);
  const [recoveryCodes, setRecoveryCodes] = useState<string[]>([]);
  const { setup, confirm, disable, regenerate } = useTwoFactor();

  const busy =
    setup.isPending ||
    confirm.isPending ||
    disable.isPending ||
    regenerate.isPending;
  const enabled = totpStatus === 'ENABLED';

  function resetToIdle() {
    setView('idle');
    setCode('');
    setError('');
  }

  async function handleSetup() {
    setError('');
    const result = await setup.mutateAsync();
    if (result.ok) {
      setSetupData(result.data);
      setView('confirm');
    } else {
      setError(result.error);
    }
  }

  async function handleConfirm(data: SetupData) {
    setError('');
    const result = await confirm.mutateAsync({
      code,
      recoveryCodes: data.recoveryCodes,
    });
    if (result.ok) {
      setRecoveryCodes(result.data.recoveryCodes);
      setCode('');
      setView('recovery-codes');
    } else {
      setError(result.error);
    }
  }

  async function handleDisable() {
    setError('');
    const result = await disable.mutateAsync(code);
    if (result.ok) {
      resetToIdle();
    } else {
      setError(result.error);
    }
  }

  async function handleRegenerate() {
    setError('');
    const result = await regenerate.mutateAsync(code);
    if (result.ok) {
      setRecoveryCodes(result.data.recoveryCodes);
      setCode('');
      setView('recovery-codes');
    } else {
      setError(result.error);
    }
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>Uwierzytelnianie dwuskładnikowe (2FA)</CardTitle>
        <CardDescription>
          {enabled
            ? 'Twoje konto jest chronione kodem z aplikacji uwierzytelniającej.'
            : 'Dodaj dodatkową warstwę ochrony do swojego konta.'}
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-4">
        <AnimatedAlert show={Boolean(error)} variant="destructive">
          {error}
        </AnimatedAlert>

        {view === 'idle' && !enabled && (
          <Button
            onClick={handleSetup}
            disabled={busy}
            className="h-auto min-h-9 whitespace-normal text-center motion-safe:animate-fade-in"
          >
            Włącz uwierzytelnianie dwuskładnikowe
          </Button>
        )}

        {view === 'idle' && enabled && (
          <div className="flex flex-wrap gap-2 motion-safe:animate-fade-in">
            <Button
              variant="outline"
              onClick={() => setView('disable')}
              disabled={busy}
            >
              Wyłącz 2FA
            </Button>
            <Button
              variant="outline"
              onClick={() => setView('regenerate')}
              disabled={busy}
            >
              Nowe kody odzyskiwania
            </Button>
          </div>
        )}

        {view === 'confirm' && setupData && (
          <TwoFactorEnroll
            setupData={setupData}
            code={code}
            onCodeChange={setCode}
            onConfirm={() => void handleConfirm(setupData)}
            onCancel={resetToIdle}
            busy={busy}
          />
        )}

        {view === 'recovery-codes' && (
          <RecoveryCodesDisplay codes={recoveryCodes} onDone={resetToIdle} />
        )}

        {(view === 'disable' || view === 'regenerate') && (
          <div className="space-y-4 motion-safe:animate-fade-in">
            <TotpCodeField
              value={code}
              onChange={setCode}
              disabled={busy}
              hint={
                view === 'disable'
                  ? 'Wprowadź aktualny kod, aby wyłączyć 2FA.'
                  : 'Wprowadź aktualny kod, aby wygenerować nowe kody odzyskiwania.'
              }
            />
            <div className="flex flex-wrap gap-2">
              <Button
                variant={view === 'disable' ? 'destructive' : 'default'}
                onClick={view === 'disable' ? handleDisable : handleRegenerate}
                disabled={busy || code.length !== 6}
              >
                {view === 'disable' ? 'Wyłącz 2FA' : 'Generuj nowe kody'}
              </Button>
              <Button variant="outline" onClick={resetToIdle} disabled={busy}>
                Anuluj
              </Button>
            </div>
          </div>
        )}
      </CardContent>
    </Card>
  );
}
