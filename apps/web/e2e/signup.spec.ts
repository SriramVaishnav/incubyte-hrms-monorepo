import { readFileSync } from "node:fs"
import { expect, test } from "@playwright/test"

const serverLog = process.env.E2E_API_LOG

function readLatestCode(email: string) {
  const lines = readFileSync(serverLog!, "utf8").split("\n")
  const line = lines.findLast((entry) => entry.includes(email))
  return line?.match(/code=(\d{6})/)?.[1]
}

test("a new user signs up with an emailed code", async ({ page }) => {
  test.skip(!serverLog, "E2E_API_LOG is not set")
  const email = `hr${Date.now()}@acme.example`

  await page.goto("/signup")
  await page.getByLabel("Full name").fill("Test Manager")
  await page.getByLabel("Work email").fill(email)
  await page.getByLabel("Password").fill("short")
  await page.getByRole("button", { name: "Create account" }).click()
  await expect(page.getByText("Use at least 8 characters")).toBeVisible()

  await page.getByLabel("Password").fill("long enough password")
  await page.getByRole("button", { name: "Create account" }).click()
  await expect(
    page.getByRole("heading", { name: "Check your email" })
  ).toBeVisible()

  const code = readLatestCode(email)!
  const codeInput = page.getByLabel("Verification code")
  await codeInput.fill(code === "000000" ? "000001" : "000000")
  await expect(page.getByText("Code is not correct")).toBeVisible()

  await codeInput.fill(code)
  await expect(page.getByRole("heading", { name: "Pay insights" })).toBeVisible()
})
