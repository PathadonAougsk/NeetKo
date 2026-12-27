import TextEditor from '@/components/editor/text-editor'
import { Suspense } from 'react'

export default function EditorPage() {
  return (
    <Suspense>
      <TextEditor></TextEditor>
    </Suspense>
  )
}
