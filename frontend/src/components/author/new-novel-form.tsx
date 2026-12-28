"use client"

import Image from "next/image";
import { useRouter } from "next/navigation";
import { useState } from "react";
import AuthField from "@/components/auth/auth-field";
import CoverUpload from "@/components/author/cover-upload";
import TagPicker from "@/components/author/tag-picker";
import { sourceSerif } from "@/lib/fonts";
import { saveNovel, type Tag } from "@/lib/novel";

const MAX_DESCRIPTION = 1000;
const statuses = ["Ongoing", "Completed", "Hiatus"];

const button = "flex shrink-0 cursor-pointer items-center gap-2.5 border border-[#5e5757] px-[27px] py-[13px] text-[clamp(16px,1.4vw,20px)] leading-[1.3] font-semibold whitespace-nowrap disabled:cursor-default disabled:opacity-40";
const outlineButton = `${button} bg-white text-[#5e5757]`;
const filledButton = `${button} bg-[#5e5757] text-white`;
const label = "text-[18px] leading-[23px] font-semibold text-[#555]";

// NewNovelForm is the page where an author sets up a new novel.
export default function NewNovelForm() {
  const router = useRouter();
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [status, setStatus] = useState("");
  const [tags, setTags] = useState<Tag[]>([]);
  const [cover, setCover] = useState<File | null>(null);
  // Set after the first save, so saving again updates the same novel
  const [novelId, setNovelId] = useState<string>();
  const [saving, setSaving] = useState(false);
  const [message, setMessage] = useState<{ text: string, isError: boolean } | null>(null);

  async function save(): Promise<boolean> {
    if (!title.trim()) {
      setMessage({ text: "Add a title first.", isError: true });
      return false;
    }
    setSaving(true);
    setMessage(null);
    try {
      setNovelId(await saveNovel({ title: title.trim(), description }, novelId));
      const unsaved = [cover && "cover", status && "status", tags.length > 0 && "tags"].filter(Boolean);
      setMessage(unsaved.length === 0
        ? { text: "Saved.", isError: false }
        : { text: `Title and description saved. Not saved yet: ${unsaved.join(", ")}.`, isError: true });
      return true;
    } catch (error) {
      setMessage({ text: error instanceof Error ? error.message : "Could not save your novel.", isError: true });
      return false;
    } finally {
      setSaving(false);
    }
  }

  // Save first, because opening the editor leaves this page
  async function addChapter() {
    if (await save()) router.push("/editor");
  }

  return (<div className={`${sourceSerif.className} flex w-full flex-col gap-[clamp(24px,3.4vw,48px)]`}>
     <div className="flex flex-wrap items-center justify-between gap-x-6 gap-y-4">
       <div className="flex min-w-0 flex-col gap-1">
         <h1 className="text-[clamp(28px,2.8vw,40px)] leading-[normal] font-semibold text-black">New novel</h1>
         <p className="text-[clamp(14px,1.25vw,18px)] leading-[normal] text-[#555]">Add a title and one chapter to submit.</p>
       </div>
       <div className="flex flex-wrap gap-4">
         <button type="button" onClick={save} disabled={saving} className={outlineButton}>Save draft</button>
         {/* TODO: enable once the novel has a title and a chapter */}
         <button type="button" disabled className={filledButton}>Submit for review</button>
       </div>
       {message && (
         <p role={message.isError ? "alert" : "status"} className="w-full text-[18px] leading-[normal] text-[#5e5757]">{message.text}</p>
       )}
     </div>

     <div className="flex flex-col gap-[clamp(24px,3.4vw,48px)] lg:flex-row">
       <CoverUpload onChange={setCover}></CoverUpload>
       <div className="flex min-w-0 flex-1 flex-col gap-6 [--field-height:56px]">
         <AuthField
           name="title"
           label="Title"
           type="text"
           placeholder="Novel title"
           required
           value={title}
           onChange={(e) => setTitle(e.target.value)}
         />
         <div className="flex flex-col gap-6 sm:flex-row">
           <div className="flex shrink-0 flex-col gap-2 sm:w-[240px]">
             <label htmlFor="status" className={label}>Status</label>
             <div className="relative">
               <select
                 id="status"
                 value={status}
                 onChange={(e) => setStatus(e.target.value)}
                 className={`h-14 w-full cursor-pointer appearance-none bg-[#f0efef] pr-11 pl-4 text-[20px] outline-[#5e5757] focus-visible:outline-2 ${status ? "text-black" : "text-[#6b6b6b]"}`}
               >
                 <option value="" disabled>Choose status</option>
                 {statuses.map((s) => <option key={s} value={s}>{s}</option>)}
               </select>
               <Image src="/chevron-down.svg" width={20} height={20} alt="" className="pointer-events-none absolute top-[18px] right-4"></Image>
             </div>
           </div>
           <TagPicker selected={tags} onChange={setTags}></TagPicker>
         </div>
         <div className="flex flex-1 flex-col gap-2">
           <label htmlFor="description" className={label}>Description</label>
           <div className="flex min-h-[180px] flex-1 flex-col bg-[#f0efef] p-4 focus-within:outline-2 focus-within:outline-[#5e5757]">
             <textarea
               id="description"
               value={description}
               onChange={(e) => setDescription(e.target.value)}
               maxLength={MAX_DESCRIPTION}
               aria-describedby="description-count"
               placeholder="What’s your story about?"
               className="w-full flex-1 resize-none bg-transparent text-[20px] leading-[30px] text-black outline-none placeholder:text-[#6b6b6b]"
             />
             <p id="description-count" className="text-right text-[16px] leading-[normal] text-[#6b6b6b]">{description.length} / {MAX_DESCRIPTION}</p>
           </div>
         </div>
       </div>
     </div>

     <hr className="w-full border-[#d9d9d9]" />

     <section aria-labelledby="chapters-heading" className="flex w-full flex-col gap-6">
       <h2 id="chapters-heading" className="font-sans text-[clamp(18px,1.7vw,24px)] leading-[normal] font-semibold text-[#767676]">Chapters</h2>
       <div className="flex flex-col items-center gap-5 border border-dashed border-[#767676] px-4 py-12 text-center">
         <Image src="/cat.svg" width={96} height={96} alt="" className="shrink-0"></Image>
         <div className="flex flex-col gap-1">
           <h3 className="text-[clamp(22px,2vw,28px)] leading-[normal] font-semibold text-black">No chapters yet</h3>
           <p className="text-[clamp(16px,1.4vw,20px)] leading-[normal] text-[#555]">Write your first one. You can keep it as a draft until it’s ready.</p>
         </div>
         <button type="button" onClick={addChapter} disabled={saving} className={filledButton}>
           <Image src="/plus-white.svg" width={20} height={20} alt="" className="shrink-0"></Image>
           Add chapter
         </button>
       </div>
     </section>
  </div>)
}
