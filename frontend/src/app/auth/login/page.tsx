'use client'

import Link from 'next/link'
import { useRouter } from 'next/navigation'
import { useState, type SubmitEvent } from 'react'
import { getMe } from '@/lib/me'

export default function LoginPage() {
  const router = useRouter()
  const [error, setError] = useState('')

  async function handleSubmit(e: SubmitEvent<HTMLFormElement>) {
    e.preventDefault()
    setError('')
    const { email, password } = Object.fromEntries(new FormData(e.currentTarget))
    try {
      const response = await fetch("http://localhost:8080/login", {
        credentials: "include",
        method: "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({
          "email": email,
          "password": password
        })
      });

      if (response.ok) {
        const me = await getMe()
        router.push(me ? `/${me.id}` : '/auth/login')
      } else {
        setError(await response.text())
      }
    } catch {
      setError('Could not reach the server')
    }
  }

  return (
    <main className="mx-auto w-full max-w-sm p-8">
      <h1 className="mb-4 text-2xl font-bold">Login</h1>
      <form onSubmit={handleSubmit} className="flex flex-col gap-4">
        <label className="flex flex-col gap-1">
          Email
          <input name="email" type="email" autoComplete="email" required className="rounded border p-2" />
        </label>
        <label className="flex flex-col gap-1">
          Password
          <input name="password" type="password" autoComplete="current-password" required className="rounded border p-2" />
        </label>
        {error && <p role="alert" className="text-red-600">{error}</p>}
        <button type="submit" className="cursor-pointer rounded border p-2">Login</button>
      </form>
      <p className="mt-4">
        No account? <Link href="/auth/register" className="underline">Register</Link>
      </p>
    </main>
  )
}
