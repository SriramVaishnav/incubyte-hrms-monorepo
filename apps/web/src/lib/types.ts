export type Gender = "female" | "male" | "non_binary" | "undisclosed"

export type Employee = {
  id: number
  employeeCode: string
  firstName: string
  lastName: string
  email: string
  gender: Gender
  jobTitle: string
  departmentId: number
  departmentName: string
  jobLevelId: number
  jobLevelCode: string
  jobLevelName: string
  countryCode: string
  countryName: string
  hiredOn: string
  terminatedOn: string | null
  isActive: boolean
  annualAmountMinor: number | null
  annualAmountUsd: number | null
  salarySince: string | null
  currencyCode: string
  minorUnitDigits: number
}

export type EmployeePage = {
  items: Employee[]
  total: number
  page: number
  pageSize: number
}

export type SalaryReason =
  | "hire"
  | "annual_review"
  | "promotion"
  | "market_adjustment"
  | "correction"

export type SalaryRecord = {
  id: number
  annualAmountMinor: number
  currencyCode: string
  minorUnitDigits: number
  effectiveFrom: string
  reason: SalaryReason
  note: string
  changePercent: number | null
  isCurrent: boolean
  changedBy: string | null
}

export type SalaryChange = {
  annualAmountMinor: number
  effectiveFrom: string
  reason: SalaryReason
  note: string
}

export type EmployeeProfile = Pick<
  Employee,
  | "firstName"
  | "lastName"
  | "email"
  | "gender"
  | "jobTitle"
  | "departmentId"
  | "jobLevelId"
  | "countryCode"
  | "hiredOn"
>

export type Country = {
  code: string
  name: string
  currencyCode: string
  minorUnitDigits: number
}

export type ReferenceData = {
  countries: Country[]
  departments: { id: number; name: string }[]
  jobLevels: { id: number; code: string; name: string }[]
}

export type ImportResult = {
  totalRows: number
  validRows: number
  imported: number
  problems: { line: number; column: string; message: string }[]
}

export type Overview = {
  headcount: number
  payrollUsd: number
  averageUsd: number
  medianUsd: number
  ratesAsOf: string
  recentRaises: number
  medianRaisePercent: number
}

export type BreakdownDimension = "country" | "department" | "level"

export type PayGroup = {
  key: string
  label: string
  headcount: number
  payrollUsd: number
  p10Usd: number
  p25Usd: number
  medianUsd: number
  p75Usd: number
  p90Usd: number
}

export type GenderGap = {
  womenCount: number
  menCount: number
  rawGapPercent: number | null
  adjustedGapPercent: number | null
  comparedPeople: number
  levels: {
    code: string
    label: string
    womenMedianUsd: number | null
    menMedianUsd: number | null
  }[]
}

export type Outlier = {
  employeeId: number
  fullName: string
  jobTitle: string
  departmentName: string
  countryName: string
  jobLevelName: string
  amountUsd: number
  peerMedianUsd: number
  peerCount: number
  ratio: number
}
