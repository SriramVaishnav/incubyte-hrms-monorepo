import type { Gender, SalaryReason } from "@/lib/types"

const LOCALE = "en-US"

export const genderLabels: Record<Gender, string> = {
  female: "Female",
  male: "Male",
  non_binary: "Non-binary",
  undisclosed: "Undisclosed",
}

export const reasonLabels: Record<SalaryReason, string> = {
  hire: "Hire",
  annual_review: "Annual review",
  promotion: "Promotion",
  market_adjustment: "Market adjustment",
  correction: "Correction",
}

export function formatMoney(
  amountMinor: number,
  currencyCode: string,
  minorUnitDigits: number
) {
  const amount = amountMinor / 10 ** minorUnitDigits
  return new Intl.NumberFormat(LOCALE, {
    style: "currency",
    currency: currencyCode,
    minimumFractionDigits: Number.isInteger(amount) ? 0 : minorUnitDigits,
    maximumFractionDigits: minorUnitDigits,
  }).format(amount)
}

export function formatUsd(amount: number) {
  return new Intl.NumberFormat(LOCALE, {
    style: "currency",
    currency: "USD",
    maximumFractionDigits: 0,
  }).format(amount)
}

export function formatCompactUsd(amount: number) {
  return new Intl.NumberFormat(LOCALE, {
    style: "currency",
    currency: "USD",
    notation: "compact",
    maximumFractionDigits: 1,
  }).format(amount)
}

export function formatCount(count: number) {
  return new Intl.NumberFormat(LOCALE).format(count)
}

export function formatPercent(percent: number) {
  return `${percent.toFixed(1)}%`
}

export function formatSignedPercent(percent: number) {
  return `${percent > 0 ? "+" : ""}${formatPercent(percent)}`
}

export function formatDate(isoDate: string) {
  return new Intl.DateTimeFormat(LOCALE, {
    day: "numeric",
    month: "short",
    year: "numeric",
    timeZone: "UTC",
  }).format(new Date(`${isoDate}T00:00:00Z`))
}

export function todayIso(now = new Date()) {
  const month = String(now.getMonth() + 1).padStart(2, "0")
  const day = String(now.getDate()).padStart(2, "0")
  return `${now.getFullYear()}-${month}-${day}`
}

export function parseMoney(input: string, minorUnitDigits: number) {
  const cleaned = input.replace(/[,\s]/g, "")
  const pattern =
    minorUnitDigits > 0
      ? new RegExp(`^\\d+(\\.\\d{1,${minorUnitDigits}})?$`)
      : /^\d+$/
  if (!pattern.test(cleaned)) {
    return null
  }
  const [whole, fraction = ""] = cleaned.split(".")
  const amountMinor = Number(whole + fraction.padEnd(minorUnitDigits, "0"))
  return Number.isSafeInteger(amountMinor) && amountMinor > 0
    ? amountMinor
    : null
}

export function toMoneyInput(amountMinor: number, minorUnitDigits: number) {
  return String(amountMinor / 10 ** minorUnitDigits)
}
