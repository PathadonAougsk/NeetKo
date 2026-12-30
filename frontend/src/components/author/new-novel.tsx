'use client'
import Image from "next/image";
import { useRouter } from "next/navigation";
import { useState, type ChangeEvent, type SyntheticEvent } from "react";
import { sourceSerif } from "@/lib/fonts";

const maxDescription = 1000;
const maxCoverSize = 2 * 1024 * 1024; // 2 MB, the same as maxAvatarSize in the backend

const button = "border border-[#5e5757] px-7 py-[14px] text-[20px] leading-[1.3] font-semibold whitespace-nowrap";
const label = "text-[18px] leading-[1.3] font-semibold text-[#555]";
const field = "w-full bg-[#f0efef] px-4 text-[20px] text-black placeholder:text-[#6b6b6b]";
const focus = "focus-within:outline-2 focus-within:outline-[#5e5757]";

export default function NewNovel() {
  const router = useRouter();
  const [title, setTitle] = useState("")
  const [cover, setCover] = useState<string | null>(null);
  const [file, setFile] = useState<File | null>(null);
  const [description, setDescription] = useState("");
  const [novelId, setNovelId] = useState<string | null>(null); // set once the novel is created
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");

  const pickCover = (e: ChangeEvent<HTMLInputElement>) => {
    const picked = e.target.files?.[0];
    if (!picked) return;
    // The file dialog can still be switched to show all files.
    if (picked.type !== "image/png" && picked.type !== "image/jpeg") {
      e.target.value = "";
      setError("The cover must be a JPG or PNG image.");
      return;
    }
    if (picked.size === 0 || picked.size > maxCoverSize) {
      e.target.value = "";
      setError(picked.size === 0 ? "This file is empty." : "The cover must be 2 MB or smaller.");
      return;
    }
    setError("");
    if (cover) URL.revokeObjectURL(cover);
    setCover(URL.createObjectURL(picked));
    setFile(picked);
  };

  const UploadInformation = (async () => {
    // If an earlier try created the novel but its cover failed, update that novel.
    const response = await fetch(novelId ? `/api/novel/${novelId}` : "/api/novel", {
      method: novelId ? "PATCH" : "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify({
        "title": title,
        "description": description,
      }),
      credentials: "include"
    })


    if (!response.ok) throw new Error(await response.text())
    const { id }: { id: string } = await response.json()
    setNovelId(id)

    if (file) {
      const presign = await fetch(`/api/novel/${id}/cover/presign`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ size: file.size, type: file.type }),
        credentials: "include",
      })
      if (!presign.ok) throw new Error(await presign.text())
      const { url, headers }: { url: string; headers: Record<string, string> } = await presign.json()

      const upload = await fetch(url, { method: "PUT", headers, body: file })
      if (!upload.ok) throw new Error("Could not upload cover")

      const saved = await fetch(`/api/novel/${id}/cover`, { method: "PUT", credentials: "include" })
      if (!saved.ok) throw new Error(await saved.text())
    }
  })

  const submit = async (e: SyntheticEvent<HTMLFormElement>) => {
    e.preventDefault();
    if (saving) return;
    setSaving(true);
    setError("");
    try {
      await UploadInformation();
      router.back();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Something went wrong");
    } finally {
      setSaving(false);
    }
  };

  return (
    <form onSubmit={submit} className={`${sourceSerif.className} mx-auto mt-12 flex w-full max-w-[1358px] flex-col gap-8 bg-white p-6 shadow-[0px_4px_9px_0px_#00000040] md:p-14`}>
      <div className="flex w-full flex-wrap items-center gap-6">
        <div className="flex flex-1 flex-col gap-1">
          <h1 className="text-[40px] leading-[1.3] font-semibold whitespace-nowrap text-black">New novel</h1>
          <p className="text-[18px] leading-[1.3] text-[#555] sm:whitespace-nowrap">Add a title and one chapter to submit.</p>
        </div>
        <div className="flex flex-wrap gap-4">
          <button type="button" onClick={() => router.back()} className={`${button} cursor-pointer bg-white text-[#5e5757] transition-colors hover:bg-[#f0efef]`}>Cancel</button>
          <button type="submit" disabled={saving} className={`${button} bg-[#5e5757] text-white disabled:opacity-40`}>Submit for review</button>
        </div>
      </div>
      {error && <p role="alert" className="text-[18px] leading-[1.3] text-[#b3261e]">{error}</p>}
      <div className="flex w-full flex-col gap-8 lg:flex-row lg:gap-12">
        <label className={`relative flex h-[450px] w-full max-w-[288px] shrink-0 cursor-pointer flex-col items-center justify-center gap-2 self-center overflow-hidden border border-dashed border-[#767676] bg-[#f5f5f5] transition-colors hover:bg-[#ebebeb] lg:self-start ${focus}`}>
          <input type="file" name="cover" accept="image/png,image/jpeg" aria-label="Upload cover" onChange={pickCover} className="sr-only" />
          {cover ? (
            <Image src={cover} fill unoptimized alt="Cover preview" className="object-cover"></Image>
          ) : (
            <>
              <Image src="/upload.svg" width={32} height={32} alt=""></Image>
              <span className="text-[20px] leading-[1.3] font-semibold text-[#5e5757]">Upload cover</span>
              <span className="text-[16px] leading-[1.3] text-[#6b6b6b]">JPG or PNG, 800 × 1250 px</span>
            </>
          )}
        </label>
        <div className="flex min-w-0 flex-1 flex-col gap-6">
          <div className="flex flex-col gap-2">
            <label htmlFor="title" className={label}>Title</label>
            <input
              id="title"
              name="title"
              required
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              type="text"
              placeholder="Novel title"
              className={`${field} h-14 outline-[#5e5757] focus:outline-2`}
            />
          </div>
          <div className="flex flex-col gap-2">
            <p className={label}>Tags</p>
            <div className={`${field} flex h-14 items-center`}>
              <button type="button" className="flex cursor-pointer items-center gap-[6px] text-[#555] hover:underline">
                <Image src="/plus-gray.svg" width={16} height={16} alt=""></Image>
                Add tag
              </button>
            </div>
          </div>
          <div className="flex flex-1 flex-col gap-2">
            <label htmlFor="description" className={label}>Description</label>
            <div className={`${field} flex min-h-[180px] flex-1 flex-col py-4 ${focus}`}>
              <textarea
                id="description"
                name="description"
                placeholder="What’s your story about?"
                maxLength={maxDescription}
                value={description}
                onChange={(e) => setDescription(e.target.value)}
                className="w-full flex-1 resize-none bg-transparent leading-[30px] outline-none placeholder:text-[#6b6b6b]"
              />
              <p className="text-right text-[16px] leading-[1.3] text-[#6b6b6b]">{description.length} / {maxDescription}</p>
            </div>
          </div>
        </div>
      </div>
    </form>
  )
}
