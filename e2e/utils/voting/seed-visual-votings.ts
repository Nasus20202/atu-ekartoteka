/**
 * Votings for the visual regression database, with fixed ids and dates: a
 * draft with a vote from a meeting, an active one in which one of the two
 * apartments of the multi-apartment tenant has voted, and a closed one.
 */

import { createHash } from 'crypto';
import type * as pg from 'pg';

import { VISUAL_EMAIL } from '../accounts/test-credentials';
import { loadSql } from '../db/load-sql';

/** The server stores only the SHA-256 of a confirmation link token. */
const sha256Hex = (token: string) =>
  createHash('sha256').update(token).digest('hex');

export const VISUAL_VOTING_ACTIVE = 'visual-voting-active';
export const VISUAL_VOTING_RESULTS = 'visual-voting-results';
export const VISUAL_VOTING_DRAFT = 'visual-voting-draft';
// 43 characters, like a real token; the link is valid far past the fixed "now"
export const VISUAL_CONFIRM_TOKEN =
  'visual-vote-confirmation-token-0123456789ab';
const CONFIRMATION_EXPIRES_AT = '2099-01-01T00:00:00Z';

type Choice = 'FOR' | 'AGAINST' | 'ABSTAIN';

interface VisualVoting {
  id: string;
  title: string;
  description: string | null;
  status: 'DRAFT' | 'ACTIVE' | 'CLOSED';
  endsAt: string | null;
  createdAt: string;
  questions: string[];
}

const VOTINGS: VisualVoting[] = [
  {
    id: VISUAL_VOTING_ACTIVE,
    title: 'Uchwała w sprawie remontu dachu',
    description:
      'Głosowanie nad zakresem i wykonawcą remontu dachu budynku przy ul. Testowej.',
    status: 'ACTIVE',
    endsAt: '2025-01-31T11:00:00Z',
    createdAt: '2024-12-03T09:00:00Z',
    questions: [
      'Czy wyrażasz zgodę na remont dachu w 2025 roku?',
      'Czy wybieramy firmę Dachy-Test jako wykonawcę?',
    ],
  },
  {
    id: VISUAL_VOTING_RESULTS,
    title: 'Uchwała w sprawie funduszu remontowego',
    description: null,
    status: 'CLOSED',
    endsAt: null,
    createdAt: '2024-11-20T09:00:00Z',
    questions: [
      'Czy podnosimy stawkę funduszu remontowego o 0,50 zł za m²?',
      'Czy przeznaczamy nadwyżkę na remont klatek schodowych?',
    ],
  },
  {
    id: VISUAL_VOTING_DRAFT,
    title: 'Uchwała w sprawie monitoringu',
    description: 'Projekt do konsultacji z zarządem.',
    status: 'DRAFT',
    endsAt: null,
    createdAt: '2024-12-10T09:00:00Z',
    questions: ['Czy instalujemy kamery przy wejściach do budynku?'],
  },
];

// Answers per apartment number of the test HOA, for the results voting
const RESULT_ANSWERS: Record<string, Choice[]> = {
  '1': ['FOR', 'FOR'],
  '5': ['FOR', 'AGAINST'],
  '6': ['AGAINST', 'ABSTAIN'],
};
const ACTIVE_ANSWERS: Record<string, Choice[]> = { '5': ['FOR', 'FOR'] };
const DRAFT_ANSWERS: Record<string, Choice[]> = { '1': ['FOR'] };

const BALLOT_TIME = '2024-12-05T10:00:00Z';

async function seedBallots(
  client: pg.Client,
  voting: VisualVoting,
  answers: Record<string, Choice[]>,
  apartments: { id: string; userId: string; number: string }[],
  // A vote cast at a meeting has no user
  fromMeeting = false
) {
  for (const apartment of apartments) {
    const choices = answers[apartment.number];
    if (!choices) continue;

    const ballotId = `${voting.id}-ballot-${apartment.number}`;
    await client.query(loadSql('insert-voting-ballot.sql'), [
      ballotId,
      voting.id,
      apartment.id,
      fromMeeting ? null : apartment.userId,
      BALLOT_TIME,
    ]);
    for (const [index, choice] of choices.entries()) {
      await client.query(loadSql('insert-voting-vote.sql'), [
        `${ballotId}-${index}`,
        ballotId,
        `${voting.id}-q${index}`,
        choice,
      ]);
    }
  }
}

/** A submitted ballot of the single-apartment visual user, waiting for its link. */
async function seedConfirmation(
  client: pg.Client,
  apartments: { id: string; userId: string }[]
) {
  const { rows } = await client.query<{ id: string }>(
    loadSql('select-user-id-by-email.sql'),
    [VISUAL_EMAIL]
  );
  const userId = rows[0].id;
  const answers = Object.fromEntries(
    apartments
      .filter((apartment) => apartment.userId === userId)
      .map((apartment) => [
        apartment.id,
        {
          [`${VISUAL_VOTING_ACTIVE}-q0`]: 'FOR',
          [`${VISUAL_VOTING_ACTIVE}-q1`]: 'AGAINST',
        },
      ])
  );

  await client.query(loadSql('insert-voting-confirmation.sql'), [
    `${VISUAL_VOTING_ACTIVE}-confirmation`,
    VISUAL_VOTING_ACTIVE,
    userId,
    sha256Hex(VISUAL_CONFIRM_TOKEN),
    JSON.stringify(answers),
    CONFIRMATION_EXPIRES_AT,
    VOTINGS[0].createdAt,
  ]);
}

export async function seedVisualVotings(client: pg.Client, hoaId: string) {
  const apartments = (
    await client.query<{ id: string; userId: string; number: string }>(
      loadSql('select-voter-apartments.sql'),
      [hoaId]
    )
  ).rows;

  for (const voting of VOTINGS) {
    await client.query(loadSql('insert-voting.sql'), [
      voting.id,
      hoaId,
      voting.title,
      voting.description,
      voting.status,
      voting.endsAt,
      voting.createdAt,
    ]);
    for (const [index, text] of voting.questions.entries()) {
      await client.query(loadSql('insert-voting-question.sql'), [
        `${voting.id}-q${index}`,
        voting.id,
        index,
        text,
      ]);
    }
  }

  await seedConfirmation(client, apartments);
  await seedBallots(client, VOTINGS[1], RESULT_ANSWERS, apartments);
  await seedBallots(client, VOTINGS[0], ACTIVE_ANSWERS, apartments);
  await seedBallots(client, VOTINGS[2], DRAFT_ANSWERS, apartments, true);
}
