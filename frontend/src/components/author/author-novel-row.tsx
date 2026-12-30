import Image from "next/image";
import { sourceSerif } from "@/lib/fonts";

export type NovelStatus = "Published" | "Pending" | "Changes needed";

const badgeColors: Record<NovelStatus, string> = {
  "Published": "border border-[#86efac] bg-[#dcfce7] text-[#166534]",
  "Pending": "border border-[#d9d9d9] bg-[#f5f5f5] text-[#555]",
  "Changes needed": "border border-[#fca5a5] bg-[#fee2e2] text-[#991b1b]",
};

const button =
  "flex cursor-pointer items-center gap-[10px] border transition-colors border-[#5e5757] px-7 py-[14px] text-[20px] leading-[1.3] font-semibold whitespace-nowrap";
const outlineButton = `${button} bg-white text-[#5e5757] hover:bg-[#f0efef]`;
const filledButton = `${button} bg-[#5e5757] text-white hover:bg-[#463f3f]`;

export default function AuthorNovelRow({ title, details, status, cover}: {
  title: string, details: string[], status: NovelStatus, cover: string}) {
  return (<div className={`${sourceSerif.className} flex w-full flex-col gap-4 border-b border-[#d9d9d9] py-5 md:flex-row md:items-center md:gap-6`}>
     <div className="flex min-w-0 flex-1 items-center gap-6">
       <Image src={cover || "/Cover.png"} width={96} height={150} alt="" className="h-[150px] w-[96px] shrink-0 object-cover"></Image>
       <div className="flex min-w-0 flex-1 flex-col items-start gap-[10px]">
         <h2 className="w-full truncate text-[24px] leading-[1.3] font-semibold text-black">{title}</h2>
         <p className="w-full truncate text-[18px] leading-[1.3] text-[#555]">{details.join(" · ")}</p>
         <p className={`px-3 py-[6px] text-[16px] leading-[1.3] whitespace-nowrap ${badgeColors[status]}`}>{status}</p>
       </div>
     </div>
     <div className="flex shrink-0 flex-wrap gap-4">
      {status === "Published" && <>
         <button type="button" className={outlineButton}>Edit</button>
         <button type="button" className={outlineButton}>
           <Image src="/plus.svg" width={20} height={20} alt=""></Image>
           Add chapter
         </button>
       </>}
       {status === "Pending" && <button type="button" className={outlineButton}>View</button>}
       {status === "Changes needed" && <button type="button" className={filledButton}>See changes</button>}
     </div>
  </div>)
}
