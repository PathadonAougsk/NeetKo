import Link from 'next/link'
import { Suspense } from 'react'

type Params = Promise<{ id: string }>

// TODO: fetch the novels of this user via the id param
const novels = [
  { id: 'sample-1', title: 'Sample novel one' },
  { id: 'sample-2', title: 'Sample novel two' },
  { id: 'sample-3', title: 'Sample novel three' },
]

export default function BookcasePage({ params }: { params: Params }) {
  return (
    <main className="mx-auto w-full max-w-5xl p-8">
      <h1 className="mb-6 text-2xl font-bold">Bookcase</h1>
      <Suspense fallback={<p>Loading...</p>}>
        <Bookcase params={params} />
      </Suspense>
    </main>
  )
}

async function Bookcase({ params }: { params: Params }) {
  const { id } = await params

  return (
    <ul className="flex flex-wrap gap-6">
      {novels.map((novel) => (
        <li key={novel.id} className="w-36">
          <Link href={`/${id}/${novel.id}`} className="group flex flex-col gap-2">
            <span className="flex h-52 items-center justify-center rounded-r-lg rounded-l-sm border border-l-8 bg-zinc-100 p-3 text-center font-semibold group-hover:bg-zinc-200">
              <span className="line-clamp-5 break-words">{novel.title}</span>
            </span>
            <span className="truncate text-sm">{novel.title}</span>
          </Link>
        </li>
      ))}
      <li className="w-36">
        <Link href={`/${id}/new`} className="group flex flex-col gap-2">
          <span className="flex h-52 items-center justify-center rounded-r-lg rounded-l-sm border border-l-8 border-dashed text-zinc-500 group-hover:bg-zinc-100">
            <BookPlusIcon />
          </span>
          <span className="text-sm">New novel</span>
        </Link>
      </li>
    </ul>
  )
}

function BookPlusIcon() {
  return (
    <svg
      viewBox="0 0 24 24"
      className="size-12"
      fill="none"
      stroke="currentColor"
      strokeWidth={1.5}
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d="M4 19.5v-15A2.5 2.5 0 0 1 6.5 2H20v20H6.5a2.5 2.5 0 0 1 0-5H20M12 6.5v6M9 9.5h6" />
    </svg>
  )
}
