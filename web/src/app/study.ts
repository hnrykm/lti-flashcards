import { HttpClient } from '@angular/common/http';
import { Component, OnInit, computed, inject, input, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { Card, DeckWithCards, errorMessage } from './api';

/** Study mode: one card at a time, front first. */
@Component({
  selector: 'app-study',
  imports: [RouterLink],
  template: `
    <p><a [routerLink]="['/decks', id()]">← Back to {{ deckName() || 'the deck' }}</a></p>

    @if (error()) {
      <div class="alert alert-danger" role="alert">{{ error() }}</div>
    }

    @if (loading()) {
      <p role="status">Loading cards…</p>
    } @else if (current(); as card) {
      <h1 class="h3 mb-3">Study: {{ deckName() }}</h1>

      <!-- aria-live reads the new text aloud after each flip or move. -->
      <div class="card mb-3" aria-live="polite" aria-atomic="true">
        <div class="card-body text-center py-5">
          <p class="text-body-secondary">Card {{ index() + 1 }} of {{ cards().length }}</p>
          <p class="fs-4 mb-0"><span class="visually-hidden">{{ flipped() ? 'Back' : 'Front' }}: </span>{{ flipped() ? card.back : card.front }}</p>
        </div>
      </div>

      <!-- aria-disabled instead of disabled, so the button keeps keyboard focus at the first or last card. -->
      <div class="d-flex justify-content-center gap-2">
        <button type="button" class="btn btn-outline-secondary" (click)="move(-1)"
                [attr.aria-disabled]="index() === 0">Previous</button>
        <button type="button" class="btn btn-primary" (click)="flipped.set(!flipped())">
          {{ flipped() ? 'Show front' : 'Show back' }}
        </button>
        <button type="button" class="btn btn-outline-secondary" (click)="move(1)"
                [attr.aria-disabled]="index() === cards().length - 1">Next</button>
      </div>
    } @else if (!error()) {
      <p>This deck has no cards to study yet.</p>
    }
  `,
  styles: `
    p { white-space: pre-wrap; overflow-wrap: anywhere; }
    [aria-disabled='true'] { opacity: 0.5; cursor: not-allowed; }
  `,
})
export class Study implements OnInit {
  /** The :id from the URL. */
  readonly id = input.required<string>();

  private readonly http = inject(HttpClient);

  protected readonly deckName = signal('');
  protected readonly cards = signal<Card[]>([]);
  protected readonly index = signal(0);
  protected readonly flipped = signal(false);
  protected readonly loading = signal(true);
  protected readonly error = signal('');
  protected readonly current = computed(() => this.cards()[this.index()]);

  ngOnInit(): void {
    this.http.get<DeckWithCards>(`/api/decks/${this.id()}`).subscribe({
      next: (deck) => {
        this.deckName.set(deck.name);
        this.cards.set(deck.cards);
        this.loading.set(false);
      },
      error: (err) => {
        this.error.set(errorMessage(err));
        this.loading.set(false);
      },
    });
  }

  protected move(step: number): void {
    const next = this.index() + step;
    if (next >= 0 && next < this.cards().length) {
      this.index.set(next);
      this.flipped.set(false);
    }
  }
}
