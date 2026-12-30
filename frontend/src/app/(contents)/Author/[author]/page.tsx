'use client'
import MyNovels from "@/components/author/my-novels";
import { getNovel, Novel } from "@/lib/me";
import { Suspense, useEffect, useState } from "react";

export default function Author() {
  const [Error, SetError] = useState<string| null>(null)
  const [Novels, SetNovels] = useState<Novel[] | null | undefined>(undefined)
  useEffect(() => {
    const AsyncFetch = (async () => {
      try {
        const MyNovels = await getNovel()
        if (MyNovels == null){SetError("Please log in to see your novels.")}
        SetNovels(MyNovels)
      } catch {
        SetError("Could not load your novels.")
      }
    })
    AsyncFetch()
  }, [])
  return (
    <Suspense>
      <MyNovels novels={Novels ?? null} errors={Error} />
    </Suspense>
  )
}
