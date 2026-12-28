"use client"

import Image from "next/image";
import { useEffect, useState, type ChangeEvent } from "react";

// CoverUpload lets the author pick a cover image and previews it.
export default function CoverUpload({ onChange }: { onChange: (file: File) => void }) {
  const [preview, setPreview] = useState<string | null>(null);

  // Free the previous preview when it is replaced or the page is left
  useEffect(() => () => {
    if (preview) URL.revokeObjectURL(preview);
  }, [preview]);

  function handleChange(e: ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    if (!file) return;
    setPreview(URL.createObjectURL(file));
    onChange(file);
  }

  return (<label className="relative flex aspect-[288/450] w-full max-w-[288px] shrink-0 cursor-pointer flex-col items-center justify-center gap-2 self-center overflow-hidden border border-dashed border-[#767676] bg-[#f5f5f5] text-center focus-within:outline-2 focus-within:outline-[#5e5757] lg:w-[288px] lg:self-start">
     <input type="file" accept="image/jpeg,image/png" onChange={handleChange} className="sr-only" />
     <Image src="/upload.svg" width={32} height={32} alt="" className="shrink-0"></Image>
     <span className="text-[20px] leading-[normal] font-semibold text-[#5e5757]">Upload cover</span>
     <span className="text-[16px] leading-[normal] text-[#6b6b6b]">JPG or PNG, 800 × 1250 px</span>
     {preview && <Image src={preview} alt="Cover preview" fill unoptimized className="object-cover"></Image>}
  </label>)
}
