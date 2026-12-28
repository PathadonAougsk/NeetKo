"use client"

import Image from "next/image";
import Link from "next/link";
import { useParams } from "next/navigation";
import { useState } from "react";
import { sourceSerif } from "@/lib/fonts";
import AuthorNovelRow, { type AuthorNovel, type NovelStatus } from "@/components/author/author-novel-row";

const filters: { label: string, status: NovelStatus | null }[] = [
  { label: "All", status: null },
  { label: "Published", status: "Published" },
  { label: "In review", status: "Pending" },
  { label: "Changes needed", status: "Changes needed" },
  { label: "Drafts", status: "Draft" },
];

function NewNovelLink() {
  const { uuid } = useParams<{ uuid: string }>();
  return (<Link href={`/author/${uuid}/novel`} className="flex shrink-0 items-center gap-2.5 bg-[#5e5757] px-7 py-3.5 text-[clamp(16px,1.4vw,20px)] leading-[1.3] font-semibold text-white">
     <Image src="/plus-white.svg" width={20} height={20} alt="" className="shrink-0"></Image>
     New novel
  </Link>)
}

export default function MyNovels({ novels }: { novels: AuthorNovel[] | Error | undefined }) {
  const [selected, setSelected] = useState<NovelStatus | null>(null);

  if (novels === undefined) {
    return (<div className={`${sourceSerif.className} flex w-full flex-col gap-[clamp(20px,2.3vw,32px)]`}>
       <h1 className="text-[clamp(28px,2.8vw,40px)] leading-[normal] font-semibold text-black">My novels</h1>
       <p role="status" className="text-[clamp(14px,1.25vw,18px)] leading-[normal] text-[#555]">Loading your novels…</p>
    </div>)
  }

  if (novels instanceof Error) {
    return (<div className={`${sourceSerif.className} flex w-full flex-col gap-[clamp(20px,2.3vw,32px)]`}>
       <h1 className="text-[clamp(28px,2.8vw,40px)] leading-[normal] font-semibold text-black">My novels</h1>
       <div role="alert" className="flex flex-col items-center gap-2 border border-[#767676] px-6 py-[clamp(40px,6vw,88px)] text-center">
         <h2 className="text-[clamp(18px,1.7vw,24px)] leading-[normal] font-semibold text-black">We couldn&apos;t load your novels</h2>
         <p className="text-[clamp(14px,1.25vw,18px)] leading-[normal] text-[#555]">Refresh the page to try again.</p>
       </div>
    </div>)
  }

  if (novels.length === 0) {
    return (<div className={`${sourceSerif.className} flex w-full flex-col gap-[clamp(20px,2.3vw,32px)]`}>
       <h1 className="text-[clamp(28px,2.8vw,40px)] leading-[normal] font-semibold text-black">My novels</h1>
       <div className="flex flex-col items-center gap-6 border border-dashed border-[#767676] px-6 py-[clamp(40px,6vw,88px)] text-center">
         <div className="flex flex-col gap-2">
           <h2 className="text-[clamp(18px,1.7vw,24px)] leading-[normal] font-semibold text-black">You haven&apos;t written any novels yet</h2>
           <p className="text-[clamp(14px,1.25vw,18px)] leading-[normal] text-[#555]">Start your first one and it will show up here.</p>
         </div>
         <NewNovelLink></NewNovelLink>
       </div>
    </div>)
  }

  const withStatus = (status: NovelStatus | null) =>
    status === null ? novels : novels.filter((novel) => novel.status === status);
  const visible = withStatus(selected);

  return (<div className={`${sourceSerif.className} flex w-full flex-col gap-[clamp(20px,2.3vw,32px)]`}>
     <div className="flex flex-wrap items-center justify-between gap-x-6 gap-y-4">
       <div className="flex min-w-0 flex-col gap-1">
         <h1 className="text-[clamp(28px,2.8vw,40px)] leading-[normal] font-semibold text-black">My novels</h1>
         <p className="text-[clamp(14px,1.25vw,18px)] leading-[normal] whitespace-pre-wrap text-[#555]">
           {`${novels.length} ${novels.length === 1 ? "novel" : "novels"}  ·  ${withStatus("Published").length} published`}
         </p>
       </div>
       <NewNovelLink></NewNovelLink>
     </div>
     <div role="group" aria-label="Filter by status" className="flex flex-wrap gap-2">
       {filters.map(({ label, status }) => (
         <button
           key={label}
           type="button"
           aria-pressed={selected === status}
           onClick={() => setSelected(status)}
           className={`cursor-pointer px-4 py-2.5 text-[clamp(14px,1.25vw,18px)] leading-[normal] ${selected === status ? "bg-[#5e5757] text-white" : "bg-[#f5f5f5] text-[#555]"}`}
         >
           {label} ({withStatus(status).length})
         </button>
       ))}
     </div>
     {visible.length === 0 ? (
       <p className="text-[16px] text-[#6b6b6b]">No novels here yet.</p>
     ) : (
       <ul className="flex w-full flex-col">
         {visible.map((novel) => <AuthorNovelRow key={novel.id} {...novel}></AuthorNovelRow>)}
       </ul>
     )}
  </div>)
}
