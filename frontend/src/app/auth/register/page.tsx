'use client'

import Link from 'next/link'
import { useRouter } from 'next/navigation'
import { useState, type SubmitEvent } from 'react'
import AuthCard from '@/components/auth/auth-card'
import AuthField from '@/components/auth/auth-field'
import { getMe } from '@/lib/me'

export default function RegisterPage() {
  const router = useRouter()
  const [error, setError] = useState('')
  const usernameTaken = /username/i.test(error)
  const emailTaken = /email/i.test(error)

  async function handleSubmit(e: SubmitEvent<HTMLFormElement>) {
    e.preventDefault()
    setError('')
    const { username, email, password } = Object.fromEntries(new FormData(e.currentTarget))
    try {
      const response = await fetch("http://localhost:8080/register", {
        credentials: "include",
        method: "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({
          "email": email,
          "username": username,
          "password": password
        },
        )
      },
      );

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
    <AuthCard
      title="Sign up"
      subtitle="Well.. Well.. look who we got here."
      error={error}
      submitLabel="Create account"
      onSubmit={handleSubmit}
      dense
      footer={
        <>
          <p className="text-center text-[16px] leading-6 text-[#6b6b6b]">
            By signing up, you agree to the Terms and Privacy Policy.
          </p>
          <p className="flex flex-wrap justify-center gap-x-1.5 text-[18px] leading-[23px] text-[#555]">
            Already have an account?
            <Link href="/auth/login" className="font-semibold text-[#5e5757]">Log in</Link>
          </p>
        </>
      }
    >
      <AuthField
        name="username"
        label="Username"
        type="text"
        autoComplete="username"
        autoCapitalize="none"
        required
        invalid={usernameTaken}
        placeholder="Pick a username"
      />
      <AuthField
        name="email"
        label="Email"
        type="email"
        autoComplete="email"
        required
        invalid={emailTaken}
        placeholder="you@example.com"
      />
      <AuthField
        name="password"
        label="Password"
        type="password"
        autoComplete="new-password"
        required
        minLength={8}
        placeholder="Make a password"
        hint="At least 8 characters"
      />
    </AuthCard>
  )
}
