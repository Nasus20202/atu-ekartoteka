import { Children, type ReactNode } from 'react';
import Markdown, { type Components } from 'react-markdown';

import { PLACEHOLDER_PATTERN } from '@/lib/privacy/rules/placeholders';
import { cn } from '@/lib/shared/utils';

interface PolicyTextProps {
  text: string;
  /** Marks `[[…]]` fields so an editor sees what is still to fill in. */
  highlightPlaceholders?: boolean;
  className?: string;
}

const HEADING_CLASSES = {
  1: 'text-2xl font-semibold tracking-tight',
  2: 'mt-8 text-lg font-semibold tracking-tight first:mt-0',
  3: 'mt-6 font-semibold first:mt-0',
} as const;
const LIST_CLASSES = 'space-y-1.5 pl-6';
const LINK_CLASSES =
  'rounded-sm text-primary underline underline-offset-4 hover:text-primary/80 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring';
const PLACEHOLDER_SPLIT = new RegExp(`(${PLACEHOLDER_PATTERN.source})`);
const EXTERNAL_HREF = /^(https?:|mailto:)/i;
// A single leading slash: `//host` and `/\host` leave the site.
const LOCAL_HREF = /^\/(?![/\\])/;

function highlightText(text: string): ReactNode {
  return text.split(PLACEHOLDER_SPLIT).map((part, index) =>
    PLACEHOLDER_PATTERN.test(part) ? (
      <mark
        key={index}
        className="rounded-sm bg-yellow-200 px-0.5 text-yellow-950 dark:bg-yellow-900 dark:text-yellow-100"
      >
        {part}
      </mark>
    ) : (
      part
    )
  );
}

/** Marks placeholders in the text children of an element; other children pass through. */
function markPlaceholders(children: ReactNode): ReactNode {
  return Children.map(children, (child) =>
    typeof child === 'string' ? highlightText(child) : child
  );
}

function createComponents(highlight: boolean): Components {
  const text = (children: ReactNode) =>
    highlight ? markPlaceholders(children) : children;

  return {
    h1: ({ children }) => (
      <h1 className={HEADING_CLASSES[1]}>{text(children)}</h1>
    ),
    h2: ({ children }) => (
      <h2 className={HEADING_CLASSES[2]}>{text(children)}</h2>
    ),
    h3: ({ children }) => (
      <h3 className={HEADING_CLASSES[3]}>{text(children)}</h3>
    ),
    p: ({ children }) => <p>{text(children)}</p>,
    ul: ({ children }) => (
      <ul className={`${LIST_CLASSES} list-disc`}>{children}</ul>
    ),
    ol: ({ children }) => (
      <ol className={`${LIST_CLASSES} list-decimal`}>{children}</ol>
    ),
    li: ({ children }) => <li>{text(children)}</li>,
    strong: ({ children }) => <strong>{text(children)}</strong>,
    a: ({ href = '', children }) => {
      if (EXTERNAL_HREF.test(href)) {
        return (
          <a
            href={href}
            className={LINK_CLASSES}
            target="_blank"
            rel="noopener noreferrer"
          >
            {text(children)}
          </a>
        );
      }
      // Unsafe targets (`javascript:`, `//host`) keep their label, not the link.
      if (LOCAL_HREF.test(href)) {
        return (
          <a href={href} className={LINK_CLASSES}>
            {text(children)}
          </a>
        );
      }
      return <>{text(children)}</>;
    },
  };
}

const PLAIN_COMPONENTS = createComponents(false);
const HIGHLIGHTED_COMPONENTS = createComponents(true);

/**
 * Renders policy Markdown as React elements. Raw HTML is not parsed (react-markdown
 * shows it as text), and only http(s), mailto and single-slash local links become links.
 */
export function PolicyText({
  text,
  highlightPlaceholders = false,
  className,
}: PolicyTextProps) {
  return (
    <div className={cn('space-y-4 text-sm leading-7 sm:text-base', className)}>
      <Markdown
        components={
          highlightPlaceholders ? HIGHLIGHTED_COMPONENTS : PLAIN_COMPONENTS
        }
      >
        {text}
      </Markdown>
    </div>
  );
}
