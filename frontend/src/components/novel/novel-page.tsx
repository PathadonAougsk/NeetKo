import Image from "next/image";
import { sourceSerif } from "@/lib/fonts";

export default function NovelPage({ title, user, chapters, status, date, tags, description }: {
  title: string, user : string, chapters: string, status : string, date : string, tags : string[], description : string}) {
  return (<div className={`${sourceSerif.className} flex w-full flex-col items-start gap-[clamp(20px,3.4vw,48px)] md:flex-row`}>
     <Image src={"/Cover.png"} width={300} height={450} alt="Cover.png"></Image>
     <div className="flex w-full min-w-0 flex-1 flex-col items-start gap-[clamp(12px,1.4vw,20px)] wrap-break-word">
       <div className="flex w-full flex-col gap-2">
         <h1 className="text-[clamp(24px,2.8vw,40px)] leading-[1.3] font-semibold text-black">{title}</h1>
         <p className="text-[clamp(16px,1.4vw,20px)] leading-[normal] text-[#555]">by {user}</p>
       </div>
       <p className="text-[clamp(14px,1.25vw,18px)] leading-[normal] whitespace-pre-wrap text-[#555]">
         {`${chapters} chapters  ·  ${status}  ·  Updated ${date}`}
       </p>
       <ul aria-label="Tags" className="flex flex-wrap gap-2">
         {tags.map((tag) => (
           <li key={tag} className="bg-[#f5f5f5] px-3 py-1.5 text-[clamp(13px,1.12vw,16px)] leading-[normal] text-[#555]">{tag}</li>
         ))}
       </ul>
       <p className="w-full text-[clamp(16px,1.4vw,20px)] leading-[1.5] text-[#2b2828]">{description}</p>
       <div className="mt-1 flex flex-wrap gap-4 text-[clamp(16px,1.4vw,20px)] leading-[1.3] font-semibold">
         {/* TODO: open the first chapter once the chapter page exists */}
         <button type="button" className="cursor-pointer bg-[#5e5757] px-7 py-3.5 text-white">Start reading</button>
         {/* TODO: save the bookmark once the backend supports it */}
         <button type="button" className="flex cursor-pointer items-center gap-2.5 border border-[#5e5757] bg-white px-[27px] py-[13px] text-[#5e5757]">
           <Image src="/bookmark.svg" width={20} height={20} alt="" className="shrink-0"></Image>
           Bookmark
         </button>
       </div>
     </div>
  </div>)
}
