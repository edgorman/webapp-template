import createClient from 'openapi-fetch'
import type { components, paths } from '../gen/schema'

type Schemas = components['schemas']

export type User = Schemas['User']
export type CurrentUser = Schemas['CurrentUser']
export type Note = Schemas['Note']
export type NotePage = Schemas['NotePage']
export type NoteRequest = Schemas['NoteRequest']
export type UpdateCurrentUserRequest = Schemas['UpdateCurrentUserRequest']
export type Visibility = Schemas['Visibility']
export type ListNotesParams = NonNullable<paths['/notes']['get']['parameters']['query']>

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

export function notePath(note: Pick<Note, 'id'>): string {
  return `/note/${encodeURIComponent(note.id)}`
}

export function isAuthor(profile: CurrentUser | null, username: string): boolean {
  return !!profile && !!username && profile.username === username
}

export type AuthHeaders = Record<string, string>

export const SESSION_EXPIRED = 'Your sign-in has expired. Sign in again to carry on.'

export function createApi(baseUrl: string, authHeaders: AuthHeaders, onUnauthorized?: () => void) {
  const client = createClient<paths>({
    baseUrl,
    headers: authHeaders,
    fetch: (request) => globalThis.fetch(request),
  })

  async function ok<T>(result: Promise<{ data?: T; error?: unknown; response: Response }>): Promise<T> {
    const { data, error, response } = await result

    if (response.status === 401 && authHeaders.Authorization) {
      onUnauthorized?.()
      throw new ApiError(401, SESSION_EXPIRED)
    }

    if (!response.ok) {
      const message =
        typeof error === 'object' && error !== null && 'error' in error && typeof error.error === 'string'
          ? error.error
          : undefined
      throw new ApiError(response.status, message ?? `Request failed with ${response.status}`)
    }

    return data as T
  }

  return {
    listNotes: (params?: ListNotesParams) => ok(client.GET('/notes', { params: { query: params } })),
    getNote: (id: string) => ok(client.GET('/notes/{id}', { params: { path: { id } } })),
    createNote: (note: NoteRequest) => ok(client.POST('/notes', { body: note })),
    updateNote: (id: string, note: NoteRequest) =>
      ok(client.PUT('/notes/{id}', { params: { path: { id } }, body: note })),
    deleteNote: (id: string) => ok<void>(client.DELETE('/notes/{id}', { params: { path: { id } } })),

    getUser: (username: string) => ok(client.GET('/users/{username}', { params: { path: { username } } })),
    getCurrentUser: () => ok(client.GET('/users/me')),
    putUser: (user: UpdateCurrentUserRequest) => ok(client.PUT('/users/me', { body: user })),
    deleteUser: () => ok<void>(client.DELETE('/users/me')),
  }
}

export type Api = ReturnType<typeof createApi>
