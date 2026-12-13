import { useForm, useStore } from '@tanstack/react-form';
import { useState } from 'react';

import {
  type DraftAnswers,
  progressOf,
} from '@/lib/voting/rules/ballot-progress';
import { type BallotAnswers, type VoteChoice } from '@/lib/voting/types/voting';
import { ballotSchema } from '@/lib/voting/validation/ballot-schema';
import { requestVoteConfirmation } from '@/mutations/voting/tenant-votings';

type BallotStage = 'answer' | 'sent';

const FAILURE = 'Coś poszło nie tak. Spróbuj ponownie';

/** The answers for every apartment, kept by the form, and the email step. */
export function useBallot(
  votingId: string,
  apartmentIds: string[],
  questionIds: string[]
) {
  // Several apartments start with one set of answers shared by all of them
  const [shared, setShared] = useState(apartmentIds.length > 1);
  const [stage, setStage] = useState<BallotStage>('answer');
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);

  const form = useForm({
    defaultValues: { answers: {} as DraftAnswers },
    validators: { onSubmit: ballotSchema(apartmentIds, questionIds) },
    onSubmit: async ({ value }) => {
      await sendBallot(value.answers);
    },
  });

  const answers = useStore(form.store, (state) => state.values.answers);
  const canSubmit = ballotSchema(apartmentIds, questionIds).safeParse({
    answers,
  }).success;

  function progress(apartmentId: string) {
    return progressOf(answers[apartmentId] ?? {}, questionIds);
  }

  function choose(apartmentId: string, questionId: string, choice: VoteChoice) {
    form.setFieldValue('answers', (current) => ({
      ...current,
      [apartmentId]: { ...current[apartmentId], [questionId]: choice },
    }));
  }

  function clear(apartmentId: string) {
    form.setFieldValue('answers', (current) => ({
      ...current,
      [apartmentId]: {},
    }));
  }

  function chooseAll(questionId: string, choice: VoteChoice) {
    form.setFieldValue('answers', (current) =>
      Object.fromEntries(
        apartmentIds.map((id) => [id, { ...current[id], [questionId]: choice }])
      )
    );
  }

  function clearAll() {
    form.setFieldValue('answers', () =>
      Object.fromEntries(apartmentIds.map((id) => [id, {}]))
    );
  }

  /** Sharing starts from the first apartment's answers, which then count for all. */
  function changeShared(on: boolean) {
    if (on) {
      form.setFieldValue('answers', (current) => {
        const first = current[apartmentIds[0]] ?? {};
        return Object.fromEntries(apartmentIds.map((id) => [id, first]));
      });
    }
    setShared(on);
  }

  async function sendBallot(picked: DraftAnswers) {
    const complete = apartmentIds.filter(
      (id) => progressOf(picked[id] ?? {}, questionIds) === 'complete'
    );

    setPending(true);
    setError(null);
    setNotice(null);

    try {
      const result = await requestVoteConfirmation({
        votingId,
        answers: Object.fromEntries(
          complete.map((id) => [id, picked[id]])
        ) as BallotAnswers,
      });

      if (!result.ok) {
        setError(result.error || FAILURE);
        return;
      }

      setNotice('Wysłaliśmy link potwierdzający na Twój adres email');
      setStage('sent');
    } catch {
      setError(FAILURE);
    } finally {
      setPending(false);
    }
  }

  function backToAnswers() {
    setError(null);
    setNotice(null);
    setStage('answer');
  }

  return {
    stage,
    answers,
    pending,
    error,
    notice,
    progress,
    canSubmit,
    shared,
    changeShared,
    choose,
    chooseAll,
    clear,
    clearAll,
    sendLink: () => form.handleSubmit(),
    backToAnswers,
  } as const;
}
