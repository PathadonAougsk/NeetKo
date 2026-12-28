"use client"

// import type { AuthorNovel } from "@/components/author/author-novel-row"
import { AuthorNovel } from "@/components/author/author-novel-row"
import MyNovels from "@/components/author/my-novels"
import { getMyNovels } from "@/lib/me"
import { useRouter } from "next/navigation"
import { useEffect, useState } from "react"

export default function Author() {
  const router = useRouter()
  const [novels, SetNovels] = useState<AuthorNovel[] | Error | undefined>(undefined)
  useEffect(() => {
    async function loadMe() {
      try {
        const body : AuthorNovel[]|null = await getMyNovels()
        if (body === null) {
          router.replace(`/auth/login?next=${encodeURIComponent(window.location.pathname)}`)
          return
        }
        SetNovels(body)
      } catch (error) {
        SetNovels(error instanceof Error ? error : new Error("Could not load novels"))
      }
    }
    loadMe()
  }, [router])

  return (
    <main className="mx-auto mt-[clamp(24px,5vw,72px)] w-full max-w-[1358px] bg-white p-[clamp(16px,4vw,56px)] shadow-[0_4px_9px_rgba(0,0,0,0.25)]">
      <MyNovels novels={novels}></MyNovels>
    </main>
  )
}
