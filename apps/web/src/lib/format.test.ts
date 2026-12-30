import { describe, expect, it } from "vitest"

import {
  formatDate,
  formatMoney,
  formatSignedPercent,
  parseMoney,
  toMoneyInput,
} from "@/lib/format"

describe("parseMoney", () => {
  it.each([
    ["85000", 2, 8_500_000],
    ["85,000.5", 2, 8_500_050],
    ["19.99", 2, 1_999],
    ["5400000", 0, 5_400_000],
  ])("reads %s with %i decimals", (input, digits, expected) => {
    expect(parseMoney(input, digits)).toBe(expected)
  })

  it.each([
    ["", 2],
    ["0", 2],
    ["-5", 2],
    ["1.234", 2],
    ["100.5", 0],
    ["abc", 2],
    ["99999999999999999999", 2],
  ])("rejects %s with %i decimals", (input, digits) => {
    expect(parseMoney(input, digits)).toBeNull()
  })

  it("round trips through the input format", () => {
    expect(parseMoney(toMoneyInput(8_500_050, 2), 2)).toBe(8_500_050)
  })
})

describe("display formats", () => {
  it("respects currencies without decimals", () => {
    expect(formatMoney(5_400_000, "JPY", 0)).toBe("¥5,400,000")
    expect(formatMoney(8_500_000, "USD", 2)).toBe("$85,000")
    expect(formatMoney(8_500_050, "USD", 2)).toBe("$85,000.50")
  })

  it("does not shift dates across time zones", () => {
    expect(formatDate("2026-04-01")).toBe("Apr 1, 2026")
  })

  it("signs increases", () => {
    expect(formatSignedPercent(4.25)).toBe("+4.3%")
    expect(formatSignedPercent(-2)).toBe("-2.0%")
  })
})
