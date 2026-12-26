'use client'

import { EditorContent, useEditor } from '@tiptap/react'
import StarterKit from '@tiptap/starter-kit'
import './styles.css'
import { MenuBar } from './menubar'

export default function TextEditor() {
  const editor = useEditor({
    extensions: [StarterKit],
    content: '<p>Hello World!</p>',
    immediatelyRender: false,
  })

  if (!editor){return null}

  return (
    <>
      <div className="editor">
        <MenuBar editor={editor}></MenuBar>
        <EditorContent editor={editor} />
      </div>
    </>
  )
}
