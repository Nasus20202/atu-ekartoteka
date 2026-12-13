import { APP_NAME, formatDocumentTitle } from '@/lib/shared/document-title';

let routeTitle: string | undefined;
const pageTitles: { id: symbol; title: string }[] = [];

function apply() {
  const title = pageTitles.at(-1)?.title ?? routeTitle;
  document.title = title ? formatDocumentTitle(title) : APP_NAME;
}

/** The title of the matched route; undefined shows the app name alone. */
export function setRouteTitle(title: string | undefined) {
  routeTitle = title;
  apply();
}

/** A title set by what is on screen; it wins until the returned function is called. */
export function pushPageTitle(title: string): () => void {
  const entry = { id: Symbol(title), title };
  pageTitles.push(entry);
  apply();

  return () => {
    const index = pageTitles.findIndex((item) => item.id === entry.id);
    if (index !== -1) pageTitles.splice(index, 1);
    apply();
  };
}
