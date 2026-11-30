import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { inject, provideAppInitializer } from '@angular/core';
import { bootstrapApplication } from '@angular/platform-browser';
import { provideRouter, withComponentInputBinding } from '@angular/router';
import { App } from './app/app';
import { DeckList } from './app/deck-list';
import { DeckView } from './app/deck-view';
import { Session, authInterceptor } from './app/session';
import { Study } from './app/study';

bootstrapApplication(App, {
  providers: [
    // Read the launch token from the URL before the router starts.
    provideAppInitializer(() => {
      inject(Session);
    }),
    // withComponentInputBinding passes route parameters like :id to component inputs.
    provideRouter(
      [
        { path: '', component: DeckList, title: 'Decks · Flashcards' },
        { path: 'decks/:id', component: DeckView, title: 'Deck · Flashcards' },
        { path: 'decks/:id/study', component: Study, title: 'Study · Flashcards' },
        { path: '**', redirectTo: '' },
      ],
      withComponentInputBinding(),
    ),
    provideHttpClient(withInterceptors([authInterceptor])),
  ],
}).catch((err) => console.error(err));
