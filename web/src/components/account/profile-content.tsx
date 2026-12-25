import { ProfileForm } from '@/components/account/profile-form';
import { TwoFactorSection } from '@/components/account/two-factor-section';
import { REVEAL_CLASS } from '@/components/layout/reveal';
import { FormCardSkeleton } from '@/components/skeletons/form-card-skeleton';
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card';
import { useAccount } from '@/platform/guards/use-account';
import { Navigate } from '@/platform/router';

const LOGIN_PATH = '/login';

export function ProfileContent() {
  const { account, error } = useAccount();

  if (error) throw error;
  if (account === undefined) return <FormCardSkeleton />;
  if (account === null) return <Navigate to={LOGIN_PATH} replace />;

  return (
    <div className="space-y-6">
      <Card className={REVEAL_CLASS}>
        <CardHeader>
          <CardTitle>Edytuj profil</CardTitle>
          <CardDescription>
            Zmień swoje imię i nazwisko lub hasło
          </CardDescription>
        </CardHeader>
        <CardContent>
          <ProfileForm
            initialName={account.name}
            authMethod={account.authMethod}
          />
        </CardContent>
      </Card>
      <TwoFactorSection totpStatus={account.totpStatus} />
    </div>
  );
}
