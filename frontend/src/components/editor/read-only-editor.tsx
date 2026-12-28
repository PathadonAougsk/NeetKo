'use client'

import { EditorContent, useEditor } from '@tiptap/react'
import StarterKit from '@tiptap/starter-kit'
import { sourceSerif } from '@/lib/fonts'

export default function ReadOnlyEditor({ content }: { content: string }) {
  const editor = useEditor({
    extensions: [StarterKit],
    content,
    immediatelyRender: false,
    editable: false
  })

  if (!editor){return null}

  return (
    <EditorContent
      editor={editor}
      className={`${sourceSerif.className} text-[clamp(18px,1.7vw,24px)] leading-[1.75] wrap-break-word text-[#2b2828] [&_p:not(:last-child)]:mb-6`}
    />
  )
}
