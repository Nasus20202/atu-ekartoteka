import { BoundedStore } from '../bounded-store';

export interface CapturedMail {
  id: number;
  to: string[];
  from: string;
  subject: string;
  html: string;
  text: string;
  date: string;
}

export type NewMail = Omit<CapturedMail, 'id'>;

export const mailStore = new BoundedStore<CapturedMail>();
let lastId = 0;

const sentTo = (to?: string) => {
  const wanted = to?.trim().toLowerCase();
  return (mail: CapturedMail) => !wanted || mail.to.includes(wanted);
};

export function addMail(mail: NewMail): void {
  lastId += 1;
  mailStore.add({ id: lastId, ...mail });
}

/** Newest first. */
export function listMail(to?: string): CapturedMail[] {
  return mailStore.newestFirst().filter(sentTo(to));
}

export function clearMail(to?: string): void {
  mailStore.remove(sentTo(to));
}
