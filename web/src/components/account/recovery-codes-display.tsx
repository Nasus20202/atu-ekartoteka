import { Button } from '@/components/ui/button';

interface RecoveryCodesDisplayProps {
  codes: string[];
  onDone: () => void;
}

/** One-time display of recovery codes with a confirmation button. */
export function RecoveryCodesDisplay({
  codes,
  onDone,
}: RecoveryCodesDisplayProps) {
  return (
    <div className="space-y-4 motion-safe:animate-fade-in">
      <p className="text-sm text-muted-foreground">
        Zapisz te kody w bezpiecznym miejscu. Każdy kod można użyć tylko raz.
        Nie będą pokazane ponownie.
      </p>
      <div className="grid grid-cols-2 gap-2 rounded-lg border bg-muted/50 p-4 font-mono text-sm motion-safe:animate-slide-in-bottom">
        {codes.map((code) => (
          <div key={code}>{code}</div>
        ))}
      </div>
      <Button onClick={onDone}>Zapisałem kody</Button>
    </div>
  );
}
