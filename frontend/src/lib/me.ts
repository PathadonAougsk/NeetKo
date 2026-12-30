export type Novel = {
  id: string,
  author_id: string,
  title: string,
  description: string,
  cover_url: string,
  created_at: Date,
  status: string,
  details: any,
  tags?: Tag[], // only sent for your own novels
  deleted_at?: string | null
}

export type Tag = {
  id: string,
  title: string,
  nsfw: boolean
}

export type Me = {
  id: string
  username: string
  email: string
  avatar: string
  bio: string
  role: string
}

export async function getMe(): Promise<Me | null> {
  const response = await fetch("/api/me", { credentials: 'include' })
  if (response.status === 401) return null
  if (!response.ok) throw new Error('Could not load user')
  return response.json()
}

export async function getNovel(): Promise<Novel[] | null> {
  const response = await fetch("/api/me/novel", {credentials: 'include'})
  if (response.status === 401) return null
  if (!response.ok) throw new Error('Could not load user')
  return response.json()
}

// getTags returns every tag, or null if the user is not logged in.
export async function getTags(): Promise<Tag[] | null> {
  const response = await fetch("/api/tag", { credentials: 'include' })
  if (response.status === 401) return null
  if (!response.ok) throw new Error('Could not load tags')
  return response.json()
}

// getCover returns the cover address of the novel with exactly this title, or
// null if there is no such novel or it has no cover.
export async function getCover(title: string): Promise<string | null> {
  if (!title.trim()) return null
  const response = await fetch(`/api/novel/search?title=${encodeURIComponent(title)}`)
  if (!response.ok) throw new Error('Could not load cover')
  // The search also finds titles that only contain this one.
  const novels: Novel[] = await response.json()
  return novels.find((novel) => novel.title === title)?.cover_url || null
}
