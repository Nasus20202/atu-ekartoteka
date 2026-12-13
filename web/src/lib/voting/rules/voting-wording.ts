import { formatCountPl } from '@/lib/shared/utils/pluralize';

// After "dla", so in the genitive
const FOR_APARTMENT_FORMS = { one: 'lokalu', few: 'lokali', many: 'lokali' };

/** "Zapisaliśmy Twój głos dla 2 lokali." */
export const savedVoteSentence = (apartments: number) =>
  `Zapisaliśmy Twój głos dla ${formatCountPl(apartments, FOR_APARTMENT_FORMS)}.`;

/** What an owner declares by ticking the box before the votes are cast. */
export const VOTE_DECLARATION =
  'Oświadczam, że jestem właścicielem lokali wskazanych powyżej, że oddaję te głosy osobiście i że znam treść głosowania. Przyjmuję do wiadomości, że głosy są jawne dla administratora, a po potwierdzeniu nie można ich zmienić.';
