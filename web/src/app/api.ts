import { HttpErrorResponse } from '@angular/common/http';

// The shapes the Go API sends back.

export interface Deck {
  id: number;
  name: string;
}

export interface Card {
  id: number;
  front: string;
  back: string;
}

/** GET /api/decks/:id returns the deck with its cards. */
export interface DeckWithCards extends Deck {
  cards: Card[];
}

/** Turns an HTTP error into a sentence to show the user. */
export function errorMessage(err: unknown): string {
  if (err instanceof HttpErrorResponse) {
    if (err.status === 0) return 'Could not reach the server. Check your connection and try again.';
    if (err.status === 401) return 'Your session has expired. Open the tool from your course again.';
    if (err.status === 403) return 'Only instructors can make changes.';
    if (err.status === 404) return 'That deck or card no longer exists.';
    if (typeof err.error?.error === 'string') return err.error.error;
  }
  return 'Something went wrong. Please try again.';
}
