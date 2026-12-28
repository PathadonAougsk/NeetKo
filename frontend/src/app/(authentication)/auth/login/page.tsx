'use client'

import Link from 'next/link'
import { useRouter } from 'next/navigation'
import { useState, type SubmitEvent } from 'react'
import AuthCard from '@/components/auth/auth-card'
import AuthField from '@/components/auth/auth-field'
import { getMe } from '@/lib/me'

const WRONG_CREDENTIALS = 'That email or password isn’t right.'

// nextPage returns the page to open after login, taken from ?next=. Anything
// that would leave this site is ignored, so a login link can't redirect elsewhere.
function nextPage(): string {
  const { origin, search } = window.location
  const next = new URLSearchParams(search).get('next')
  if (!next || !URL.canParse(next, origin)) return '/'
  const url = new URL(next, origin)
  return url.origin === origin ? url.href : '/'
}

export default function LoginPage() {
  const router = useRouter()
  const [error, setError] = useState('')
  const wrongCredentials = error === WRONG_CREDENTIALS

  async function handleSubmit(e: SubmitEvent<HTMLFormElement>) {
    e.preventDefault()
    setError('')
    const { email, password } = Object.fromEntries(new FormData(e.currentTarget))
    try {
      const response = await fetch("/api/login", {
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
        router.push(me ? nextPage() : '/auth/login')
      } else if (response.status === 401) {
        setError(WRONG_CREDENTIALS)
      } else {
        setError(await response.text())
      }
    } catch {
      setError('Could not reach the server')
    }
  }

  return (
    <AuthCard
      title="Log in"
      subtitle="Welcome back."
      error={error}
      submitLabel="Log in"
      onSubmit={handleSubmit}
      footer={
        <p className="flex justify-center gap-1.5 text-[18px] leading-[23px] text-[#555]">
          New to NeetKo?
          <Link href="/auth/register" className="font-semibold text-[#5e5757]">Sign up</Link>
        </p>
      }
    >
      <AuthField
        name="email"
        label="Email"
        type="text"
        autoComplete="username"
        autoCapitalize="none"
        required
        invalid={wrongCredentials}
        placeholder="you@example.com"
      />
      <AuthField
        name="password"
        label="Password"
        type="password"
        autoComplete="current-password"
        required
        invalid={wrongCredentials}
        placeholder="Your password"
        // TODO: link to the password reset page once it exists
        labelAside={<a>Forgot password?</a>}
      />
    </AuthCard>
  )
}
