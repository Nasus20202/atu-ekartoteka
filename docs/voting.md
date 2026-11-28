# Voting (Głosowania)

Administrators run votes of the owners of one association. Each owner answers
from the dashboard and confirms the vote with a link sent to their email.

## How a voting works

A voting belongs to exactly one association and holds one to twenty questions.
Every question is answered **Za**, **Przeciw** or **Wstrzymał(a) się**. An
administrator can block abstaining for a whole voting; owners then choose only
**Za** or **Przeciw**, and the results list those two.

| Status     | Polish label   | Who sees it | What happens                                         |
| ---------- | -------------- | ----------- | ---------------------------------------------------- |
| `DRAFT`    | Wersja robocza | admins only | can be edited or deleted; meeting votes are entered  |
| `ACTIVE`   | Aktywne        | owners      | owners vote; questions can no longer change          |
| `CLOSED`   | Zakończone     | owners      | no more votes; owners see that it ended, not results |
| `ARCHIVED` | Zarchiwizowane | admins only | hidden from owners                                   |

The allowed moves are draft → active → closed → archived, and active →
archived. An optional **deadline** (Termin zakończenia) stops accepting votes at
that moment; the voting stays active until an admin moves it on.

Only administrators see results. Owners see the state of a voting and the
answers given for their own apartments.

### How results are counted

Votes are weighted by the **udział** of each apartment (`shareRatio` from the
import), as article 23 section 2 of the act on apartment ownership (ustawa o
własności lokali) requires. For every answer the results show the summed
udział of the apartments that chose it as a percent of the udział of **all**
active apartments in the association, and the number of those apartments.
Two owners voting **Za** are therefore not 100%, but the sum of their udziały.

A question is **Przyjęta** only when **Za** has strictly more than 50% of the
udział of all apartments; exactly 50% does not pass, and apartments that did
not vote count against it. Above the questions the page says how many are
carried. Votes are final, so a question that already has a majority shows
**Przyjęta** while the voting runs, one that can no longer get one (the
udział of the apartments that have not voted is too small) shows
**Nieprzyjęta**, and the rest are **W toku** until the voting ends. Apartments with no udział in the import weigh nothing, and the results
say how many there are, so check the import if that number is not zero.

## For administrators

1. Open **Głosowania** in the admin menu and choose **Nowe głosowanie**. The
   list can be shown as cards or a table, narrowed to an association or a
   status, and sorted.
2. Pick the association (type to narrow the list), write a title and the
   questions, and optionally set a deadline in the calendar; a day without a
   chosen time ends at 23:59. Tick **Zablokuj odpowiedź „Wstrzymał(a) się”**
   under the questions if owners must decide. Save: the voting is a draft nobody
   else can see.
3. If owners voted at a meeting, enter those votes on the draft under **Głosy z
   zebrania**: choose the apartment (search by address, number or owner), answer
   every question and **Zapisz głos**. Any active apartment can be entered, also
   one without an account. A wrong entry can be removed until you publish. While
   a draft has such votes, its association, questions and abstaining option
   cannot be changed.
4. Choose **Opublikuj**. Owners now see it on their dashboard and the other
   apartments can vote online.
5. Choose **Powiadom użytkowników** to email selected owners a link. The list
   shows each account with its apartments and their owners. Owners with
   an apartment that has not voted are preselected, so you can use it as a
   reminder.
6. Follow the turnout (by apartments and by udział) and the answers on the
   voting page. **Oddane głosy** lists every apartment with its owner (as recorded by the import, which an account cannot change), its udział and
   their answers, plus the voter's email for online votes; votes entered after
   a meeting are marked **Z zebrania**.
7. Choose **Zakończ głosowanie** to stop accepting votes, then **Zarchiwizuj**
   when it is done.

Votes are not secret: administrators see who voted what. Owners never do.

## For owners

An owner with an approved account sees a **Głosowania** link in the menu. A red
bell with a number means that many open votings still wait for their vote. The
dashboard has a card with the active votings. A closed voting leaves the
dashboard and stays under **Głosowania**.

1. Open the voting and answer every question. An owner of several apartments in
   the association can give **the same answers for all apartments** (the
   default, tick box **Te same odpowiedzi dla wszystkich lokali**) or untick it
   and answer each apartment separately; some can then be left empty and voted
   later. A partly answered apartment has to be finished or cleared. Every
   apartment is shown with its udział, and so are the answers already given.
2. Choose **Dalej** and open the link sent to the account's email. The email and
   the page behind the link list the answers per apartment. Tick the
   declaration (you own the apartments, you vote in person, you know the
   content of the voting, and you acknowledge that votes are open to the
   administrator and final), then choose **Potwierdź i zagłosuj** to cast the
   votes. Without the declaration the votes are not accepted. Open the link while signed in as the same
   account, in any browser.
3. A confirmed vote is final. A vote cast at a meeting and entered by the
   administrator is shown on the voting page.

The link expires after 15 minutes and works once. Opening it does not vote, so
mail scanners that fetch links are harmless, and only the account it was sent to
can use it. A new link can be requested once per five minutes, the same limit
as the email verification link. SMTP must be configured (see
[Configuration](configuration.md)); without it the link is only written to the
development log.

## Legal notes

The rules follow art. 23 of the act on apartment ownership (ustawa o własności
lokali), but this is not legal advice; have the statutes of your association
and the way you collect votes checked by a lawyer.

- Votes are collected individually by the administrator (art. 23 ust. 1) and
  counted by udział (ust. 2). A vote needs the emailed link and the owner's
  declaration, so there is evidence of who voted and that they meant to.
- **Not covered:** art. 23 ust. 3 says every owner should be told the content
  of a resolution passed with individually collected votes **in writing**. The
  application does not send that notice; do it outside the application.
- **Not covered:** an apartment has one owner in the application. For an
  apartment in co-ownership, a vote counted one owner one vote needs a written
  power of attorney (ust. 2b), and the votes of co-owners are entered by the
  owner recorded in the import.
- The results warn when the udziały of the association do not add up to 1,
  because owners with at least 1/5 of the udziały can then demand one vote per
  owner (ust. 2a); that count is not available in the application.
- The privacy policy template lists the voting as a purpose of processing.
  Choose its legal basis (the template asks for it) and mention that votes are
  open to the administrator.

## Developer notes

- Domain code is in `src/lib/voting/`, Server Actions in `src/actions/voting/`,
  components in `src/components/votings/`, pages under `src/app/admin/votings`
  and `src/app/dashboard/votings`.
- One ballot is stored per voting and apartment; a unique key in the database
  stops a second vote even for two parallel requests. A ballot without a user
  was entered after a meeting.
- Run the browser flow with
  `pnpm exec playwright test --project=chromium-integrations voting`.
- Metrics are recorded through
  `src/lib/platform/opentelemetry/voting-metrics.ts` (`ekartoteka.voting.*`) by
  the use cases and by the confirmation page loader
  (`src/app/dashboard/votings/confirm/[token]/vote-confirmation-loader.tsx`);
  the Voting row of `grafana/dashboards/ekartoteka.json` shows them. Add a
  label value only from a closed set, never an id.
- The emailed link is checked by `src/lib/voting/use-cases/resolve-vote-link.ts`,
  shared by the confirmation page (read-only) and `confirmVote`, which also
  removes expired or unreadable links.
- The behaviour is specified in `openspec/specs/voting/spec.md`; the metrics in
  `openspec/specs/observability/spec.md`.
