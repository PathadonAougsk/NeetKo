'use client'

import Image from "next/image";
import Link from "next/link";
import { sourceSerif } from "@/lib/fonts";
import { Suspense, useEffect, useState } from "react";
import { getMe, type Me } from "@/lib/me";

const navItem =
  "flex h-7 w-[74px] items-center justify-center bg-[#f5f5f5] text-[22px] leading-none text-black/60 2xl:h-9 2xl:w-[105px] 2xl:text-[32px]";

const NotLoginButton = (
    <Link
      href="/auth/login"
      className="flex h-10 shrink-0 items-center bg-[#5e5757] px-5 text-base 2xl:h-14 2xl:px-7 2xl:text-[20px] leading-[1.3] font-semibold text-white"
    >
      Log in
    </Link>
)

export default function NavBar() {
  const [Me, SetMe] = useState<Me | null>(null)
  useEffect(() => {
    async function loadMe() {
      try {
        const body : Me|null = await getMe()
        SetMe(body)
      } catch {
        SetMe(null)
      }
    }
    loadMe()
  }, [])

  return (
    <header
      className={`${sourceSerif.className} mx-auto flex w-full max-w-[1358px] flex-wrap items-center justify-between gap-x-6 gap-y-2 bg-white py-2 pr-4 pl-2 sm:flex-nowrap 2xl:gap-x-8 2xl:py-[11px] 2xl:pr-[21px] 2xl:pl-[9px] shadow-[0_4px_9px_rgba(0,0,0,0.25)]`}
    >
      <nav aria-label="Main" className="flex shrink-0 items-center gap-3 sm:gap-6 2xl:gap-[34px]">
        <Link href="/" className="shrink-0">
          <Image src="/Neetko.png" loading="eager" width={75} height={76} alt="NeetKo" className="h-auto w-12 2xl:w-[75px]" />
        </Link>
        <Link href="/" className={navItem}>Home</Link>
        <a className={navItem}>Series</a>
        {Me && <Link href={`/Author/${Me.username}`} className={navItem}>Write</Link>}
      </nav>
      <div className="flex w-full min-w-0 items-center gap-3 sm:w-auto 2xl:gap-5">
        <label className="flex h-10 w-full min-w-0 items-center gap-2 bg-[#f0efef] px-3 sm:w-60 2xl:h-14 2xl:w-[340px] 2xl:gap-3 2xl:px-[18px] focus-within:outline-2 focus-within:outline-[#5e5757]">
          <Image src="/search.svg" width={22} height={22} alt="" className="size-4 shrink-0 2xl:size-[22px]" />
          <input
            type="search"
            aria-label="Search novels"
            placeholder="Search novels…"
            className="w-full min-w-0 bg-transparent text-[16px] 2xl:text-[20px] leading-[1.3] text-[#555] outline-none placeholder:text-[#555]"
          />
        </label>
        <Suspense>
          {Me ?
            <Link href={"/"} className="shrink-0">
              <Image src="/avatar.png" loading="eager" width={56} height={56} alt="Avatar" className="h-auto w-10 2xl:w-14" />
            </Link> : NotLoginButton
          }
        </Suspense>
      </div>
    </header>
  );
}
