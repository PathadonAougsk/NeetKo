import Image from 'next/image'
import Link from 'next/link'
import type { ReactNode, SubmitEvent } from 'react'
import { sourceSerif } from '@/lib/fonts'

type AuthCardProps = {
  title: string
  subtitle: string
  error: string
  submitLabel: string
  onSubmit: (e: SubmitEvent<HTMLFormElement>) => void
  /** The form fields. */
  children: ReactNode
  /** Shown under the submit button. */
  footer: ReactNode
  /** Tightens a long form on shorter windows so the cat's head stays visible. */
  dense?: boolean
}

export default function AuthCard({ title, subtitle, error, submitLabel, onSubmit, children, footer, dense }: AuthCardProps) {
  const denseClasses = dense
    ? 'md:[@media(max-height:1000px)]:p-8 md:[@media(max-height:1000px)]:[--card-gap:12px] md:[@media(max-height:1000px)]:[--field-height:44px]'
    : ''

  return (
    <main className={`${sourceSerif.className} relative mx-auto w-full max-w-[1358px] md:grid md:justify-items-center md:py-(--pad) md:[--pad:clamp(0px,calc((100svh-1287px)/2),45px)] md:[@media(max-height:800px)]:-my-10`}>
      <Image
        src="/cat.png"
        width={841}
        height={1159}
        alt=""
        loading="eager"
        className="mx-auto h-auto w-full md:col-start-1 md:row-start-1 md:w-[clamp(560px,calc((100svh-128px)*0.7252),840.5px)] md:[@media(max-height:800px)]:w-[520px]"
      />
      <Link href="/" className="absolute top-0 left-0 flex items-center gap-2 text-[20px] leading-[25px] text-[#555] md:top-(--pad)">
        <Image src="/chevron-left.svg" width={20} height={20} alt="" />
        Home
      </Link>
      <div className={`relative mx-auto -mt-[75%] flex w-full max-w-[520px] flex-col gap-(--card-gap) bg-white p-6 shadow-[0_4px_9px_rgba(0,0,0,0.25)] [--card-gap:20px] [--field-height:56px] sm:p-10 md:col-start-1 md:row-start-1 md:mt-0 md:mb-7 md:self-end md:[@media(max-height:800px)]:max-w-[460px] md:[@media(max-height:800px)]:p-8 ${denseClasses}`}>
        <div className="flex flex-col gap-1">
          <h1 className="text-[40px] leading-[50px] font-semibold text-black">{title}</h1>
          <p className="text-[18px] leading-[26px] text-[#555]">{subtitle}</p>
        </div>
        {error && (
          <p
            role="alert"
            className="border-l-4 border-[#5e5757] bg-[#f5f5f5] py-3.5 pr-4 pl-5 text-[18px] leading-[26px] font-semibold text-black"
          >
            {error}
          </p>
        )}
        <form onSubmit={onSubmit} className="flex flex-col gap-(--card-gap)">
          {children}
          <button
            type="submit"
            className="w-full cursor-pointer bg-[#5e5757] px-7 py-3.5 text-[20px] leading-[1.3] font-semibold text-white"
          >
            {submitLabel}
          </button>
        </form>
        {footer}
      </div>
    </main>
  )
}
