import { HttpClient } from '@angular/common/http';
import { Component, OnInit, inject, input, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { Card, Deck, DeckWithCards, errorMessage } from './api';
import { Session } from './session';

/** One deck's cards. Instructors can rename the deck and add, edit and delete cards. */
@Component({
  selector: 'app-deck-view',
  imports: [FormsModule, RouterLink],
  template: `
    <p><a routerLink="/">← All decks</a></p>

    @if (error()) {
      <div class="alert alert-danger" role="alert">{{ error() }}</div>
    }

    @if (loading()) {
      <p role="status">Loading cards…</p>
    } @else if (deck(); as deck) {
      @if (renaming()) {
        <form class="d-flex align-items-end gap-2 mb-3" (ngSubmit)="rename()">
          <div>
            <label for="deck-name" class="form-label">Deck name</label>
            <input id="deck-name" name="name" class="form-control" maxlength="100" [(ngModel)]="deckName" />
          </div>
          <button type="submit" class="btn btn-primary" [disabled]="!deckName().trim()">Save</button>
          <button type="button" class="btn btn-outline-secondary" (click)="renaming.set(false)">Cancel</button>
        </form>
      } @else {
        <div class="d-flex align-items-center gap-2 mb-3">
          <h1 class="h3 mb-0 me-auto">{{ deck.name }}</h1>
          @if (session.isInstructor()) {
            <button type="button" class="btn btn-outline-secondary btn-sm" (click)="startRename()">Rename</button>
          }
          <a class="btn btn-primary btn-sm" [routerLink]="['/decks', deck.id, 'study']">Study</a>
        </div>
      }

      @if (session.isInstructor()) {
        <form class="card card-body mb-4" (ngSubmit)="add()">
          <h2 class="h6">Add a card</h2>
          <label for="new-front" class="form-label">Front</label>
          <textarea id="new-front" name="front" class="form-control mb-2" maxlength="1000"
                    [(ngModel)]="newFront"></textarea>
          <label for="new-back" class="form-label">Back</label>
          <textarea id="new-back" name="back" class="form-control mb-2" maxlength="1000"
                    [(ngModel)]="newBack"></textarea>
          <div>
            <button type="submit" class="btn btn-primary" [disabled]="!newFront().trim() || !newBack().trim()">
              Add card
            </button>
          </div>
        </form>
      }

      @if (cards().length === 0) {
        <p>This deck has no cards yet.</p>
      } @else {
        <ul class="list-group">
          @for (card of cards(); track card.id; let i = $index) {
            <li class="list-group-item">
              @if (editingId() === card.id) {
                <form (ngSubmit)="save(card)">
                  <label [for]="'front-' + card.id" class="form-label">Front</label>
                  <textarea [id]="'front-' + card.id" name="front" class="form-control mb-2" maxlength="1000"
                            [(ngModel)]="editFront"></textarea>
                  <label [for]="'back-' + card.id" class="form-label">Back</label>
                  <textarea [id]="'back-' + card.id" name="back" class="form-control mb-2" maxlength="1000"
                            [(ngModel)]="editBack"></textarea>
                  <button type="submit" class="btn btn-primary btn-sm me-2"
                          [disabled]="!editFront().trim() || !editBack().trim()">Save</button>
                  <button type="button" class="btn btn-outline-secondary btn-sm" (click)="editingId.set(null)">
                    Cancel
                  </button>
                </form>
              } @else {
                <p class="mb-1"><strong>Front:</strong> {{ card.front }}</p>
                <p class="mb-1"><strong>Back:</strong> {{ card.back }}</p>
                @if (session.isInstructor()) {
                  <button type="button" class="btn btn-outline-secondary btn-sm me-2"
                          [attr.aria-label]="'Edit card ' + (i + 1)" (click)="startEdit(card)">Edit</button>
                  @if (confirmingId() === card.id) {
                    <button type="button" class="btn btn-danger btn-sm me-2" (click)="remove(card)">
                      Confirm delete
                    </button>
                    <button type="button" class="btn btn-link btn-sm" (click)="confirmingId.set(null)">Cancel</button>
                  } @else {
                    <button type="button" class="btn btn-outline-danger btn-sm"
                            [attr.aria-label]="'Delete card ' + (i + 1)" (click)="confirmingId.set(card.id)">
                      Delete
                    </button>
                  }
                }
              }
            </li>
          }
        </ul>
      }
    }
  `,
  styles: `p { white-space: pre-wrap; overflow-wrap: anywhere; }`,
})
export class DeckView implements OnInit {
  /** The :id from the URL. */
  readonly id = input.required<string>();

  protected readonly session = inject(Session);
  private readonly http = inject(HttpClient);

  protected readonly deck = signal<Deck | null>(null);
  protected readonly cards = signal<Card[]>([]);
  protected readonly loading = signal(true);
  protected readonly error = signal('');

  protected readonly renaming = signal(false);
  protected readonly deckName = signal('');
  protected readonly newFront = signal('');
  protected readonly newBack = signal('');
  protected readonly editingId = signal<number | null>(null);
  protected readonly editFront = signal('');
  protected readonly editBack = signal('');
  protected readonly confirmingId = signal<number | null>(null);

  ngOnInit(): void {
    this.http.get<DeckWithCards>(`/api/decks/${this.id()}`).subscribe({
      next: ({ cards, ...deck }) => {
        this.deck.set(deck);
        this.cards.set(cards);
        this.loading.set(false);
      },
      error: (err) => {
        this.error.set(errorMessage(err));
        this.loading.set(false);
      },
    });
  }

  protected startRename(): void {
    this.deckName.set(this.deck()?.name ?? '');
    this.renaming.set(true);
  }

  protected rename(): void {
    this.error.set('');
    this.http.put<Deck>(`/api/decks/${this.id()}`, { name: this.deckName() }).subscribe({
      next: (deck) => {
        this.deck.set(deck);
        this.renaming.set(false);
      },
      error: (err) => this.error.set(errorMessage(err)),
    });
  }

  protected add(): void {
    this.error.set('');
    const card = { front: this.newFront(), back: this.newBack() };
    this.http.post<Card>(`/api/decks/${this.id()}/cards`, card).subscribe({
      next: (created) => {
        this.cards.update((cards) => [...cards, created]);
        this.newFront.set('');
        this.newBack.set('');
      },
      error: (err) => this.error.set(errorMessage(err)),
    });
  }

  protected startEdit(card: Card): void {
    this.editFront.set(card.front);
    this.editBack.set(card.back);
    this.confirmingId.set(null);
    this.editingId.set(card.id);
  }

  protected save(card: Card): void {
    this.error.set('');
    const changes = { front: this.editFront(), back: this.editBack() };
    this.http.put<Card>(`/api/cards/${card.id}`, changes).subscribe({
      next: (updated) => {
        this.cards.update((cards) => cards.map((c) => (c.id === updated.id ? updated : c)));
        this.editingId.set(null);
      },
      error: (err) => this.error.set(errorMessage(err)),
    });
  }

  protected remove(card: Card): void {
    this.error.set('');
    this.http.delete(`/api/cards/${card.id}`).subscribe({
      next: () => this.cards.update((cards) => cards.filter((c) => c.id !== card.id)),
      error: (err) => this.error.set(errorMessage(err)),
    });
  }
}
