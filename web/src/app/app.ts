import { Component, inject } from '@angular/core';
import { RouterOutlet } from '@angular/router';
import { Session } from './session';

@Component({
  selector: 'app-root',
  imports: [RouterOutlet],
  template: `
    <header class="navbar bg-body-tertiary border-bottom mb-4">
      <div class="container">
        <span class="navbar-brand">Flashcards</span>
        @if (session.user(); as user) {
          <span class="navbar-text">
            {{ user.name || 'Signed in' }} ({{ user.instructor ? 'Instructor' : 'Student' }})
          </span>
        }
      </div>
    </header>

    <main class="container pb-5">
      @if (session.token()) {
        <router-outlet />
      } @else {
        <div class="alert alert-info" role="alert">
          Open Flashcards from your course in your learning management system to get started.
        </div>
      }
    </main>
  `,
})
export class App {
  protected readonly session = inject(Session);
}
