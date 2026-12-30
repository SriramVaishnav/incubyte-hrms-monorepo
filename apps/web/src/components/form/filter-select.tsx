import type { SelectOption } from "@/components/form/select-field"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { cn } from "@/lib/utils"

const ANY = "any"

type FilterSelectProps = {
  label: string
  anyLabel: string
  value: string | null
  options: SelectOption[]
  onChange: (value: string | null) => void
}

export function FilterSelect({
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
        className={cn("w-full sm:w-auto", value && "border-primary/50")}
      >
        <SelectValue />
      </SelectTrigger>
      <SelectContent>
        <SelectItem value={ANY}>{anyLabel}</SelectItem>
        {options.map((option) => (
          <SelectItem key={option.value} value={option.value}>
            {option.label}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  )
}
