'use client'

import Link from 'next/link'
import type { SubmitEvent } from 'react'

export default function LoginPage() {
  function handleSubmit(e: SubmitEvent<HTMLFormElement>) {
    e.preventDefault()
    const { email, password } = Object.fromEntries(new FormData(e.currentTarget))
    // TODO: fetch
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
        <button type="submit" className="cursor-pointer rounded border p-2">Login</button>
      </form>
      <p className="mt-4">
        No account? <Link href="/auth/register" className="underline">Register</Link>
      </p>
    </main>
  )
}
