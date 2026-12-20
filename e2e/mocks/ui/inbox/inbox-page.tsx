import { useParams } from '@tanstack/react-router';
import { useState } from 'react';

import type { CapturedMail } from '../../mail/store';
import { SplitView } from '../components/split-view';
import { Toolbar } from '../components/toolbar';
import { formatDateTime, matchesText } from '../lib/format';
import { useLive } from '../lib/use-live';
import { MailView } from './mail-view';

const NO_SUBJECT = '(no subject)';

export function InboxPage() {
  const { data, online, refresh } = useLive<CapturedMail[]>('mail', '/mail');
  const [filter, setFilter] = useState('');
  const { id: selectedId } = useParams({ strict: false });
  const visible = data?.filter(({ subject, to }) =>
    matchesText([subject, to], filter)
  );
  const selected = data?.find(({ id }) => String(id) === selectedId);

  return (
    <>
      <Toolbar
        title="Inbox"
        online={online}
        filter={{
          label: 'Filter messages',
          placeholder: 'Filter by recipient or subject',
          value: filter,
          onChange: setFilter,
        }}
        clear={{
          url: '/mail',
          question: 'Delete all captured messages?',
          onCleared: refresh,
        }}
      />
      <main className="min-h-0 flex-1 overflow-y-auto">
        <SplitView
          to="/inbox/{-$id}"
          label="Messages"
          detailLabel="Message"
          items={visible}
          selected={selected}
          keyOf={({ id }) => String(id)}
          emptyText={
            data?.length ? 'No messages match the filter.' : 'No mail yet.'
          }
          placeholder="Select a message to read it."
          renderItem={(mail) => (
            <>
              <span className="font-medium">{mail.subject || NO_SUBJECT}</span>
              <span className="text-muted-foreground">
                {mail.to.join(', ')}
              </span>
              <time className="text-muted-foreground" dateTime={mail.date}>
                {formatDateTime(mail.date)}
              </time>
            </>
          )}
        >
          {selected && <MailView key={selected.id} mail={selected} />}
        </SplitView>
      </main>
    </>
  );
}
