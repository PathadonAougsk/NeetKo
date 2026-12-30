'use client'
import { useEffect, useRef, useState } from "react";
import { sourceSerif } from "@/lib/fonts";
import { Novel } from "@/lib/me";

const button = "cursor-pointer border border-[#5e5757] px-7 py-[14px] text-[20px] leading-[1.3] font-semibold whitespace-nowrap transition-colors disabled:cursor-default disabled:opacity-40";

// SubmitNovelPopup asks before submitting novel for review. It is open for as long as it is
// rendered: onClose is called when it is dismissed, onSubmitted once the novel is pending.
export default function SubmitNovelPopup({ novel, onClose, onSubmitted }: {
  novel: Novel, onClose: () => void, onSubmitted: () => void}) {
  const dialog = useRef<HTMLDialogElement>(null);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState("");

  // showModal focuses the first button, so Cancel must stay before Submit.
  useEffect(() => {
    if (!dialog.current?.open) dialog.current?.showModal();
  }, []);

  // Closing the dialog fires onClose and puts focus back on the row's button.
  const close = () => {
    if (!submitting) dialog.current?.close();
  };

  const submitNovel = async () => {
    setSubmitting(true);
    setError("");
    try {
      const response = await fetch(`/api/novel/${novel.id}`, {
        method: "PATCH",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ review_status: "pending" }),
        credentials: "include",
      });
      if (!response.ok) throw new Error(await response.text());
      onSubmitted();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not submit your novel.");
      setSubmitting(false);
    }
  };

  return (
    <dialog
      ref={dialog}
      aria-labelledby="submit-novel-heading"
      aria-describedby="submit-novel-text"
      onClose={onClose}
      onCancel={(e) => { if (submitting) e.preventDefault(); }}
      // The box fills the dialog, so a click on the dialog itself is outside the box.
      onClick={(e) => { if (e.target === e.currentTarget) close(); }}
      className={`${sourceSerif.className} m-auto w-[calc(100%-2rem)] max-w-[560px] bg-white shadow-[0px_4px_9px_0px_#00000040] backdrop:bg-black/50`}
    >
      <div className="flex flex-col gap-6 p-6 md:p-10">
        <h2 id="submit-novel-heading" className="text-[32px] leading-[1.3] font-semibold text-black">Submit for review?</h2>
        <p id="submit-novel-text" className="text-[18px] leading-[1.3] wrap-anywhere text-[#555]">
          “{novel.title}” will be sent to our moderators for review. You can’t take it back once it’s submitted.
        </p>
        {error && <p role="alert" className="text-[18px] leading-[1.3] wrap-anywhere text-[#b3261e]">{error}</p>}
        <div className="flex flex-wrap justify-end gap-4">
          <button type="button" disabled={submitting} onClick={close} className={`${button} bg-white text-[#5e5757] enabled:hover:bg-[#f0efef]`}>Cancel</button>
          <button type="button" disabled={submitting} onClick={submitNovel} className={`${button} bg-[#5e5757] text-white enabled:hover:bg-[#463f3f]`}>
            {submitting ? "Submitting…" : "Submit"}
          </button>
        </div>
      </div>
    </dialog>
  )
}
