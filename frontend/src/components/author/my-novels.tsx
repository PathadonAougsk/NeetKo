'use client'
import Image from "next/image";
import { useState } from "react";
import AuthorNovelRow, { NovelStatus } from "@/components/author/author-novel-row";
import { sourceSerif } from "@/lib/fonts";
import { Novel } from "@/lib/me";
import { usePathname, useRouter } from "next/navigation";

const filters: { label: string, status: NovelStatus | null }[] = [
  { label: "All", status: null },
  { label: "Published", status: "Published" },
  { label: "Pending", status: "Pending" },
  { label: "Changes needed", status: "Changes needed" },
];

export default function MyNovels({novels, errors}: { novels: Novel[] | null, errors : string | null}) {
  const router = useRouter();
  const pathname = usePathname();
  const [selected, setSelected] = useState<NovelStatus | null>(null);

  if (errors) return (
    <section className={`${sourceSerif.className} flex flex-col gap-0 mx-auto mt-12 flex min-h-[300px] w-full max-w-[1358px] items-center justify-center bg-white p-6 text-center shadow-[0px_4px_9px_0px_#00000040] md:p-14`}>
      <h1 role="alert" className="px-7 text-[20px] leading-[1.3]">{errors}</h1>
      <p className="text-[10px]">Or Else.... Not really</p>
    </section>
  );
  if (!novels) return (
    <section className={`${sourceSerif.className} flex flex-col gap-0 mx-auto mt-12 flex min-h-[300px] w-full max-w-[1358px] items-center justify-center bg-white p-6 text-center shadow-[0px_4px_9px_0px_#00000040] md:p-14`}>
         <h1 className="px-7 text-[20px] leading-[1.3]">Still loading....</h1>
    </section>
  )

  const withStatus = (status: NovelStatus | null) =>
    status === null ? novels : novels.filter((n) => n.status === status);
  const shown = withStatus(selected);

  return (
    <section className={`${sourceSerif.className} mx-auto mt-12 flex w-full max-w-[1358px] flex-col gap-8 bg-white p-6 shadow-[0px_4px_9px_0px_#00000040] md:p-14`}>
      <div className="flex w-full flex-wrap items-center gap-6">
        <div className="flex flex-1 flex-col gap-1">
          <h1 className="text-[40px] leading-[1.3] font-semibold whitespace-nowrap text-black">My novels</h1>
          <p className="text-[18px] leading-[1.3] text-[#555]">
            {novels.length} {novels.length === 1 ? "novel" : "novels"} · {withStatus("Published").length} published
          </p>
        </div>
        <button onClick={()=>{router.push(`${pathname}/New`)}} type="button" className="flex shrink-0 cursor-pointer items-center gap-[10px] bg-[#5e5757] transition-colors hover:bg-[#463f3f] px-7 py-[14px] text-[20px] leading-[1.3] font-semibold whitespace-nowrap text-white">
          <Image src="/plus-white.svg" width={20} height={20} alt=""></Image>
          New novel
        </button>
      </div>
      <div className="flex flex-wrap gap-2">
        {filters.map(({ label, status }) => (
          <button
            key={label}
            type="button"
            aria-pressed={selected === status}
            onClick={() => setSelected(status)}
            className="cursor-pointer bg-[#f5f5f5] transition-colors hover:bg-[#e5e5e5] px-4 py-[10px] text-[18px] leading-[1.3] whitespace-nowrap text-[#555] aria-pressed:bg-[#5e5757] aria-pressed:text-white aria-pressed:hover:bg-[#463f3f]"
          >
            {label} ({withStatus(status).length})
          </button>
        ))}
      </div>
      <div className="flex w-full flex-col">
        {shown.map((novel) => (
          <AuthorNovelRow
            key={novel.id}
            title={novel.title}
            details={novel.details}
            status={novel.status as NovelStatus}
            cover={novel.cover_url}
          />
        ))}
      </div>
    </section>
  )
}
