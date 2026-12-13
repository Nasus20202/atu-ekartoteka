/** One printed row of a generated sample printout. */
export interface FixtureRow {
  text: string;
  x?: number;
  size?: number;
}

export type FixturePage = FixtureRow[];

export const FIXTURE_LEFT = 24;
export const FIXTURE_RECIPIENT_X = 148;

export const row = (text: string, x?: number, size?: number): FixtureRow => ({
  text,
  x,
  size,
});
