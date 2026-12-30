import { expect, test } from "@playwright/test"

const HEADER =
  "first_name,last_name,email,gender,job_title,department,job_level,country,hired_on,annual_salary"

test("a spreadsheet with mistakes is explained, then imported once fixed", async ({
  page,
}) => {
  const email = `mia${Date.now()}@acme.example`
  const toFile = (salary: string) => ({
    name: "people.csv",
    mimeType: "text/csv",
    buffer: Buffer.from(
      `${HEADER}\nMia,Weber,${email},female,Designer,Design,L2,Germany,2026-01-12,${salary}`
    ),
  })

  await page.goto("/login")
  await page.getByRole("button", { name: /try the demo/i }).click()
  await expect(page.getByRole("heading", { name: "Pay insights" })).toBeVisible()
  await page.goto("/employees")
  await page.getByRole("button", { name: "Import" }).click()

  const fileInput = page.locator("input[type=file]")
  await fileInput.setInputFiles(toFile("lots"))
  await expect(page.getByText("Must be a number")).toBeVisible()
  await expect(
    page.getByRole("button", { name: "Add employees" })
  ).toBeDisabled()

  await fileInput.setInputFiles(toFile("68000"))
  await expect(page.getByText("1 employee ready to add")).toBeVisible()
  await page.getByRole("button", { name: "Add employees" }).click()
  await expect(page.getByText("1 employee added")).toBeVisible()

  await page.getByLabel("Search employees").fill(email)
  await expect(page.getByText("€68,000")).toBeVisible()
})
