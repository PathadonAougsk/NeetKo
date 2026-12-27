import Image from "next/image";
import { sourceSerif } from "@/lib/fonts";

export default function NovelDetailCard({ title, chapters, description }: {
  title: string, chapters: string, description : string}) {
  return (<div className={`${sourceSerif.className} flex w-full max-w-[443px] flex-row items-start gap-5`}>
     <Image src={"/Cover.png"} width={220} height={344} alt="Cover.png" className="h-[344px] w-[220px] shrink-0 object-cover"></Image>
     <div className="flex min-w-0 flex-1 flex-col gap-2">
       <h1 className="line-clamp-3 text-[20px] leading-[1.3] font-semibold text-black">{title}</h1>
       <p className="truncate text-[14px] leading-[1.3] text-black">+{chapters} Chapters</p>
       <p className="line-clamp-5 text-[14px] leading-[1.4] text-[#6b6b6b]">{description}</p>
    </div>
  </div>)
}
