import Link from 'next/link'
import { Suspense } from 'react'

type Params = Promise<{ id: string; novel: string }>

// TODO: fetch the novel and its chapters via the novel param
const sampleNovel = {
  title: 'Sample novel',
  description: 'A short description of the novel.',
  coverUrl: '',
  chapters: [
    { episode: 1, title: 'Sample chapter one', state: 'published' },
    { episode: 2, title: 'Sample chapter two', state: 'draft' },
  ],
}

const emptyNovel: typeof sampleNovel = { title: '', description: '', coverUrl: '', chapters: [] }

export default function NovelPage({ params }: { params: Params }) {
  return (
    <main className="mx-auto w-full max-w-3xl p-8">
      <Suspense fallback={<p>Loading...</p>}>
        <NovelForm params={params} />
      </Suspense>
    </main>
  )
}

async function NovelForm({ params }: { params: Params }) {
  const { id, novel: novelId } = await params
  const isNew = novelId === 'new'
  const novel = isNew ? emptyNovel : sampleNovel

  return (
    <>
      <Link href={`/${id}`} className="text-sm underline">Back to bookcase</Link>
      <h1 className="mt-4 mb-4 text-2xl font-bold">{isNew ? 'New novel' : 'Edit novel'}</h1>

      <form className="flex flex-col gap-4">
        <label className="flex flex-col gap-1">
          Title
          <input name="title" required defaultValue={novel.title} className="rounded border p-2" />
        </label>
        <label className="flex flex-col gap-1">
          Description
          <textarea name="description" rows={5} defaultValue={novel.description} className="rounded border p-2" />
        </label>
        <label className="flex flex-col gap-1">
          Cover URL
          <input name="cover_url" type="url" defaultValue={novel.coverUrl} className="rounded border p-2" />
        </label>
        {/* TODO: make this a submit button once saving is wired up */}
        <button type="button" className="cursor-pointer self-start rounded border px-4 py-2">
          {isNew ? 'Create novel' : 'Save changes'}
        </button>
      </form>

      <section className="mt-10">
        <div className="mb-4 flex items-center justify-between gap-4">
          <h2 className="text-xl font-bold">Chapters</h2>
          {!isNew && (
            <Link href={`/${id}/${novelId}/new`} className="rounded border px-4 py-2">New chapter</Link>
          )}
        </div>
        {novel.chapters.length === 0 ? (
          <p className="text-zinc-500">
            {isNew ? 'Create the novel first, then add chapters.' : 'No chapters yet.'}
          </p>
        ) : (
          <ol className="divide-y rounded border">
            {novel.chapters.map((chapter) => (
              <li key={chapter.episode}>
                <Link href={`/${id}/${novelId}/${chapter.episode}`} className="flex gap-4 p-3 hover:bg-zinc-100">
                  <span className="text-zinc-500">{chapter.episode}</span>
                  <span className="min-w-0 flex-1 truncate">{chapter.title}</span>
                  <span className="text-sm text-zinc-500">{chapter.state}</span>
                </Link>
              </li>
            ))}
          </ol>
        )}
      </section>
    </>
  )
}
