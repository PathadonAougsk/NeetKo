import type { ReactNode } from "react";
import { Editor } from "@tiptap/core";
import { useEditorState } from "@tiptap/react";
import { selectMenuBarState } from "./menubar-state";

type MenuButtonProps = {
  label: string
  onClick: () => void
  active?: boolean
  disabled?: boolean
  children: ReactNode
}

const MenuButton = ({ label, onClick, active, disabled, children }: MenuButtonProps) => (
  <button
    type="button"
    title={label}
    aria-label={label}
    aria-pressed={active}
    onClick={onClick}
    disabled={disabled}
    className={`menu-button ${active ? 'is-active' : ''}`}
  >
    {children}
  </button>
)

const Icon = ({ d }: { d: string }) => (
  <svg
    viewBox="0 0 24 24"
    className="size-4"
    fill="none"
    stroke="currentColor"
    strokeWidth={2}
    strokeLinecap="round"
    strokeLinejoin="round"
    aria-hidden="true"
  >
    <path d={d} />
  </svg>
)

export const MenuBar = ({ editor }: { editor: Editor }) => {
  const state = useEditorState({ editor, selector: selectMenuBarState })

  const setTextStyle = (level: number) => {
    const chain = editor.chain().focus()
    if (level === 1 || level === 2 || level === 3) {
      chain.setHeading({ level }).run()
    } else {
      chain.setParagraph().run()
    }
  }

  return (
    <div className="menu">
      <MenuButton label="Undo" onClick={() => editor.chain().focus().undo().run()} disabled={!state.canUndo}>
        <Icon d="M9 14 4 9l5-5M4 9h10a6 6 0 0 1 0 12h-3" />
      </MenuButton>
      <MenuButton label="Redo" onClick={() => editor.chain().focus().redo().run()} disabled={!state.canRedo}>
        <Icon d="m15 14 5-5-5-5M20 9H10a6 6 0 0 0 0 12h3" />
      </MenuButton>

      <span className="menu-divider" />

      <select
        className="menu-select"
        aria-label="Text style"
        value={state.headingLevel}
        onChange={(event) => setTextStyle(Number(event.target.value))}
      >
        <option value={0}>Normal text</option>
        <option value={1}>Heading 1</option>
        <option value={2}>Heading 2</option>
        <option value={3}>Heading 3</option>
        {state.headingLevel > 3 && (
          <option value={state.headingLevel}>Heading {state.headingLevel}</option>
        )}
      </select>

      <span className="menu-divider" />
      <MenuButton label="Bold" onClick={() => editor.chain().focus().toggleBold().run()} active={state.isBold} disabled={!state.canBold}>
        B
      </MenuButton>
      <MenuButton label="Italic" onClick={() => editor.chain().focus().toggleItalic().run()} active={state.isItalic} disabled={!state.canItalic}>
        <span className="italic">I</span>
      </MenuButton>
      <MenuButton label="Underline" onClick={() => editor.chain().focus().toggleUnderline().run()} active={state.isUnderline} disabled={!state.canUnderline}>
        <span className="underline">U</span>
      </MenuButton>
      <MenuButton label="Strikethrough" onClick={() => editor.chain().focus().toggleStrike().run()} active={state.isStrike} disabled={!state.canStrike}>
        <span className="line-through">S</span>
      </MenuButton>

      <span className="menu-divider" />

      <MenuButton label="Bullet list" onClick={() => editor.chain().focus().toggleBulletList().run()} active={state.isBulletList}>
        <Icon d="M9 6h12M9 12h12M9 18h12M4 6h.01M4 12h.01M4 18h.01" />
      </MenuButton>
      <MenuButton label="Numbered list" onClick={() => editor.chain().focus().toggleOrderedList().run()} active={state.isOrderedList}>
        <Icon d="M10 6h11M10 12h11M10 18h11M4 4h1v6M4 10h2M6 20H4c0-2 2-2 2-4 0-1-1-1.5-2-1" />
      </MenuButton>
    </div>
  )
}
