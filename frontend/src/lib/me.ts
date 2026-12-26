export type Me = {
  id: string
  username: string
  email: string
  avatar: string
  bio: string
  role: string
}

// getMe returns the logged-in user, or null if nobody is logged in.
// Call it from client components only: the browser sends the session cookie.
export async function getMe(): Promise<Me | null> {
  const response = await fetch('http://localhost:8080/me', { credentials: 'include' })
  if (response.status === 401) return null
  if (!response.ok) throw new Error('Could not load user')
  return response.json()
}
