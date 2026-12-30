import { ChevronLeftIcon, ChevronRightIcon } from "lucide-react"

import { Button } from "@/components/ui/button"
import { formatCount } from "@/lib/format"

type PaginationProps = {
  page: number
  lastPage: number
  pageSize: number
  total: number
  onPage: (page: number) => void
}

export function Pagination({
  page,
  lastPage,
  pageSize,
  total,
  onPage,
}: PaginationProps) {
  const firstRow = (page - 1) * pageSize + 1
  const lastRow = Math.min(page * pageSize, total)

  return (
    <div className="flex items-center justify-between gap-4 border-t px-4 py-3 text-sm text-muted-foreground">
      <p className="tabular-nums">
        {formatCount(firstRow)}–{formatCount(lastRow)} of {formatCount(total)}
      </p>
      <div className="flex items-center gap-2">
        <span className="hidden tabular-nums sm:inline">
          Page {formatCount(page)} of {formatCount(lastPage)}
        </span>
        <Button
          variant="outline"
          size="icon"
          aria-label="Previous page"
          disabled={page <= 1}
          onClick={() => onPage(page - 1)}
        >
          <ChevronLeftIcon />
        </Button>
        <Button
          variant="outline"
          size="icon"
          aria-label="Next page"
          disabled={page >= lastPage}
          onClick={() => onPage(page + 1)}
        >
          <ChevronRightIcon />
        </Button>
      </div>
    </div>
  )
}
