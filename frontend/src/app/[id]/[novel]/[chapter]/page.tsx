import Link from 'next/link'
import { Suspense } from 'react'
import TextEditor from '@/components/editor/text-editor'

type Params = Promise<{ id: string; novel: string; chapter: string }>

export default function ChapterPage({ params }: { params: Params }) {
  return (
    <main className="flex flex-1 flex-col">
      <Suspense fallback={<p className="p-8">Loading...</p>}>
        <ChapterForm params={params} />
      </Suspense>
    </main>
  )
}

async function ChapterForm({ params }: { params: Params }) {
  const { id, novel, chapter } = await params
  const isNew = chapter === 'new'

  // TODO: fetch the title and contents via the chapter param
  return (
    <>
      <div className="mx-auto w-full max-w-[816px] p-4">
        <Link href={`/${id}/${novel}`} className="text-sm underline">Back to novel</Link>
        <h1 className="mt-4 mb-4 text-2xl font-bold">{isNew ? 'New chapter' : `Edit chapter ${chapter}`}</h1>

        <form className="flex flex-wrap items-end gap-4">
          <label className="flex w-24 flex-col gap-1">
            Episode
            <input
              name="episode"
              type="number"
              min={1}
              required
              defaultValue={isNew ? '' : chapter}
              className="rounded border p-2"
            />
          </label>
          <label className="flex min-w-48 flex-1 flex-col gap-1">
            Title
            <input name="title" required defaultValue={isNew ? '' : 'Sample chapter'} className="rounded border p-2" />
          </label>
          {/* TODO: make this a submit button once saving is wired up */}
          <button type="button" className="cursor-pointer rounded border px-4 py-2">
            {isNew ? 'Create chapter' : 'Save changes'}
          </button>
        </form>
      </div>
      <TextEditor />
    </>
  )
}
