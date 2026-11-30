'use client';

import Link from 'next/link';
import { useState } from 'react';

import { LicenseNotices } from '@/components/licenses/license-notices';
import { Button } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { APP_NAME, copyrightLine } from '@/lib/licenses/rules/notices';

/** Copyright line in the footer; opens the licence notices. */
export function AppLicenceButton() {
  const [open, setOpen] = useState(false);

  return (
    <>
      <Button
        type="button"
        variant="link"
        className="h-auto p-0 text-xs font-normal text-muted-foreground/60"
        data-copyright
        onClick={() => setOpen(true)}
      >
        {copyrightLine()}
      </Button>
      <Dialog open={open} onOpenChange={setOpen}>
        <DialogContent className="max-h-[85dvh] overflow-y-auto">
          <DialogHeader>
            <DialogTitle>{APP_NAME}</DialogTitle>
            <DialogDescription>Prawa autorskie i licencje</DialogDescription>
          </DialogHeader>
          <LicenseNotices />
          <div className="pt-2">
            <Link
              href="/licenses"
              className="text-sm text-primary underline underline-offset-4 hover:no-underline"
              onClick={() => setOpen(false)}
            >
              Pełna strona z licencjami
            </Link>
          </div>
        </DialogContent>
      </Dialog>
    </>
  );
}
