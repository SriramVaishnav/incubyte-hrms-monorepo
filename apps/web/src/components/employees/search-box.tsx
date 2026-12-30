"use client"

import { useEffect, useRef, useState } from "react"
import { SearchIcon } from "lucide-react"

import { Input } from "@/components/ui/input"

const SEARCH_DELAY = 300

type SearchBoxProps = { value: string; onSearch: (search: string) => void }

export function SearchBox({ value, onSearch }: SearchBoxProps) {
  const [draft, setDraft] = useState(value)
  const [lastValue, setLastValue] = useState(value)
  const inputRef = useRef<HTMLInputElement>(null)

  if (value !== lastValue) {
    setLastValue(value)
    if (value !== draft.trim()) {
      setDraft(value)
    }
  }

  useEffect(() => {
    if (draft.trim() === value) {
      return
    }
    const timer = setTimeout(() => onSearch(draft.trim()), SEARCH_DELAY)
    return () => clearTimeout(timer)
  }, [draft, onSearch, value])

  useEffect(() => {
    function focusSearch(event: KeyboardEvent) {
      const isTyping =
        event.target instanceof HTMLElement &&
        event.target.closest("input, textarea, [role=dialog]")
      if (event.key === "/" && !isTyping) {
        event.preventDefault()
        inputRef.current?.focus()
      }
    }
    document.addEventListener("keydown", focusSearch)
    return () => document.removeEventListener("keydown", focusSearch)
  }, [])

  return (
    <div className="relative w-full sm:w-72">
      <SearchIcon className="pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground" />
      <Input
        ref={inputRef}
        type="search"
        aria-label="Search employees"
        placeholder="Search name, email, title or ID"
        className="px-8"
        value={draft}
        onChange={(event) => setDraft(event.target.value)}
      />
      {!draft && (
        <kbd className="pointer-events-none absolute top-1/2 right-2 hidden -translate-y-1/2 rounded border bg-muted px-1.5 text-xs text-muted-foreground sm:block">
          /
        </kbd>
      )}
    </div>
  )
}
