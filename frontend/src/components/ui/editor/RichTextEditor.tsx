import type { JSX } from 'react/jsx-runtime'
import type { SuggestionKeyDownProps } from '@tiptap/suggestion'

import { EditorContent, useEditor, type JSONContent } from '@tiptap/react'
import { EditorToolbar } from './EditorToolbar'
import { getExtensions } from './extensions'
import { useCallback, useEffect, useRef } from 'react'

import styles from './RichTextEditor.module.css'

type RichTextEditorProps = {
  content?: JSONContent | null
  editable?: boolean
  placeholder?: string
  onChange?: (json: JSONContent) => void
  onSave?: (json: JSONContent) => void | Promise<void>
  onKeyDown?: (props: SuggestionKeyDownProps) => boolean
}

export function RichTextEditor({
  content,
  editable = true,
  placeholder,
  onChange,
  onSave
}: RichTextEditorProps): JSX.Element | null {
  const containerRef = useRef<HTMLDivElement>(null)
  const isDirtyRef = useRef(false)

  const onChangeRef = useRef(onChange)
  const onSaveRef = useRef(onSave)

  useEffect(() => {
    onChangeRef.current = onChange
    onSaveRef.current = onSave
  }, [onChange, onSave])

  const saveIfDirty = useCallback(async (json: JSONContent, force = false) => {
    if (!onSaveRef.current || (!force && !isDirtyRef.current)) return
    isDirtyRef.current = false

    try {
      await onSaveRef.current(json)
    } catch {
      isDirtyRef.current = true
    }
  }, [])

  const editor = useEditor({
    extensions: getExtensions({ placeholder }),
    content,
    editable,
    editorProps: {
      handleKeyDown: (view, event) => {
        const isSave = (event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 's'

        if (!isSave) return false

        event.preventDefault()
        void saveIfDirty(view.state.doc.toJSON(), true)
        return true
      }
    },
    onUpdate: ({ editor }) => {
      isDirtyRef.current = true
      onChangeRef.current?.(editor.getJSON())
    },
    onBlur: ({ editor, event }) => {
      const nextTarget = event.relatedTarget as Node | null
      // Don't save when focus moves to the toolbar inside this container
      if (nextTarget && containerRef.current?.contains(nextTarget)) return

      void saveIfDirty(editor.getJSON())
    }
  })

  useEffect(() => {
    if (!editor) return
    editor.setEditable(editable)
  }, [editor, editable])

  if (!editor) return null

  return (
    <div ref={containerRef} className={styles.container}>
      {editable && <EditorToolbar editor={editor} />}
      <EditorContent editor={editor} className={styles.editorContent} />
    </div>
  )
}
