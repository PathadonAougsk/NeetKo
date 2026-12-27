import { sourceSerif } from "@/lib/fonts"
import NovelListItem from "@/components/novel/novel-list-item"

const placeholder = "Lorem ipsum dolor sit amet, consectetur adipiscing elit, sed do eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris."
export default function NewArrivalsSection() {
  return <section className="mx-auto mt-12 flex w-full max-w-[1358px] flex-col gap-5">
    <div className="flex items-center justify-between">
      <h2 className="text-[24px] leading-[1.2] font-semibold tracking-[-0.02em] text-[#757575]">New Arrivals</h2>
      <a className={`${sourceSerif.className} text-[18px] leading-[1.3] text-[#555]`}>See all</a>
    </div>
    <div className="flex items-start gap-12 flex-row">
      <div className="grid grid-cols-3 gap-4">
        <NovelListItem title={placeholder} chapters="100" description={placeholder} ></NovelListItem>
        <NovelListItem title={placeholder} chapters="100" description={placeholder} ></NovelListItem>
        <NovelListItem title={placeholder} chapters="100" description={placeholder} ></NovelListItem>
        <NovelListItem title={placeholder} chapters="100" description={placeholder} ></NovelListItem>
        <NovelListItem title={placeholder} chapters="100" description={placeholder} ></NovelListItem>
        <NovelListItem title={placeholder} chapters="100" description={placeholder} ></NovelListItem>
      </div>
    </div>
  </section>
}
