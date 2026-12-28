import { AuthorNovel } from "@/components/author/author-novel-row"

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

export async function getMyNovels(): Promise<AuthorNovel[] | null>{
  const response = await fetch("/api/me/novel", { credentials: 'include' })
   if (response.status === 401) return null
   if (!response.ok) throw new Error('Could not load user')
   return response.json()
}
