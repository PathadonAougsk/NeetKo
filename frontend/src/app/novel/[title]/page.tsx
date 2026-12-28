import ChapterList, { type ChapterItem } from "@/components/novel/chapter-list"
import NovelPage from "@/components/novel/novel-page"

const now = new Date();
function formatDate(date: Date) {
  return date.toLocaleDateString("en-GB", { day: "numeric", month: "short", year: "numeric" });
}

// TODO: replace the placeholders with the novel and its chapters from the backend
const title = "Lorem ipsum dolor sit amet, consectetur adipiscing elit"
const description = "Lorem ipsum dolor sit amet, consectetur adipiscing elit, sed do eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip ex ea commodo consequat. Duis aute irure dolor in reprehenderit in voluptate velit esse cillum dolore eu fugiat nulla pariatur."
const chapterCount = 100;
const chapters: ChapterItem[] = Array.from({ length: chapterCount }, (_, i) => ({
  episode: i + 1,
  title: "Chapter title",
  description,
  // One chapter a day, the last one today
  date: formatDate(new Date(now.getFullYear(), now.getMonth(), now.getDate() - (chapterCount - 1 - i))),
}));

export default function Novel() {
  return (
    <main className="mx-auto mt-[clamp(24px,5vw,72px)] flex w-full max-w-[1358px] flex-col gap-[clamp(24px,3.4vw,48px)] p-[clamp(16px,4vw,56px)] shadow-[0_4px_9px_rgba(0,0,0,0.25)] bg-white">
      <NovelPage
        title={title}
        user="Username"
        description={description}
        chapters={String(chapters.length)}
        status="Ongoing"
        date={formatDate(now)}
        tags={["Fantasy", "Adventure", "Comedy"]}
      >
      </NovelPage>
      <hr className="w-full border-[#d9d9d9]" />
      <ChapterList chapters={chapters}></ChapterList>
    </main>
  )
}
