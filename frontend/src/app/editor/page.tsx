import TextEditor from '@/components/editor/editor'
import { Suspense } from 'react'

export default function Home() {
  return (
    <Suspense>
      <TextEditor></TextEditor>
    </Suspense>
  )
}
