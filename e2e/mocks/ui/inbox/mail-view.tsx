import { type ReactNode, useState } from 'react';

import type { CapturedMail } from '../../mail/store';
import { Attributes } from '../components/attributes';
import { Choice } from '../components/choice';
import { formatDateTime } from '../lib/format';

const BASE_TAG = '<base target="_blank">';
const DOCTYPE_PATTERN = /^\s*<!doctype[^>]*>/i;
const URL_PATTERN = /(https?:\/\/[^\s<>"']*[^\s<>"'.,;:!?)])/gi;
const BODY_VIEWS = [
  { value: 'html', label: 'HTML' },
  { value: 'text', label: 'Text' },
] as const;
type BodyView = (typeof BODY_VIEWS)[number]['value'];

/** Keeps a leading doctype first so the mail renders in the mode it was written for. */
function toSrcdoc(html: string): string {
  const doctype = DOCTYPE_PATTERN.exec(html)?.[0] ?? '';
  return `${doctype}${BASE_TAG}${html.slice(doctype.length)}`;
}

/** Splitting by a pattern with a group puts the links at the odd positions. */
function linkify(text: string): ReactNode[] {
  return text.split(URL_PATTERN).map((part, index) =>
    index % 2 ? (
      <a
        key={index}
        className="inline-link"
        href={part}
        target="_blank"
        rel="noopener"
      >
        {part}
      </a>
    ) : (
      part
    )
  );
}

interface Props {
  mail: CapturedMail;
}

export function MailView({ mail }: Props) {
  const [view, setView] = useState<BodyView>(mail.html ? 'html' : 'text');
  return (
    <>
      <h2 className="text-lg font-semibold">{mail.subject}</h2>
      <Attributes
        values={{
          From: mail.from,
          To: mail.to.join(', '),
          Date: formatDateTime(mail.date),
        }}
      />
      <div className="flex">
        <Choice
          label="Body view"
          options={BODY_VIEWS}
          value={view}
          onChange={setView}
        />
      </div>
      {view === 'html' ? (
        <iframe
          className="h-[70vh] w-full rounded-lg border bg-white"
          title="HTML body"
          sandbox="allow-popups allow-popups-to-escape-sandbox"
          srcDoc={toSrcdoc(mail.html)}
        />
      ) : (
        <pre className="font-sans wrap-anywhere whitespace-pre-wrap">
          {linkify(mail.text)}
        </pre>
      )}
    </>
  );
}
