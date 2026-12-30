'use client'
import { useEffect, useRef, useState } from "react";
import { sourceSerif } from "@/lib/fonts";
import { Novel } from "@/lib/me";

const lockSeconds = 5; // how long Delete stays locked after the popup opens

const button = "cursor-pointer border border-[#5e5757] px-7 py-[14px] text-[20px] leading-[1.3] font-semibold whitespace-nowrap transition-colors disabled:cursor-default disabled:opacity-40";

// DeleteNovelPopup asks before deleting novel. It is open for as long as it is
// rendered: onClose is called when it is dismissed, onDeleted once the novel is marked for deletion.
export default function DeleteNovelPopup({ novel, onClose, onDeleted }: {
  novel: Novel, onClose: () => void, onDeleted: (id: string) => void}) {
  const dialog = useRef<HTMLDialogElement>(null);
  const ring = useRef<SVGCircleElement>(null);
  const [secondsLeft, setSecondsLeft] = useState(lockSeconds);
  const [deleting, setDeleting] = useState(false);
  const [error, setError] = useState("");

  // showModal focuses the first button, so Cancel must stay before Delete.
  useEffect(() => {
    if (!dialog.current?.open) dialog.current?.showModal();
  }, []);

  useEffect(() => {
    if (secondsLeft === 0) return;
    const timer = setTimeout(() => setSecondsLeft(secondsLeft - 1), 1000);
    return () => clearTimeout(timer);
  }, [secondsLeft]);

  // Empty the ring over the same time. With reduced motion only the number changes.
  useEffect(() => {
    if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    const animation = ring.current?.animate(
      { strokeDashoffset: ["0", "1"] },
      { duration: lockSeconds * 1000, fill: "forwards" },
    );
    return () => animation?.cancel();
  }, []);

  // Closing the dialog fires onClose and puts focus back on the row's button.
  const close = () => {
    if (!deleting) dialog.current?.close();
  };

  const deleteNovel = async () => {
    setDeleting(true);
    setError("");
    try {
      const response = await fetch(`/api/novel/${novel.id}`, { method: "DELETE", credentials: "include" });
      if (!response.ok) throw new Error(await response.text());
      onDeleted(novel.id);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not delete your novel.");
      setDeleting(false);
    }
  };

  return (
    <dialog
      ref={dialog}
      aria-labelledby="delete-novel-heading"
      aria-describedby="delete-novel-text"
      onClose={onClose}
      onCancel={(e) => { if (deleting) e.preventDefault(); }}
      // The box fills the dialog, so a click on the dialog itself is outside the box.
      onClick={(e) => { if (e.target === e.currentTarget) close(); }}
      className={`${sourceSerif.className} m-auto w-[calc(100%-2rem)] max-w-[560px] bg-white shadow-[0px_4px_9px_0px_#00000040] backdrop:bg-black/50`}
    >
      <div className="flex flex-col gap-6 p-6 md:p-10">
        <h2 id="delete-novel-heading" className="text-[32px] leading-[1.3] font-semibold text-black">Delete novel?</h2>
        <p id="delete-novel-text" className="text-[18px] leading-[1.3] wrap-anywhere text-[#555]">
          “{novel.title}” will be removed from your novels and from search. You can restore it within 90 days. After that, it’s permanently deleted.
        </p>
        {error && <p role="alert" className="text-[18px] leading-[1.3] wrap-anywhere text-[#b3261e]">{error}</p>}
        <div className="flex flex-wrap justify-end gap-4">
          <button type="button" disabled={deleting} onClick={close} className={`${button} bg-white text-[#5e5757] enabled:hover:bg-[#f0efef]`}>Cancel</button>
          <button type="button" disabled={deleting || secondsLeft > 0} onClick={deleteNovel} className={`${button} flex min-w-[170px] items-center justify-center gap-[10px] bg-[#5e5757] text-white enabled:hover:bg-[#463f3f]`}>
            {secondsLeft > 0 && (
              <span aria-hidden="true" className="relative flex size-[26px] items-center justify-center text-[14px] leading-none">
                <svg viewBox="0 0 26 26" fill="none" stroke="currentColor" strokeWidth={2} className="absolute inset-0 -rotate-90">
                  <circle cx={13} cy={13} r={12} className="opacity-30" />
                  <circle ref={ring} cx={13} cy={13} r={12} pathLength={1} strokeDasharray={1} />
                </svg>
                {secondsLeft}
              </span>
            )}
            Delete
          </button>
        </div>
      </div>
    </dialog>
  )
}
