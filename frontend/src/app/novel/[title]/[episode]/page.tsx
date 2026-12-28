import ReadOnlyEditor from "@/components/editor/read-only-editor"
import { sourceSerif } from "@/lib/fonts"
import Image from "next/image"
import { Suspense } from "react"

const settingButton = "flex size-11 cursor-pointer items-center justify-center bg-[#f5f5f5] text-[20px] leading-[normal] font-semibold text-[#555]"
const navButton = "flex cursor-pointer items-center gap-[clamp(6px,0.7vw,10px)] border px-[clamp(11px,1.9vw,27px)] py-[13px] text-[clamp(15px,1.4vw,20px)] leading-[1.3] font-semibold"

const title = "Lorem ipsum dolor sit amet, consectetur adipiscing elit, sed do eiusmod"
const contents = `
<p>Sed ut perspiciatis unde omnis iste natus error sit voluptatem accusantium doloremque laudantium, totam rem aperiam, eaque ipsa quae ab illo inventore veritatis et quasi architecto beatae vitae dicta sunt explicabo. Nemo enim ipsam voluptatem quia voluptas sit aspernatur aut odit aut fugit, sed quia consequuntur magni dolores eos qui ratione voluptatem sequi nesciunt.</p>
<p>Neque porro quisquam est, qui dolorem ipsum quia dolor sit amet, consectetur, adipisci velit, sed quia non numquam eius modi tempora incidunt ut labore et dolore magnam aliquam quaerat voluptatem.</p>
<p>Ut enim ad minima veniam, quis nostrum exercitationem ullam corporis suscipit laboriosam, nisi ut aliquid ex ea commodi consequatur? Quis autem vel eum iure reprehenderit qui in ea voluptate velit esse quam nihil molestiae consequatur, vel illum qui dolorem eum fugiat quo voluptas nulla pariatur.</p>
<p>Sed ut perspiciatis unde omnis iste natus error sit voluptatem accusantium doloremque laudantium, totam rem aperiam, eaque ipsa quae ab illo inventore veritatis et quasi architecto beatae vitae dicta sunt explicabo.</p>
<p>Nemo enim ipsam voluptatem quia voluptas sit aspernatur aut odit aut fugit, sed quia consequuntur magni dolores eos qui ratione voluptatem sequi nesciunt.</p>
`

export default function Episode() {
  return (
    <main className="mx-auto mt-[clamp(24px,5vw,72px)] flex w-full max-w-[1198px] flex-col gap-[clamp(24px,3.4vw,48px)] bg-white">
      <header className="flex flex-col gap-[clamp(20px,2.3vw,32px)]">
        <div className={`${sourceSerif.className} flex items-center justify-between gap-4`}>
          <button type="button" className="flex min-w-0 cursor-pointer items-center gap-2 text-[clamp(16px,1.4vw,20px)] leading-[normal] text-[#555]">
            <Image src="/left.svg" width={20} height={20} alt="Back to" className="shrink-0"></Image>
            <span className="truncate">Novel title</span>
          </button>
          <div className="flex shrink-0 gap-3">
            <button type="button" aria-label="Text size" className={settingButton}>Aa</button>
            <button type="button" aria-label="Dark mode" className={settingButton}>
              <Image src="/moon.svg" width={20} height={20} alt=""></Image>
            </button>
          </div>
        </div>
        <div className="flex flex-col gap-2">
          <p className="text-[clamp(18px,1.7vw,24px)] leading-[normal] font-semibold text-[#767676]">Chapter 1</p>
          <h1 className={`${sourceSerif.className} text-[clamp(24px,2.8vw,40px)] leading-[1.3] font-semibold wrap-break-word text-black`}>{title}</h1>
        </div>
      </header>
      <Suspense fallback={<div>Oppsie the page cant load!</div>}>
        <ReadOnlyEditor content={contents}></ReadOnlyEditor>
      </Suspense>
      <hr className="w-full border-[#d9d9d9]" />
      <nav aria-label="Chapter navigation" className={`${sourceSerif.className} flex w-full items-center justify-between gap-2`}>
        <button type="button" className={`${navButton} border-[#5e5757] bg-white text-[#5e5757]`}>
          <Image src="/arrow-left.svg" width={20} height={20} alt="" className="shrink-0"></Image>
          Previous
        </button>
        <button type="button" className={`${navButton} border-[#f5f5f5] bg-[#f5f5f5] text-[#5e5757]`}>
          <Image src="/list.svg" width={20} height={20} alt="" className="shrink-0"></Image>
          Chapters
        </button>
        <button type="button" className={`${navButton} border-[#5e5757] bg-[#5e5757] text-white`}>
          Next
          <Image src="/arrow-right.svg" width={20} height={20} alt="" className="shrink-0"></Image>
        </button>
      </nav>
    </main>
  )
}
