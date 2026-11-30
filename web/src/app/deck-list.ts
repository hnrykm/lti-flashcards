import { HttpClient } from '@angular/common/http';
import { Component, OnInit, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { Deck, errorMessage } from './api';
import { Session } from './session';

/** The course's decks. Instructors can add and delete decks. */
@Component({
  selector: 'app-deck-list',
  imports: [FormsModule, RouterLink],
  template: `
    <h1 class="h3 mb-3">Decks</h1>

    @if (error()) {
      <div class="alert alert-danger" role="alert">{{ error() }}</div>
    }

    @if (session.isInstructor()) {
      <form class="d-flex align-items-end gap-2 mb-4" (ngSubmit)="create()">
        <div>
          <label for="new-deck" class="form-label">New deck name</label>
          <input id="new-deck" name="name" class="form-control" maxlength="100" [(ngModel)]="newName" />
        </div>
        <button type="submit" class="btn btn-primary" [disabled]="!newName().trim()">Add deck</button>
      </form>
    }

    @if (loading()) {
      <p role="status">Loading decks…</p>
    } @else if (decks().length === 0) {
      <p>No decks yet.</p>
    } @else {
      <ul class="list-group">
        @for (deck of decks(); track deck.id) {
          <li class="list-group-item d-flex flex-wrap align-items-center gap-2">
            <span class="me-auto">{{ deck.name }}</span>
            <a class="btn btn-primary btn-sm" [routerLink]="['/decks', deck.id, 'study']"
               [attr.aria-label]="'Study ' + deck.name">Study</a>
            <a class="btn btn-outline-secondary btn-sm" [routerLink]="['/decks', deck.id]"
               [attr.aria-label]="'Cards in ' + deck.name">Cards</a>
            @if (session.isInstructor()) {
              <!-- Deleting asks for confirmation on the page, not in a popup. -->
              @if (confirmingId() === deck.id) {
                <button type="button" class="btn btn-danger btn-sm" (click)="remove(deck)">
                  Confirm delete
                </button>
                <button type="button" class="btn btn-link btn-sm" (click)="confirmingId.set(null)">
                  Cancel
                </button>
              } @else {
                <button type="button" class="btn btn-outline-danger btn-sm"
                        [attr.aria-label]="'Delete deck ' + deck.name" (click)="confirmingId.set(deck.id)">
                  Delete
                </button>
              }
            }
          </li>
        }
      </ul>
    }
  `,
})
export class DeckList implements OnInit {
  protected readonly session = inject(Session);
  private readonly http = inject(HttpClient);

  protected readonly decks = signal<Deck[]>([]);
  protected readonly loading = signal(true);
  protected readonly error = signal('');
  protected readonly newName = signal('');
  protected readonly confirmingId = signal<number | null>(null);

  ngOnInit(): void {
    this.http.get<Deck[]>('/api/decks').subscribe({
      next: (decks) => {
        this.decks.set(decks);
        this.loading.set(false);
      },
      error: (err) => {
        this.error.set(errorMessage(err));
        this.loading.set(false);
      },
    });
  }

  protected create(): void {
    this.error.set('');
    this.http.post<Deck>('/api/decks', { name: this.newName() }).subscribe({
      next: (deck) => {
        this.decks.update((decks) => [...decks, deck]);
        this.newName.set('');
      },
      error: (err) => this.error.set(errorMessage(err)),
    });
  }

  protected remove(deck: Deck): void {
    this.error.set('');
    this.http.delete(`/api/decks/${deck.id}`).subscribe({
      next: () => this.decks.update((decks) => decks.filter((d) => d.id !== deck.id)),
      error: (err) => this.error.set(errorMessage(err)),
    });
  }
}
