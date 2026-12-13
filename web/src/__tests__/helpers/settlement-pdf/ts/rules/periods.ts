/** A calendar day as it is stored: midnight UTC. */
export const isoToDate = (date: string) => new Date(`${date}T00:00:00.000Z`);

export const dateToIso = (date: Date) => date.toISOString().slice(0, 10);
