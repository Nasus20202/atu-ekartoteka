import { GOOGLE_PATH } from '../constants';
import {
  HTTP_BAD_REQUEST,
  HTTP_FOUND,
  HTTP_NO_CONTENT,
  HTTP_OK,
  notFound,
  readBody,
  type RouteContext,
  sendJson,
} from '../http';
import { createMockLogger } from '../logger';
import { sendPage } from '../ui-routes';
import { authorize, discoveryDocument, exchangeCode, jwks } from './oidc';
import {
  type GoogleIdentity,
  googleState,
  identityForEmail,
  setNextIdentity,
} from './store';

const log = createMockLogger('mock:google');

/** `sub` and `name` may be left out; they are then derived from the email. */
async function queueIdentity({ req, res }: RouteContext): Promise<void> {
  const body = JSON.parse(await readBody(req)) as Partial<GoogleIdentity>;
  if (!body.email) {
    return sendJson(res, HTTP_BAD_REQUEST, { error: 'email required' });
  }
  const derived = identityForEmail(body.email, body.name ?? '');
  const identity = { ...derived, sub: body.sub ?? derived.sub };
  setNextIdentity(identity);
  log.info({ sub: identity.sub, email: identity.email }, 'identity queued');
  res.writeHead(HTTP_NO_CONTENT).end();
}

async function handleIdentity(ctx: RouteContext): Promise<void> {
  const { req, res } = ctx;
  if (req.method === 'POST') return queueIdentity(ctx);
  if (req.method === 'DELETE') {
    setNextIdentity(null);
    res.writeHead(HTTP_NO_CONTENT).end();
    return;
  }
  sendJson(res, HTTP_OK, googleState());
}

async function handleAuthorize({ res, query }: RouteContext): Promise<void> {
  const outcome = authorize(query);
  if (outcome.kind === 'redirect') {
    res.writeHead(HTTP_FOUND, { Location: outcome.location }).end();
    return;
  }
  // The app shows its sign-in form at this address
  if (outcome.kind === 'login-form') return sendPage(res);
  sendJson(res, HTTP_BAD_REQUEST, { error: 'redirect_uri required' });
}

export async function handleGoogle(ctx: RouteContext): Promise<void> {
  const { req, res, route } = ctx;
  // The issuer follows the host the caller used, so it matches inside Docker
  const issuer = `http://${req.headers.host}${GOOGLE_PATH}`;

  if (route === '/.well-known/openid-configuration') {
    return sendJson(res, HTTP_OK, discoveryDocument(issuer, GOOGLE_PATH));
  }
  if (route === '/jwks') return sendJson(res, HTTP_OK, jwks());
  if (route === '/identity') return handleIdentity(ctx);
  if (route === '/authorize') return handleAuthorize(ctx);

  if (route === '/token' && req.method === 'POST') {
    const form = new URLSearchParams(await readBody(req));
    const tokens = exchangeCode(form.get('code'), issuer);
    return sendJson(
      res,
      tokens ? HTTP_OK : HTTP_BAD_REQUEST,
      tokens ?? { error: 'invalid_grant' }
    );
  }

  notFound(res);
}
