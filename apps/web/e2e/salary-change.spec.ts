import { expect, test } from "@playwright/test"

test("an HR manager finds someone and changes their salary", async ({
  page,
}) => {
  await page.goto("/employees")
  await expect(page).toHaveURL(/login/)
  await page.getByRole("button", { name: /try the demo/i }).click()
  await expect(page.getByRole("heading", { name: "Pay insights" })).toBeVisible()

  await page.getByRole("link", { name: "Employees" }).click()
  await page.getByLabel("Search employees").fill("ACME-00042")
  await expect(page).toHaveURL(/search=ACME-00042/)
  await expect(page.locator("tbody tr")).toHaveCount(1)
  await page.locator("tbody a").click()

  await page.getByRole("button", { name: "Change salary" }).click()
  const amountInput = page.getByLabel(/annual salary/i)
  const currentAmount = Number(await amountInput.inputValue())
  await amountInput.fill(String(currentAmount + 1000))
  await page.getByRole("button", { name: "Save salary" }).click()
  await expect(page.getByText("salary updated")).toBeVisible()

  await page.getByRole("button", { name: "Undo" }).click()
  await expect(
    page.getByText("Undid the previous change").first()
  ).toBeVisible()
  await page.getByRole("button", { name: "Change salary" }).click()
  await expect(amountInput).toHaveValue(String(currentAmount))
})
