import { HttpInterceptorFn } from '@angular/common/http';
import { Injectable, computed, inject, signal } from '@angular/core';
import { tap } from 'rxjs';

/** The parts of the session token's payload the UI shows. */
interface User {
  name: string;
  instructor: boolean;
  exp: number;
}

const STORAGE_KEY = 'flashcards.token';

/**
 * Holds the session token. /lti/launch redirects to /#token=..., so on start
 * we take the token from the address bar. A copy in sessionStorage keeps the
 * user signed in if the page reloads.
 */
@Injectable({ providedIn: 'root' })
export class Session {
  readonly token = signal<string | null>(null);

  /** For display only: the API checks the token's signature and the role. */
  readonly user = computed(() => {
    const token = this.token();
    return token ? decodePayload(token) : null;
  });

  readonly isInstructor = computed(() => this.user()?.instructor ?? false);

  constructor() {
    let token = new URLSearchParams(location.hash.slice(1)).get('token');
    if (token) history.replaceState(null, '', location.pathname);
    // Browsers can block storage inside an LMS iframe, hence the try/catch.
    try {
      if (token) sessionStorage.setItem(STORAGE_KEY, token);
      else token = sessionStorage.getItem(STORAGE_KEY);
    } catch {}
    this.token.set(token);

    const exp = this.user()?.exp ?? 0;
    if (exp * 1000 <= Date.now()) this.clear();
  }

  clear(): void {
    this.token.set(null);
    try {
      sessionStorage.removeItem(STORAGE_KEY);
    } catch {}
  }
}

/** The token is header.payload.signature; the payload is base64url-encoded JSON. */
function decodePayload(token: string): User | null {
  try {
    const base64 = token.split('.')[1].replace(/-/g, '+').replace(/_/g, '/');
    const bytes = Uint8Array.from(atob(base64), (c) => c.charCodeAt(0));
    return JSON.parse(new TextDecoder().decode(bytes));
  } catch {
    return null;
  }
}

/** Adds "Authorization: Bearer <token>" to every request and signs out on a 401. */
export const authInterceptor: HttpInterceptorFn = (req, next) => {
  const session = inject(Session);
  const token = session.token();
  if (token) {
    req = req.clone({ setHeaders: { Authorization: `Bearer ${token}` } });
  }
  return next(req).pipe(
    tap({
      error: (err) => {
        if (err.status === 401) session.clear();
      },
    }),
  );
};
