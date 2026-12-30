import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { cleanup, render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, describe, expect, it, vi } from "vitest"

import { SalaryDialog } from "@/components/employees/salary-dialog"
import type { Employee } from "@/lib/types"

const employee = {
  id: 7,
  firstName: "Yui",
  lastName: "Sato",
  jobTitle: "Engineer",
  hiredOn: "2024-01-01",
  isActive: true,
  annualAmountMinor: 5_000_000,
  annualAmountUsd: 33_500,
  salarySince: "2024-01-01",
  currencyCode: "JPY",
  minorUnitDigits: 0,
} as Employee

function renderDialog() {
  const fetchMock = vi.fn(async () => Response.json(employee))
  vi.stubGlobal("fetch", fetchMock)
  const onClose = vi.fn()
  render(
    <QueryClientProvider client={new QueryClient()}>
      <SalaryDialog employee={employee} onClose={onClose} />
    </QueryClientProvider>
  )
  return { fetchMock, onClose }
}

async function enterSalary(amount: string) {
  const input = screen.getByLabelText("Annual salary (JPY)")
  await userEvent.clear(input)
  await userEvent.type(input, amount)
}

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

describe("SalaryDialog", () => {
  it("closes at once and sends the change", async () => {
    const { fetchMock, onClose } = renderDialog()
    await enterSalary("5500000")
    expect(screen.getByText(/\+10\.0%/)).toBeTruthy()
    await userEvent.click(screen.getByRole("button", { name: "Save salary" }))

    expect(onClose).toHaveBeenCalled()
    await vi.waitFor(() => expect(fetchMock).toHaveBeenCalled())
    const [url, init] = fetchMock.mock.calls[0] as unknown as [string, RequestInit]
    expect(url).toBe("/api/hrms/employees/7/salaries")
    expect(JSON.parse(String(init.body))).toMatchObject({
      annualAmountMinor: 5_500_000,
      reason: "annual_review",
    })
  })

  it("warns about unusually large changes", async () => {
    renderDialog()
    await enterSalary("50000000")
    expect(screen.getByText(/large change/)).toBeTruthy()
  })

  it.each([
    ["5000.5", "Enter a whole amount above zero"],
    ["5000000", "This is already the current salary"],
  ])("rejects %s", async (amount, message) => {
    const { fetchMock, onClose } = renderDialog()
    await enterSalary(amount)
    await userEvent.click(screen.getByRole("button", { name: "Save salary" }))
    expect(screen.getByText(message)).toBeTruthy()
    expect(onClose).not.toHaveBeenCalled()
    expect(fetchMock).not.toHaveBeenCalled()
  })
})
