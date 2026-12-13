import { useState } from 'react';

import {
  type BallotAnswers,
  type VoteAnswers,
  VoteChoice,
} from '@/lib/voting/types/voting';
import { requestVoteConfirmation } from '@/mutations/voting/tenant-votings';

type BallotStage = 'answer' | 'sent';

const FAILURE = 'Coś poszło nie tak. Spróbuj ponownie';

/** What is picked so far, by apartment id. */
export type DraftAnswers = Record<string, Partial<VoteAnswers>>;
export type ApartmentProgress = 'empty' | 'partial' | 'complete';

export function useBallot(
  votingId: string,
  apartmentIds: string[],
  questionIds: string[]
) {
  // Several apartments start with one set of answers shared by all of them
  const [shared, setShared] = useState(apartmentIds.length > 1);
  const [stage, setStage] = useState<BallotStage>('answer');
  const [answers, setAnswers] = useState<DraftAnswers>({});
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);

  function progress(apartmentId: string): ApartmentProgress {
    const picked = answers[apartmentId] ?? {};
    if (questionIds.every((id) => picked[id] !== undefined)) return 'complete';
    return Object.keys(picked).length > 0 ? 'partial' : 'empty';
  }

  const complete = apartmentIds.filter((id) => progress(id) === 'complete');
  // An unfinished apartment would be left out without the voter noticing
  const canSubmit =
    complete.length > 0 &&
    apartmentIds.every((id) => progress(id) !== 'partial');

  function choose(apartmentId: string, questionId: string, choice: VoteChoice) {
    setAnswers((current) => ({
      ...current,
      [apartmentId]: { ...current[apartmentId], [questionId]: choice },
    }));
  }

  function clear(apartmentId: string) {
    setAnswers((current) => ({ ...current, [apartmentId]: {} }));
  }

  function chooseAll(questionId: string, choice: VoteChoice) {
    setAnswers((current) =>
      Object.fromEntries(
        apartmentIds.map((id) => [id, { ...current[id], [questionId]: choice }])
      )
    );
  }

  function clearAll() {
    setAnswers(Object.fromEntries(apartmentIds.map((id) => [id, {}])));
  }

  /** Sharing starts from the first apartment's answers, which then count for all. */
  function changeShared(on: boolean) {
    if (on) {
      const first = answers[apartmentIds[0]] ?? {};
      setAnswers(Object.fromEntries(apartmentIds.map((id) => [id, first])));
    }
    setShared(on);
  }

  async function sendLink() {
    setPending(true);
    setError(null);
    setNotice(null);

    try {
      const result = await requestVoteConfirmation({
        votingId,
        answers: Object.fromEntries(
          complete.map((id) => [id, answers[id]])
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
    sendLink,
    backToAnswers,
  } as const;
}
