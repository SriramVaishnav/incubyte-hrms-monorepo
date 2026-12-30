import type { LucideIcon } from "lucide-react"

import type { SelectOption } from "@/components/form/select-field"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectSeparator,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { cn } from "@/lib/utils"

const ANY = "any"

type FilterSelectProps = {
  icon: LucideIcon
  label: string
  anyLabel: string
  value: string | null
  options: SelectOption[]
  onChange: (value: string | null) => void
}

export function FilterSelect({
  icon: Icon,
  label,
  anyLabel,
  value,
  options,
  onChange,
}: FilterSelectProps) {
  return (
    <Select
      value={value ?? ANY}
      onValueChange={(selected) => onChange(selected === ANY ? null : selected)}
    >
      <SelectTrigger
        aria-label={label}
        className={cn(
          "w-full sm:w-auto",
          value &&
            "border-primary/50 bg-primary/8 font-medium dark:bg-primary/10"
        )}
      >
        <span className="flex min-w-0 items-center gap-2">
          <Icon
            className={value ? "text-primary" : "text-muted-foreground"}
          />
          <SelectValue />
        </span>
      </SelectTrigger>
      <SelectContent>
        <SelectItem value={ANY}>{anyLabel}</SelectItem>
        <SelectSeparator />
        {options.map((option) => (
          <SelectItem key={option.value} value={option.value}>
            {option.label}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  )
}
