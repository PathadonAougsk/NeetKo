"use client"

import Image from "next/image";
import { useState } from "react";
import { sourceSerif } from "@/lib/fonts";

export type ChapterItem = { episode: number, title: string, description: string, date: string }

const PAGE_SIZE = 10;
const navButton = "flex cursor-pointer items-center gap-2.5 border border-[#5e5757] px-[27px] py-[13px] text-[clamp(16px,1.4vw,20px)] leading-[1.3] font-semibold disabled:cursor-default disabled:opacity-50";

// TODO: link each row to its chapter once the chapter page exists
function ChapterRow({ episode, title, description, date }: ChapterItem) {
  return (<li className="flex min-w-0 flex-col gap-1.5 border-b border-[#d9d9d9] py-5">
     <div className="flex justify-between gap-4 text-[clamp(14px,1.12vw,16px)] leading-[normal]">
       <p className="text-[#555]">Chapter {episode}</p>
       <p className="shrink-0 text-[#6b6b6b]">{date}</p>
     </div>
     <h3 className="truncate text-[clamp(17px,1.4vw,20px)] leading-[1.4] font-semibold text-black">{title}</h3>
     <p className="truncate text-[clamp(14px,1.12vw,16px)] leading-[1.5] text-[#6b6b6b]">{description}</p>
  </li>)
}

// ChapterList shows chapters ten at a time. It expects them oldest first.
export default function ChapterList({ chapters }: { chapters: ChapterItem[] }) {
  const [newestFirst, setNewestFirst] = useState(false);
  const [page, setPage] = useState(0);

  const sorted = newestFirst ? chapters.toReversed() : chapters;
  const visible = sorted.slice(page * PAGE_SIZE, (page + 1) * PAGE_SIZE);
  const isLastPage = (page + 1) * PAGE_SIZE >= chapters.length;

  function toggleSort() {
    setNewestFirst(!newestFirst);
    setPage(0);
  }

  return (<>
     <section aria-labelledby="chapters-heading" className="flex w-full flex-col gap-3">
       <div className="flex items-center justify-between gap-4">
         <h2 id="chapters-heading" className="text-[24px] leading-[normal] font-semibold text-[#767676]">Chapters</h2>
         <button type="button" onClick={toggleSort} className={`${sourceSerif.className} flex cursor-pointer items-center gap-1.5 text-[clamp(16px,1.25vw,18px)] leading-[normal] text-[#555]`}>
           {newestFirst ? "Newest first" : "Oldest first"}
           <Image src="/chevron-down.svg" width={20} height={20} alt="" className="shrink-0"></Image>
         </button>
       </div>
       {chapters.length === 0 ? (
         <p className={`${sourceSerif.className} text-[16px] text-[#6b6b6b]`}>No chapters yet.</p>
       ) : (
         <ol className={`${sourceSerif.className} grid grid-cols-1 gap-x-8 md:grid-flow-col md:grid-cols-2 md:grid-rows-5`}>
           {visible.map((chapter) => <ChapterRow key={chapter.episode} {...chapter}></ChapterRow>)}
         </ol>
       )}
     </section>
     {chapters.length > PAGE_SIZE && (
       <nav aria-label="Chapter pages" className={`${sourceSerif.className} flex w-full items-center justify-between gap-4`}>
         <button type="button" disabled={page === 0} onClick={() => setPage(page - 1)} className={`${navButton} bg-white text-[#5e5757]`}>
           <Image src="/arrow-left.svg" width={20} height={20} alt="" className="shrink-0"></Image>
           Previous
         </button>
         <button type="button" disabled={isLastPage} onClick={() => setPage(page + 1)} className={`${navButton} bg-[#5e5757] text-white`}>
           Next
           <Image src="/arrow-right.svg" width={20} height={20} alt="" className="shrink-0"></Image>
         </button>
       </nav>
     )}
  </>)
}
