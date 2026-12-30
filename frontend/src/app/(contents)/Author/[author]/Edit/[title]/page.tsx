'use client'

import EditNovel from "@/components/author/edit-novel";
import { sourceSerif } from "@/lib/fonts";
import { getNovel, Novel } from "@/lib/me";
import { notFound, useParams } from "next/navigation";
import { Suspense, useEffect, useState } from "react";

export default function EditNovelPage() {
  return (
    <Suspense fallback={<Message />}>
      <EditNovelLoader />
    </Suspense>
  )
}

function Message({ error = "" }: { error?: string }) {
  return (
    <section className={`${sourceSerif.className} mx-auto mt-12 flex min-h-[300px] w-full max-w-[1358px] items-center justify-center bg-white p-6 text-center shadow-[0px_4px_9px_0px_#00000040] md:p-14`}>
      <h1 role={error ? "alert" : undefined} className="px-7 text-[20px] leading-[1.3]">{error || "Still loading...."}</h1>
    </section>
  )
}

function EditNovelLoader() {
  const params = useParams<{ title: string }>()
  const title = decodeURIComponent(params.title)
  const [novel, setNovel] = useState<Novel | null | undefined>(undefined)
  const [error, setError] = useState("")

  useEffect(() => {
    const fetchNovel = async () => {
      try {
        const novels = await getNovel()
        if (!novels) {
          setError("Please log in to edit your novel.")
          return
        }
        setNovel(novels.find((n) => n.title === title && !n.deleted_at) ?? null)
      } catch {
        setError("Could not load your novel.")
      }
    }
    fetchNovel()
  }, [title])

  if (novel === null) notFound()
  if (!novel) return (
    <Message error={error} />
  )

  return (
    <EditNovel key={novel.id} novel={novel} />
  )
}
