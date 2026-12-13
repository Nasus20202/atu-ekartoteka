import { useForm, useStore } from '@tanstack/react-form';
import { useRef, useState } from 'react';

import { toLocalDateTimeInput } from '@/lib/shared/utils/local-date';
import {
  MAX_QUESTIONS,
  VOTING_PATHS,
} from '@/lib/voting/rules/voting-constants';
import { createVoting, updateVoting } from '@/mutations/voting/admin-votings';
import { useRouter } from '@/platform/router';

export interface VotingFormValues {
  votingId?: string;
  hoaId: string;
  title: string;
  description: string;
  endsAt: string | null;
  allowAbstain: boolean;
  questions: string[];
  /** Ballots were entered, so the association and the answers are fixed */
  locked?: boolean;
}

export interface QuestionField {
  key: number;
  text: string;
}

const SAVE_ERROR = 'Nie udało się zapisać głosowania';

export function useVotingForm(initial: VotingFormValues) {
  const router = useRouter();
  const seed = initial.questions.length > 0 ? initial.questions : [''];
  const nextKey = useRef(seed.length);
  const [error, setError] = useState<string | null>(null);

  const form = useForm({
    defaultValues: {
      hoaId: initial.hoaId,
      title: initial.title,
      description: initial.description,
      endsAt: initial.endsAt
        ? toLocalDateTimeInput(new Date(initial.endsAt))
        : '',
      allowAbstain: initial.allowAbstain,
      // `key` identifies a question while the list is edited, not the text
      questions: seed.map((text, key): QuestionField => ({ key, text })),
    },
    onSubmit: async ({ value }) => {
      setError(null);

      try {
        const payload = {
          hoaId: value.hoaId,
          title: value.title,
          description: value.description,
          // The picked value has no zone; the browser's zone is the admin's
          endsAt: value.endsAt ? new Date(value.endsAt).toISOString() : null,
          allowAbstain: value.allowAbstain,
          questions: value.questions.map(({ text }) => ({ text })),
        };
        const result = initial.votingId
          ? await updateVoting({ ...payload, votingId: initial.votingId })
          : await createVoting(payload);

        if (!result.ok) {
          setError(result.error || SAVE_ERROR);
          return;
        }

        router.push(`${VOTING_PATHS.admin}/${result.data.id}`);
        router.refresh();
      } catch {
        setError(SAVE_ERROR);
      }
    },
  });

  const values = useStore(form.store, (state) => state.values);
  const saving = useStore(form.store, (state) => state.isSubmitting);
  const { questions } = values;
  const canAddQuestion = questions.length < MAX_QUESTIONS;

  const indexOf = (key: number) =>
    questions.findIndex((question) => question.key === key);

  function addQuestion() {
    if (!canAddQuestion) return;
    form.pushFieldValue('questions', { key: nextKey.current++, text: '' });
  }

  function changeQuestion(key: number, text: string) {
    const index = indexOf(key);
    if (index < 0) return;
    form.setFieldValue(`questions[${index}].text`, text);
  }

  function removeQuestion(key: number) {
    const index = indexOf(key);
    if (index < 0) return;
    void form.removeFieldValue('questions', index);
  }

  function moveQuestion(key: number, offset: -1 | 1) {
    const from = indexOf(key);
    const to = from + offset;
    if (from < 0 || to < 0 || to >= questions.length) return;
    form.swapFieldValues('questions', from, to);
  }

  return {
    fields: values,
    setHoaId: (value: string) => form.setFieldValue('hoaId', value),
    setTitle: (value: string) => form.setFieldValue('title', value),
    setDescription: (value: string) => form.setFieldValue('description', value),
    setEndsAt: (value: string) => form.setFieldValue('endsAt', value),
    setAllowAbstain: (value: boolean) =>
      form.setFieldValue('allowAbstain', value),
    addQuestion,
    changeQuestion,
    removeQuestion,
    moveQuestion,
    canAddQuestion,
    canRemoveQuestion: questions.length > 1,
    saving,
    error,
    submit: () => form.handleSubmit(),
  } as const;
}
