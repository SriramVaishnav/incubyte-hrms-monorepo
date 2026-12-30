import type { SelectOption } from "@/components/form/select-field"
import type { ReferenceData } from "@/lib/types"

export function toOptions(data: ReferenceData | undefined) {
  const byId = (item: { id: number; name: string }): SelectOption => ({
    value: String(item.id),
    label: item.name,
  })
  return {
    departments: (data?.departments ?? []).map(byId),
    jobLevels: (data?.jobLevels ?? []).map(byId),
    countries: (data?.countries ?? []).map(({ code, name }) => ({
      value: code,
      label: name,
    })),
  }
}
