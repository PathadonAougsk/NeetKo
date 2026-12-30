'use client'
import Image from "next/image";
import { useEffect, useRef, useState } from "react";
import { getTags, Tag } from "@/lib/me";

function Nsfw() {
  return <span className="border border-[#991b1b] px-1 text-[14px] leading-[1.3] text-[#991b1b]">NSFW</span>
}

// TagPicker shows the selected tags and a list to add or remove them.
// The list is loaded the first time it is opened, and again if that failed.
export default function TagPicker({ selected, onChange }: { selected: Tag[], onChange: (tags: Tag[]) => void }) {
  const root = useRef<HTMLDivElement>(null);
  const addButton = useRef<HTMLButtonElement>(null);
  const [open, setOpen] = useState(false);
  const [tags, setTags] = useState<Tag[] | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!open) return;
    const closeOutside = (e: PointerEvent) => {
      if (!root.current?.contains(e.target as Node)) setOpen(false);
    };
    document.addEventListener("pointerdown", closeOutside);
    return () => document.removeEventListener("pointerdown", closeOutside);
  }, [open]);

  const loadTags = async () => {
    setError("");
    try {
      const loaded = await getTags();
      if (loaded) setTags(loaded);
      else setError("Please log in to choose tags.");
    } catch {
      setError("Could not load tags");
    }
  };

  const toggleOpen = () => {
    if (!open && !tags) loadTags();
    setOpen(!open);
  };

  const isSelected = (tag: Tag) => selected.some((t) => t.id === tag.id);
  const remove = (tag: Tag) => onChange(selected.filter((t) => t.id !== tag.id));
  const toggle = (tag: Tag) => isSelected(tag) ? remove(tag) : onChange([...selected, tag]);

  return (
    <div
      ref={root}
      role="group"
      aria-label="Tags"
      className="relative"
      onKeyDown={(e) => {
        if (e.key !== "Escape" || !open) return;
        setOpen(false);
        addButton.current?.focus();
      }}
      // Tabbing out of the picker closes the list.
      onBlur={(e) => { if (e.relatedTarget && !e.currentTarget.contains(e.relatedTarget)) setOpen(false); }}
    >
      <div className="flex min-h-14 w-full flex-wrap items-center gap-2 bg-[#f0efef] px-4 py-2 text-[20px]">
        {selected.map((tag) => (
          <span key={tag.id} className="flex items-center gap-2 border border-[#d9d9d9] bg-white py-1 pl-3 text-[18px] leading-[1.3] text-[#555]">
            {tag.title}
            {tag.nsfw && <Nsfw />}
            <button
              type="button"
              aria-label={`Remove ${tag.title}`}
              // This button disappears, so move the focus to one that stays.
              onClick={() => { remove(tag); addButton.current?.focus(); }}
              className="cursor-pointer px-2 text-[#5e5757] hover:text-black"
            >
              <span aria-hidden="true">×</span>
            </button>
          </span>
        ))}
        <button ref={addButton} type="button" aria-expanded={open} onClick={toggleOpen} className="flex cursor-pointer items-center gap-[6px] text-[#555] hover:underline">
          <Image src="/plus-gray.svg" width={16} height={16} alt=""></Image>
          Add tag
        </button>
      </div>
      {open && (
        <div className="absolute top-full left-0 z-10 mt-1 flex max-h-[300px] w-full max-w-[360px] flex-col overflow-y-auto border border-[#d9d9d9] bg-white shadow-[0px_4px_9px_0px_#00000040]">
          {error ? (
            <p role="alert" className="px-4 py-3 text-[18px] leading-[1.3] text-[#b3261e]">{error}</p>
          ) : !tags ? (
            <p className="px-4 py-3 text-[18px] leading-[1.3] text-[#555]">Loading tags…</p>
          ) : tags.length === 0 ? (
            <p className="px-4 py-3 text-[18px] leading-[1.3] text-[#555]">There are no tags yet.</p>
          ) : tags.map((tag) => (
            <button
              key={tag.id}
              type="button"
              aria-pressed={isSelected(tag)}
              onClick={() => toggle(tag)}
              className="flex shrink-0 cursor-pointer items-center gap-2 px-4 py-[10px] text-left text-[18px] leading-[1.3] text-[#555] outline-offset-[-2px] transition-colors hover:bg-[#f0efef] aria-pressed:font-semibold aria-pressed:text-black"
            >
              <span aria-hidden="true" className="w-5">{isSelected(tag) && "✓"}</span>
              {tag.title}
              {tag.nsfw && <Nsfw />}
            </button>
          ))}
        </div>
      )}
    </div>
  )
}
