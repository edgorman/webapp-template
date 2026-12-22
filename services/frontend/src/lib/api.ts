import createClient from 'openapi-fetch'
import type { components, paths } from '../gen/schema'

type Schemas = components['schemas']

export type User = Schemas['User']
export type CurrentUser = Schemas['CurrentUser']
export type UpdateCurrentUserRequest = Schemas['UpdateCurrentUserRequest']

export type Visibility = Schemas['Visibility']
export const visibilityValues: Visibility[] = ['public', 'private']

export type Note = Schemas['Note']
export type NoteRequest = Schemas['NoteRequest']
export type NotePage = Schemas['NotePage']
export type ListNotesParams = NonNullable<paths['/notes']['get']['parameters']['query']>

export function notePath(note: Pick<Note, 'id'>): string {
  return `/note/${encodeURIComponent(note.id)}`
}

export class ApiError extends Error {
  status: number

  constructor(status: number, message: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
  }
}

export function errorMessage(error: unknown, fallback: string): string {
  return error instanceof Error ? error.message : fallback
}

export function isAuthor(profile: CurrentUser | null, username: string): boolean {
  return !!profile && !!username && profile.username === username
}

export const SESSION_EXPIRED = 'Your sign-in has expired. Sign in again to carry on.'

// The API is the site's own /api, which the Worker forwards to the backend, so the session
// cookie rides along by itself (docs/decisions/0004-frontend.md).
export const API_BASE = '/api'

// onUnauthorized ends the session, if there was one, and says whether there was.
export function createApi(baseUrl: string, onUnauthorized?: () => boolean) {
  const client = createClient<paths>({
    baseUrl: new URL(baseUrl, window.location.origin).href,
    fetch: (request) => globalThis.fetch(request),
  })

  async function ok<T>(result: Promise<{ data?: T; error?: unknown; response: Response }>): Promise<T> {
    const { data, error, response } = await result
    const message =
      typeof error === 'object' && error !== null && 'error' in error && typeof error.error === 'string'
        ? error.error
        : undefined

    if (response.status === 401 && onUnauthorized?.()) {
      throw new ApiError(401, SESSION_EXPIRED)
    }
    if (!response.ok) {
      throw new ApiError(response.status, message ?? `Request failed with ${response.status}`)
    }

    return data as T
  }

  return {
    listNotes: (params?: ListNotesParams) => ok(client.GET('/notes', { params: { query: params } })),
    getNote: (id: string) => ok(client.GET('/notes/{id}', { params: { path: { id } } })),
    createNote: (body: NoteRequest) => ok(client.POST('/notes', { body })),
    updateNote: (id: string, body: NoteRequest) =>
      ok(client.PUT('/notes/{id}', { params: { path: { id } }, body })),
    deleteNote: (id: string) => ok<void>(client.DELETE('/notes/{id}', { params: { path: { id } } })),

    createSession: (body: { idToken: string }) => ok(client.POST('/session', { body })),
    deleteSession: () => ok<void>(client.DELETE('/session')),

    getUser: (username: string) => ok(client.GET('/users/{username}', { params: { path: { username } } })),
    getCurrentUser: () => ok(client.GET('/users/me')),
    putUser: (user: UpdateCurrentUserRequest) => ok(client.PUT('/users/me', { body: user })),
    deleteUser: () => ok<void>(client.DELETE('/users/me')),
  }
}

export type Api = ReturnType<typeof createApi>
