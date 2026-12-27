import Image from "next/image";
import { sourceSerif } from "@/lib/fonts";

export default function NovelFeaturedCard({ title, chapters, description }: {
  title: string, chapters: string, description : string}) {
  return (<div className={`${sourceSerif.className} flex w-full max-w-[390px] flex-col gap-[10px]`}>
     <Image src={"/Cover.png"} width={390} height={609} alt="Cover.png" className="aspect-[390/609] h-auto w-full object-cover"></Image>
     <h1 className="line-clamp-2 text-[28px] leading-[1.3] font-semibold text-black">{title}</h1>
     <p className="truncate text-[14px] leading-[1.3] text-black">+{chapters} Chapters</p>
     <p className="line-clamp-2 text-[14px] leading-[1.4] text-[#6b6b6b]">{description}</p>
  </div>)
}
