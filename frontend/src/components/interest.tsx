import { sourceSerif } from "@/lib/fonts"
import NovelSide from "./novel/novelside"
import NovelCard from "./novel/novel"
import NovelLarge from "./novel/novellarge"
import NovelSmall from "./novel/novelsmall"

const placeholder = "Lorem ipsum dolor sit amet, consectetur adipiscing elit, sed do eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris."
export default function Interest() {
  return <section className="mx-auto mt-12 flex w-full max-w-[1358px] flex-col gap-5">
    <div className="flex items-center justify-between">
      <h2 className="text-[24px] leading-[1.2] font-semibold tracking-[-0.02em] text-[#757575]">May Pique Your Interest</h2>
      <a className={`${sourceSerif.className} text-[18px] leading-[1.3] text-[#555]`}>See all</a>
    </div>
      <div className="flex flex-row gap-4">
        <NovelSmall title={placeholder} chapters="100" description={placeholder} ></NovelSmall>
        <NovelSmall title={placeholder} chapters="100" description={placeholder} ></NovelSmall>
        <NovelSmall title={placeholder} chapters="100" description={placeholder} ></NovelSmall>
        <NovelSmall title={placeholder} chapters="100" description={placeholder} ></NovelSmall>
        <NovelSmall title={placeholder} chapters="100" description={placeholder} ></NovelSmall>
        <NovelSmall title={placeholder} chapters="100" description={placeholder} ></NovelSmall>
    </div>
  </section>
}
