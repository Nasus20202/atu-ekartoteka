import { QRCodeSVG } from 'qrcode.react';
import { useState } from 'react';

import { TotpCodeField } from '@/components/auth/totp-code-field';
import { Button } from '@/components/ui/button';
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from '@/components/ui/collapsible';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

interface TotpSetupData {
  secret: string;
  provisioningUri: string;
  recoveryCodes: string[];
}

interface TwoFactorEnrollProps {
  setupData: TotpSetupData;
  code: string;
  onCodeChange: (value: string) => void;
  onConfirm: () => void;
  onCancel: () => void;
  busy: boolean;
}

/**
 * The enrollment step: QR code on the left, code entry on the right (stacks
 * vertically on narrow screens).
 */
export function TwoFactorEnroll({
  setupData,
  code,
  onCodeChange,
  onConfirm,
  onCancel,
  busy,
}: TwoFactorEnrollProps) {
  const [showManualKey, setShowManualKey] = useState(false);

  return (
    <div className="flex flex-col items-center gap-6 motion-safe:animate-fade-in sm:flex-row sm:items-start">
      <div className="shrink-0 motion-safe:animate-scale-in">
        <div className="rounded-lg border bg-card p-3 shadow-sm">
          <QRCodeSVG
            value={setupData.provisioningUri}
            size={180}
            bgColor="transparent"
            fgColor="hsl(var(--foreground))"
          />
        </div>
      </div>

      <div className="w-full min-w-0 flex-1 space-y-4">
        <TotpCodeField
          value={code}
          onChange={onCodeChange}
          disabled={busy}
          hint="Zeskanuj kod QR aplikacją uwierzytelniającą, a następnie wprowadź wygenerowany kod."
        />

        <Collapsible open={showManualKey} onOpenChange={setShowManualKey}>
          <CollapsibleTrigger asChild>
            <Button variant="ghost" size="sm" className="h-auto p-0 text-xs">
              {showManualKey ? 'Ukryj klucz ręczny' : 'Pokaż klucz ręczny'}
            </Button>
          </CollapsibleTrigger>
          <CollapsibleContent>
            <div className="space-y-2 pt-2">
              <Label className="text-xs">Klucz ręczny</Label>
              <Input
                readOnly
                value={setupData.secret}
                className="font-mono text-xs"
              />
            </div>
          </CollapsibleContent>
        </Collapsible>

        <div className="flex gap-2">
          <Button onClick={onConfirm} disabled={busy || code.length !== 6}>
            Potwierdź i włącz 2FA
          </Button>
          <Button variant="outline" onClick={onCancel} disabled={busy}>
            Anuluj
          </Button>
        </div>
      </div>
    </div>
  );
}
