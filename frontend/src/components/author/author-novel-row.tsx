import Image from "next/image";

export type NovelStatus = "Published" | "Pending" | "Changes needed" | "Draft"
export type AuthorNovel = { id: string, title: string, details: string[], status: NovelStatus }

const button = "flex cursor-pointer items-center gap-2.5 border border-[#5e5757] px-[27px] py-[13px] text-[clamp(16px,1.4vw,20px)] leading-[1.3] font-semibold whitespace-nowrap";
const outlineButton = `${button} bg-white text-[#5e5757]`;
const filledButton = `${button} bg-[#5e5757] text-white`;

const badgeStyle: Record<NovelStatus, string> = {
  "Published": "border-[#f5f5f5] bg-[#f5f5f5] text-[#555]",
  "Pending": "border-[#767676] text-[#555]",
  "Changes needed": "border-[#5e5757] bg-[#5e5757] text-white",
  "Draft": "border-dashed border-[#767676] text-[#555]",
};

function Actions({ status }: { status: NovelStatus }) {
  switch (status) {
    case "Published":
      return (<>
        <button type="button" className={outlineButton}>Edit</button>
        <button type="button" className={outlineButton}>
          <Image src="/plus.svg" width={20} height={20} alt="" className="shrink-0"></Image>
          Add chapter
        </button>
      </>)
    case "Pending":
      return <button type="button" className={outlineButton}>View</button>
    case "Changes needed":
      return <button type="button" className={filledButton}>See changes</button>
    case "Draft":
      return <button type="button" className={outlineButton}>Keep writing</button>
  }
}

export default function AuthorNovelRow({ title, details, status }: AuthorNovel) {
  return (<li className="flex flex-col gap-4 border-b border-[#d9d9d9] pt-5 pb-[19px] md:flex-row md:items-center md:gap-6">
     <div className="flex min-w-0 flex-1 items-center gap-[clamp(16px,1.7vw,24px)]">
       <Image src="/Cover.png" width={96} height={150} alt="" className="h-[150px] w-[96px] shrink-0 object-cover"></Image>
       <div className="flex min-w-0 flex-1 flex-col items-start gap-2.5">
         <h2 className="w-full truncate text-[clamp(18px,1.7vw,24px)] leading-[normal] font-semibold text-black">{title}</h2>
         <p className="w-full text-[clamp(14px,1.25vw,18px)] leading-[normal] whitespace-pre-wrap text-[#555] md:truncate md:whitespace-pre">{details.join("  ·  ")}</p>
         <p className={`border px-[11px] py-[5px] text-[clamp(13px,1.12vw,16px)] leading-[normal] ${badgeStyle[status]}`}>{status}</p>
       </div>
     </div>
     <div className="flex shrink-0 flex-wrap gap-4">
       <Actions status={status}></Actions>
     </div>
  </li>)
}
