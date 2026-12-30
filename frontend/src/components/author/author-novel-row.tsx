import Image from "next/image";
import { sourceSerif } from "@/lib/fonts";

// Must match novelStatusLabel in the backend.
export type NovelStatus = "Draft" | "Pending" | "Changes needed" | "Published" | "Deleted";

const badgeColors: Record<NovelStatus, string> = {
  "Draft": "border border-dashed border-[#767676] bg-white text-[#555]",
  "Published": "border border-[#86efac] bg-[#dcfce7] text-[#166534]",
  "Pending": "border border-[#d9d9d9] bg-[#f5f5f5] text-[#555]",
  "Changes needed": "border border-[#fca5a5] bg-[#fee2e2] text-[#991b1b]",
  "Deleted": "border border-[#991b1b] bg-[#991b1b] text-white",
};

const button =
  "flex cursor-pointer items-center gap-[10px] border transition-colors border-[#5e5757] px-7 py-[14px] text-[20px] leading-[1.3] font-semibold whitespace-nowrap";
const outlineButton = `${button} bg-white text-[#5e5757] enabled:hover:bg-[#f0efef] disabled:cursor-default disabled:opacity-40`;
const filledButton = `${button} bg-[#5e5757] text-white hover:bg-[#463f3f]`;

function DeletionClock({ deletedAt }: { deletedAt: string }) {
  const date = new Date(deletedAt).toLocaleDateString("en-GB", { day: "numeric", month: "short", year: "numeric", timeZone: "UTC" });
  const text = `Will be permanently deleted after ${date}`;
  return (
    <span tabIndex={0} role="img" aria-label={text} className="group flex size-7 items-center justify-center text-[#991b1b] outline-[#5e5757] focus-visible:outline-2">
      <svg viewBox="0 0 24 24" width={24} height={24} fill="none" stroke="currentColor" strokeWidth={2} aria-hidden="true">
        <circle cx={12} cy={12} r={9} />
        <path d="M12 7v5l3 3" />
      </svg>
      <span className="invisible absolute bottom-full left-0 z-10 mb-2 w-max max-w-full bg-[#333] px-3 py-2 text-[16px] leading-[1.3] text-white group-hover:visible group-focus:visible">{text}</span>
    </span>
  )
}

export default function AuthorNovelRow({ title, details, status, cover, deletedAt, restoring, onEdit, onDelete, onRestore, onSubmit}: {
  title: string, details: string[], status: NovelStatus, cover: string,
  deletedAt: string | null, restoring: boolean,
  onEdit: () => void, onDelete: () => void, onRestore: () => void, onSubmit: () => void}) {
  // The backend only lets authors submit these two.
  const canSubmit = status === "Draft" || status === "Changes needed";
  const faded = status === "Deleted" ? "opacity-60" : "";
  return (<div className={`${sourceSerif.className} flex w-full flex-col gap-4 border-b border-[#d9d9d9] py-5 md:flex-row md:items-center md:gap-6`}>
     <div className="flex min-w-0 flex-1 items-center gap-6">
       <Image src={cover || "/Cover.png"} width={96} height={150} alt="" className={`h-[150px] w-[96px] shrink-0 object-cover ${faded}`}></Image>
       <div className="flex min-w-0 flex-1 flex-col items-start gap-[10px]">
         <h2 className={`w-full truncate text-[24px] leading-[1.3] font-semibold text-black ${faded}`}>{title}</h2>
         <p className="w-full truncate text-[18px] leading-[1.3] text-[#555]">{details.join(" · ")}</p>
         <div className="relative flex w-full items-center gap-2">
           <p className={`px-3 py-[6px] text-[16px] leading-[1.3] whitespace-nowrap ${badgeColors[status]}`}>{status}</p>
           {deletedAt && <DeletionClock deletedAt={deletedAt} />}
         </div>
       </div>
     </div>
     <div className="flex shrink-0 flex-wrap gap-4">
       {status === "Deleted" ? (
         <button type="button" disabled={restoring} onClick={onRestore} className={outlineButton}>Restore</button>
       ) : <>
         <button type="button" onClick={onDelete} className={outlineButton}>Delete</button>
         <button type="button" onClick={onEdit} className={outlineButton}>Edit</button>
         {canSubmit && (
           <button type="button" onClick={onSubmit} className={filledButton}>Submit for review</button>
         )}
       </>}
     </div>
  </div>)
}
