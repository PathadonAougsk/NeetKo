import Image from 'next/image'
import { useState, type ComponentProps, type ReactNode } from 'react'

type AuthFieldProps = ComponentProps<'input'> & {
  name: string
  label: string
  invalid?: boolean
  hint?: string
  /** Shown at the right end of the label row. */
  labelAside?: ReactNode
}

/** A labelled input. With type="password" it also gets a show password button. */
export default function AuthField({ name, label, invalid = false, hint, labelAside, type, ...inputProps }: AuthFieldProps) {
  const [showPassword, setShowPassword] = useState(false)
  const isPassword = type === 'password'
  const hintId = hint ? `${name}-hint` : undefined

  return (
    <div className="flex flex-col gap-2">
      <div className="flex justify-between text-[18px] leading-[23px] text-[#555]">
        <label htmlFor={name} className="font-semibold">{label}</label>
        {labelAside}
      </div>
      <div
        className={`flex h-(--field-height) w-full items-center gap-2 border bg-[#f0efef] px-[15px] focus-within:outline-2 focus-within:outline-[#5e5757] ${invalid ? 'border-[#5e5757]' : 'border-transparent'}`}
      >
        <input
          {...inputProps}
          id={name}
          name={name}
          type={isPassword && showPassword ? 'text' : type}
          aria-invalid={invalid}
          aria-describedby={hintId}
          className="w-full min-w-0 flex-1 bg-transparent text-[20px] text-black outline-none placeholder:text-[#6b6b6b]"
        />
        {isPassword && (
          <button
            type="button"
            aria-label="Show password"
            aria-pressed={showPassword}
            onClick={() => setShowPassword(!showPassword)}
            className="shrink-0 cursor-pointer"
          >
            <Image src="/eye.svg" width={20} height={20} alt="" />
          </button>
        )}
      </div>
      {hint && <p id={hintId} className="text-[16px] leading-5 text-[#6b6b6b]">{hint}</p>}
    </div>
  )
}
