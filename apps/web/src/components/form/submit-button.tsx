import type { ComponentProps } from "react"
import { Loader2Icon } from "lucide-react"

import { Button } from "@/components/ui/button"

type SubmitButtonProps = ComponentProps<typeof Button> & { isPending: boolean }

export function SubmitButton({
  isPending,
  disabled,
  children,
  ...buttonProps
}: SubmitButtonProps) {
  return (
    <Button type="submit" disabled={isPending || disabled} {...buttonProps}>
      {isPending && <Loader2Icon className="animate-spin" />}
      {children}
    </Button>
  )
}
