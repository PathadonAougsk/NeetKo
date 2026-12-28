"use client"

import Image from "next/image";
import { useEffect, useState } from "react";
import { getTags, type Tag } from "@/lib/novel";

// TagPicker shows the chosen tags and a menu to add one of the others.
export default function TagPicker({ selected, onChange }: { selected: Tag[], onChange: (tags: Tag[]) => void }) {
  const [tags, setTags] = useState<Tag[] | Error | undefined>(undefined);

  useEffect(() => {
    getTags().then(setTags, () => setTags(new Error("Could not load tags")));
  }, []);

  const available = Array.isArray(tags) ? tags.filter((tag) => !selected.some((s) => s.id === tag.id)) : [];
  let menuLabel = "Add tag";
  if (tags === undefined) menuLabel = "Loading tags…";
  else if (tags instanceof Error) menuLabel = tags.message;
  else if (available.length === 0) menuLabel = "No more tags";

  return (<div role="group" aria-labelledby="tags-label" className="flex min-w-0 flex-1 flex-col gap-2">
     <p id="tags-label" className="text-[18px] leading-[23px] font-semibold text-[#555]">Tags</p>
     <div className="flex min-h-14 w-full flex-wrap items-center gap-x-4 gap-y-2 bg-[#f0efef] px-4 py-2">
       {selected.map((tag) => (
         <button
           key={tag.id}
           type="button"
           aria-label={`Remove ${tag.title}`}
           onClick={() => onChange(selected.filter((s) => s.id !== tag.id))}
           className="flex cursor-pointer items-center gap-1.5 bg-white px-2.5 py-1 text-[18px] leading-[normal] text-[#555]"
         >
           {tag.title}
           <span aria-hidden="true">×</span>
         </button>
       ))}
       <div className="relative flex items-center gap-1.5 has-focus-visible:outline-2 has-focus-visible:outline-[#5e5757]">
         <Image src="/plus-gray.svg" width={16} height={16} alt="" className="shrink-0"></Image>
         <span className="text-[20px] leading-[normal] text-[#555]">Add tag</span>
         {/* The invisible select covers the label, so clicking it opens the native menu */}
         <select
           aria-label="Add tag"
           value=""
           onChange={(e) => {
             const tag = available.find((t) => t.id === e.target.value);
             if (tag) onChange([...selected, tag]);
           }}
           className="absolute inset-0 w-full cursor-pointer opacity-0"
         >
           <option value="" disabled>{menuLabel}</option>
           {available.map((tag) => <option key={tag.id} value={tag.id}>{tag.title}</option>)}
         </select>
       </div>
     </div>
  </div>)
}
