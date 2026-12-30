# ACME Salary Management: Requirements

**Goal.** Replace the Excel files ACME's HR team uses for 10,000 employees in 10 countries with one web app where the HR manager can maintain salaries and answer "how do we pay people?"

**User.** The HR manager. Comfortable with spreadsheets, accountable for accuracy, often asked pay questions at short notice.

## In scope
1. **Employees:** search, filter, sort and page through 10,000 people; add, edit, deactivate.
2. **Salary history:** each change is a new record with an effective date and reason. Past pay is never overwritten.
3. **Pay insights:** payroll by country and department, median and percentiles by level, gender pay gap, outliers against peers.
4. **CSV import and export:** import adds new employees; row errors are previewed before anything is saved.
5. **Secure access:** email and password signup with an emailed one-time code, plus a demo login.

## Left out on purpose
- **Payroll runs, tax, payslips:** country-specific and legally regulated; a separate product. This app is the source of truth for agreed pay.
- **Approval workflows:** there is one user persona, so an approver has nobody to be.
- **Employee self-service:** different user, different access model.
- **Live FX rates:** changing rates would make the same report give different totals each day. Rates are fixed and dated.
- **Bulk salary updates by CSV:** import only adds people. Changing pay for many people at once needs its own review step.
- **Bonus and equity:** base salary answers the core questions first.
- **Fine-grained roles:** every signed-in user is treated as HR. A real rollout must be invite-only.

## Assumptions
- Salaries are annual gross base pay in the employee's local currency; reports use USD.
- All data is fictional. FX rates are illustrative, not market quotes.

## Success looks like
- Finding any employee takes seconds; a salary change takes under a minute.
- Common pay questions are answered without exporting to Excel.
