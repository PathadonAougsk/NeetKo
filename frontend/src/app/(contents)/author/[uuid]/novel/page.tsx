import NewNovelForm from "@/components/author/new-novel-form"

export default function NewNovel() {
  return (
    <main className="mx-auto mt-[clamp(24px,5vw,72px)] w-full max-w-[1358px] bg-white p-[clamp(16px,4vw,56px)] shadow-[0_4px_9px_rgba(0,0,0,0.25)]">
      <NewNovelForm></NewNovelForm>
    </main>
  )
}
