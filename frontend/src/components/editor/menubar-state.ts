import { Editor } from "@tiptap/core";
import { EditorStateSnapshot } from "@tiptap/react";

export function selectMenuBarState({ editor }: EditorStateSnapshot<Editor>) {
  const can = editor.can()
  return {
    canUndo: can.undo(),
    canRedo: can.redo(),
    headingLevel: editor.isActive('heading') ? Number(editor.getAttributes('heading').level) : 0,
    isBold: editor.isActive('bold'),
    canBold: can.toggleBold(),
    isItalic: editor.isActive('italic'),
    canItalic: can.toggleItalic(),
    isUnderline: editor.isActive('underline'),
    canUnderline: can.toggleUnderline(),
    isStrike: editor.isActive('strike'),
    canStrike: can.toggleStrike(),
    isBulletList: editor.isActive('bulletList'),
    isOrderedList: editor.isActive('orderedList'),
  }
}

export type MenuBarState = ReturnType<typeof selectMenuBarState>
