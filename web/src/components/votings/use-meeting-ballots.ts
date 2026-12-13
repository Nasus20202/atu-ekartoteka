import { useForm, useStore } from '@tanstack/react-form';
import { useState } from 'react';

import { useConfirm } from '@/components/providers/confirm-dialog';
import { useMeetingApartments } from '@/components/votings/use-meeting-apartments';
import type { VoteAnswers, VoteChoice } from '@/lib/voting/types/voting';
import { meetingBallotSchema } from '@/lib/voting/validation/meeting-ballot-schema';
import {
  addMeetingBallot,
  removeMeetingBallot,
} from '@/mutations/voting/meeting-ballots';
import { useRouter } from '@/platform/router';

const SAVE_FAILED = 'Nie udało się zapisać głosu';
const REMOVE_FAILED = 'Nie udało się usunąć głosu';

/** Entering and removing the ballots cast at a meeting. */
export function useMeetingBallots(votingId: string, questionIds: string[]) {
  const router = useRouter();
  const confirm = useConfirm();
  const apartments = useMeetingApartments(votingId);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const form = useForm({
    defaultValues: {
      // Only the id and the label are needed, the list is searched again
      apartment: null as { id: string; label: string } | null,
      answers: {} as Partial<VoteAnswers>,
    },
    validators: { onSubmit: meetingBallotSchema(questionIds) },
    onSubmit: async ({ value }) => {
      await run(
        SAVE_FAILED,
        () =>
          addMeetingBallot({
            votingId,
            apartmentId: value.apartment?.id,
            answers: value.answers,
          }),
        () => form.reset()
      );
    },
  });

  const apartment = useStore(form.store, (state) => state.values.apartment);
  const answers = useStore(form.store, (state) => state.values.answers);
  const complete = useStore(
    form.store,
    (state) => meetingBallotSchema(questionIds).safeParse(state.values).success
  );

  async function run(
    failure: string,
    action: () => Promise<{ ok: boolean; error?: string }>,
    onDone?: () => void
  ) {
    setPending(true);
    setError(null);

    try {
      const result = await action();
      if (!result.ok) {
        setError(result.error || failure);
        return;
      }
      onDone?.();
      await apartments.refresh();
      router.refresh();
    } catch {
      setError(failure);
    } finally {
      setPending(false);
    }
  }

  return {
    apartments,
    apartment,
    answers,
    pending,
    error,
    complete,
    chooseApartment: (id: string) =>
      form.setFieldValue(
        'apartment',
        apartments.options.find((o) => o.id === id) ?? null
      ),
    choose: (questionId: string, choice: VoteChoice) =>
      form.setFieldValue('answers', (current) => ({
        ...current,
        [questionId]: choice,
      })),
    save: () => form.handleSubmit(),
    async remove(apartmentId: string, label: string) {
      const confirmed = await confirm({
        title: 'Usunąć głos z zebrania?',
        description: `Wpisany głos za lokal ${label} zostanie usunięty.`,
        confirmText: 'Usuń głos',
        variant: 'destructive',
      });
      if (!confirmed) return;

      await run(REMOVE_FAILED, () =>
        removeMeetingBallot({ votingId, apartmentId })
      );
    },
  } as const;
}
